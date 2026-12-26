package backend

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// FTPReply is one bounded FTP reply read by the runner. Lines are only examined
// for classification and never copied into output or evidence.
type FTPReply struct {
	Command string
	Code    int
	Lines   []string
}

// FTPProbeResult is the bounded banner and read-only capability reply set.
type FTPProbeResult struct {
	Banner  FTPReply
	Replies []FTPReply
}

// FTPRunner executes the FTP TCP handshake and whitelisted read-only commands.
// Tests inject a synthetic runner; TCPFTPRunner is the production default.
type FTPRunner interface {
	Probe(ctx context.Context, target string, commands []string) (FTPProbeResult, error)
}

var ftpReadOnlyCommands = []string{"FEAT", "SYST"}

// FTPReadOnlyCommands returns a copy of the fixed FTP command whitelist.
func FTPReadOnlyCommands() []string {
	return append([]string(nil), ftpReadOnlyCommands...)
}

// ValidateFTPCommand accepts only FEAT and SYST. USER/PASS and every data or
// mutation command are rejected before any socket write can occur.
func ValidateFTPCommand(command string) error {
	switch strings.ToUpper(strings.TrimSpace(command)) {
	case "FEAT", "SYST":
		return nil
	default:
		return errMalformed
	}
}

// TCPFTPRunner performs a plain-text FTP banner read and read-only FEAT/SYST
// queries. It never sends USER, PASS, LIST, RETR, STOR or any other command.
type TCPFTPRunner struct {
	Timeout        time.Duration
	MaxBannerLines int
	MaxReplyLines  int
}

// Probe implements FTPRunner with bounded dial, read and reply sizes.
func (r *TCPFTPRunner) Probe(ctx context.Context, target string, commands []string) (FTPProbeResult, error) {
	dial, err := ftpDialTarget(target)
	if err != nil {
		return FTPProbeResult{}, errUnreachable
	}
	checked := make([]string, 0, len(commands))
	for _, command := range commands {
		if err := ValidateFTPCommand(command); err != nil {
			return FTPProbeResult{}, err
		}
		checked = append(checked, strings.ToUpper(strings.TrimSpace(command)))
	}
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	dialer := &net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", dial)
	if err != nil {
		return FTPProbeResult{}, normalizeFTPError(ctx, err)
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	reader := bufio.NewReaderSize(conn, 4096)
	maxBannerLines := r.MaxBannerLines
	if maxBannerLines <= 0 {
		maxBannerLines = 16
	}
	maxReplyLines := r.MaxReplyLines
	if maxReplyLines <= 0 {
		maxReplyLines = 64
	}
	banner, err := readFTPReply(reader, maxBannerLines, 4096)
	if err != nil {
		return FTPProbeResult{}, normalizeFTPError(ctx, err)
	}
	result := FTPProbeResult{Banner: banner}
	if banner.Code != 220 {
		// Defect/refusal banners are terminal: no login and no follow-up command.
		return result, nil
	}
	for _, command := range checked {
		if _, err := conn.Write([]byte(command + "\r\n")); err != nil {
			return result, normalizeFTPError(ctx, err)
		}
		reply, err := readFTPReply(reader, maxReplyLines, 16384)
		if err != nil {
			return result, normalizeFTPError(ctx, err)
		}
		reply.Command = command
		result.Replies = append(result.Replies, reply)
		if reply.Code < 200 || reply.Code >= 300 {
			break
		}
	}
	return result, nil
}

func normalizeFTPError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, errTimeout), errors.Is(err, errUnreachable), errors.Is(err, errMalformed), errors.Is(err, errCertPinMismatch), errors.Is(err, errRunnerUnavailable):
		return err
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return errTimeout
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return errTimeout
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return errMalformed
	}
	if ctx.Err() != nil {
		return errTimeout
	}
	return errUnreachable
}

func ftpDialTarget(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errUnreachable
	}
	host, port := "", 21
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" || parsed.User != nil {
			return "", errUnreachable
		}
		raw = parsed.Host
	}
	if h, p, err := net.SplitHostPort(raw); err == nil {
		parsed, convErr := strconv.Atoi(p)
		if convErr != nil || parsed <= 0 || parsed > 65535 {
			return "", errUnreachable
		}
		host, port = h, parsed
	} else {
		if strings.Contains(raw, ":") {
			return "", errUnreachable
		}
		host = raw
	}
	host = strings.Trim(host, "[]")
	if host == "" {
		return "", errUnreachable
	}
	return net.JoinHostPort(host, strconv.Itoa(port)), nil
}

func readFTPReply(reader *bufio.Reader, maxLines, maxBytes int) (FTPReply, error) {
	line, err := readFTPLine(reader, 4096)
	if err != nil {
		return FTPReply{}, err
	}
	if len(line) < 3 {
		return FTPReply{}, errMalformed
	}
	code, convErr := strconv.Atoi(line[:3])
	if convErr != nil || code < 100 || code > 599 {
		return FTPReply{}, errMalformed
	}
	reply := FTPReply{Code: code, Lines: []string{line}}
	total := len(line)
	multi := len(line) > 3 && line[3] == '-'
	if !multi {
		return reply, nil
	}
	prefix := line[:3] + " "
	for len(reply.Lines) < maxLines {
		next, err := readFTPLine(reader, 4096)
		if err != nil {
			return FTPReply{}, err
		}
		total += len(next)
		if total > maxBytes {
			return FTPReply{}, errMalformed
		}
		reply.Lines = append(reply.Lines, next)
		if strings.HasPrefix(next, prefix) {
			return reply, nil
		}
	}
	return FTPReply{}, errMalformed
}

func readFTPLine(reader *bufio.Reader, max int) (string, error) {
	var line []byte
	for {
		fragment, err := reader.ReadSlice('\n')
		if len(line)+len(fragment) > max {
			return "", errMalformed
		}
		line = append(line, fragment...)
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) > 0 {
				break
			}
			return "", err
		}
		break
	}
	return strings.TrimRight(string(line), "\r\n"), nil
}

func parseFTPParts(input Input) (host string, port int, dial string, reason string) {
	raw := strings.TrimSpace(input.Target)
	if raw == "" {
		return "", 0, "", "missing_field"
	}
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" || parsed.Hostname() == "" {
			return "", 0, "", "invalid_target"
		}
		if parsed.User != nil {
			return parsed.Hostname(), 0, "", "credentials_not_allowed"
		}
		if strings.ToLower(parsed.Scheme) != "ftp" {
			return parsed.Hostname(), 0, "", "scheme_not_allowed"
		}
		raw = parsed.Host
	}
	if h, p, err := net.SplitHostPort(raw); err == nil {
		parsedPort, convErr := strconv.Atoi(p)
		if convErr != nil || parsedPort <= 0 || parsedPort > 65535 {
			return h, 0, "", "invalid_port"
		}
		host, port = strings.Trim(h, "[]"), parsedPort
	} else {
		if strings.Contains(raw, ":") {
			return "", 0, "", "invalid_target"
		}
		host, port = raw, 21
	}
	if host == "" {
		return "", 0, "", "invalid_target"
	}
	return host, port, net.JoinHostPort(host, strconv.Itoa(port)), ""
}

var ftpKnownFeatures = []string{"UTF8", "EPSV", "PASV", "MLSD", "MLST", "SIZE", "MDTM", "REST STREAM", "TVFS", "MFMT", "AUTH TLS", "AUTH SSL", "PBSZ", "PROT", "CCC"}

func parseFTPFeatures(lines []string) []string {
	upper := strings.ToUpper(strings.Join(lines, " "))
	features := []string{}
	for _, feature := range ftpKnownFeatures {
		if strings.Contains(upper, feature) {
			features = append(features, feature)
		}
	}
	return features
}

func hasTCPWrappersDefect(text string) bool {
	lower := strings.ToLower(text)
	return strings.Contains(lower, "tcp_wrappers") || strings.Contains(lower, "tcp wrappers")
}

func probeFTP(ctx context.Context, input Input, runner FTPRunner) probeOutcome {
	mode := "ftp"
	host, port, dial, reason := parseFTPParts(input)
	parts := HTTPProbeParts{Host: host, Port: port, Scheme: "ftp"}
	if reason != "" {
		health := HealthUnknown
		if reason == "credentials_not_allowed" || reason == "scheme_not_allowed" || reason == "invalid_port" || reason == "invalid_target" {
			health = HealthUnsupported
		}
		outcome := baseHTTPOutcome(mode, parts, health, reason)
		if host == "" && strings.TrimSpace(input.TargetID) != "" {
			outcome.TargetRef = "target-" + shortHash(input.TargetID)
		}
		return outcome
	}
	if runner == nil {
		return baseHTTPOutcome(mode, parts, HealthUnreachable, "runner_unavailable")
	}
	commands := FTPReadOnlyCommands()
	for _, command := range commands {
		if err := ValidateFTPCommand(command); err != nil {
			return baseHTTPOutcome(mode, parts, HealthUnreachable, "runner_unavailable")
		}
	}
	result, err := runner.Probe(ctx, dial, commands)
	if err != nil {
		health, failReason := HealthUnreachable, "connect_failed"
		switch {
		case errors.Is(err, errTimeout):
			health, failReason = HealthTimeout, "timeout"
		case errors.Is(err, errMalformed):
			health, failReason = HealthIncompatible, "malformed_ftp_banner"
		case errors.Is(err, errRunnerUnavailable):
			failReason = "runner_unavailable"
		}
		return baseHTTPOutcome(mode, parts, health, failReason)
	}
	fingerprint := map[string]any{
		"banner_code":    result.Banner.Code,
		"features":       []string{},
		"feat_supported": false,
		"tls_supported":  false,
	}
	bannerText := strings.Join(result.Banner.Lines, " ")
	if hasTCPWrappersDefect(bannerText) {
		fingerprint["defect_code"] = "tcp_wrappers"
		outcome := baseHTTPOutcome(mode, parts, HealthServiceDefect, "tcp_wrappers_defect")
		outcome.Reachable = true
		outcome.Fingerprint = map[string]any{"ftp": fingerprint}
		return outcome
	}
	for _, reply := range result.Replies {
		if hasTCPWrappersDefect(strings.Join(reply.Lines, " ")) {
			fingerprint["defect_code"] = "tcp_wrappers"
			outcome := baseHTTPOutcome(mode, parts, HealthServiceDefect, "tcp_wrappers_defect")
			outcome.Reachable = true
			outcome.Fingerprint = map[string]any{"ftp": fingerprint}
			return outcome
		}
	}
	health, classification := HealthIncompatible, "malformed_ftp_banner"
	reachable := true
	switch result.Banner.Code {
	case 220:
		health, classification = HealthReachable, "ftp_ready"
		for _, reply := range result.Replies {
			switch strings.ToUpper(reply.Command) {
			case "FEAT":
				fingerprint["feat_code"] = reply.Code
				switch {
				case reply.Code == 211:
					fingerprint["feat_supported"] = true
					features := parseFTPFeatures(reply.Lines)
					fingerprint["features"] = features
					for _, feature := range features {
						if feature == "AUTH TLS" || feature == "AUTH SSL" {
							fingerprint["tls_supported"] = true
						}
					}
				case reply.Code == 530 || reply.Code == 332 || reply.Code == 331:
					health, classification = HealthAuthRequired, "ftp_login_required"
				case reply.Code == 500 || reply.Code == 502 || reply.Code == 504:
					fingerprint["feat_supported"] = false
				case reply.Code >= 400:
					health, classification = HealthServiceDefect, "ftp_server_error"
				}
			case "SYST":
				fingerprint["syst_code"] = reply.Code
			}
		}
	case 530, 332, 331:
		health, classification = HealthAuthRequired, "ftp_login_required"
	case 120:
		health, classification = HealthDegraded, "ftp_service_not_ready"
	case 421:
		health, classification = HealthServiceDefect, "ftp_server_error"
	default:
		if result.Banner.Code >= 500 {
			health, classification = HealthServiceDefect, "ftp_server_error"
		} else if result.Banner.Code <= 0 {
			health, classification = HealthIncompatible, "malformed_ftp_banner"
		}
	}
	outcome := baseHTTPOutcome(mode, parts, health, classification)
	outcome.Reachable = reachable
	outcome.Fingerprint = map[string]any{"ftp": fingerprint}
	return outcome
}
