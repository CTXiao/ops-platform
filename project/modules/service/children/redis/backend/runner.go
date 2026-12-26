package backend

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

// ErrTimeout means the Redis target did not answer within the bounded timeout.
var ErrTimeout = errors.New("redis timeout")

// ErrUnreachable means the Redis target could not be reached or the connection failed.
var ErrUnreachable = errors.New("redis unreachable")

// Auth is write-only credential material passed only to the read-only runner at
// the authentication boundary. It is never serialized into outputs or errors.
type Auth struct {
	Username string
	Password string
}

// ExecRequest is one bounded read-only execution request.
type ExecRequest struct {
	Target  string
	Command Command
	Auth    *Auth
}

// Runner executes one whitelisted read-only command against one explicit target.
// Tests inject a synthetic runner; TCPRunner is the production default.
type Runner interface {
	Execute(ctx context.Context, request ExecRequest) ([]byte, error)
}

// TCPRunner opens a short-lived TCP connection per command, optionally performs
// AUTH first, sends exactly one whitelisted command and reads one bounded RESP
// frame. Passwords are never logged and no command outside the whitelist is sent.
type TCPRunner struct {
	Timeout       time.Duration
	MaxReplyBytes int
}

// Execute implements Runner with bounded dial/read deadlines and reply sizes.
func (r *TCPRunner) Execute(ctx context.Context, request ExecRequest) ([]byte, error) {
	if strings.TrimSpace(request.Target) == "" {
		return nil, ErrUnreachable
	}
	if err := ValidateReadCommand(request.Command); err != nil {
		return nil, err
	}
	var authCommand Command
	if request.Auth != nil {
		built, err := BuildAuthCommand(request.Auth.Username, request.Auth.Password)
		if err != nil {
			return nil, err
		}
		if err := ValidateAuthCommand(built); err != nil {
			return nil, err
		}
		authCommand = built
	}
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	limit := r.MaxReplyBytes
	if limit <= 0 || limit > 4<<20 {
		limit = 1 << 20
	}
	target := strings.TrimSpace(request.Target)
	if !strings.Contains(target, ":") {
		target = net.JoinHostPort(target, "6379")
	}
	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	dialer := &net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(dialCtx, "tcp", target)
	if err != nil {
		return nil, normalizeTransportError(ctx, err)
	}
	defer conn.Close()
	if deadline, ok := dialCtx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	reader := bufio.NewReaderSize(conn, 4096)
	if request.Auth != nil {
		if err := writeCommand(conn, authCommand); err != nil {
			return nil, normalizeTransportError(ctx, err)
		}
		frame, err := readFrame(reader, limit)
		if err != nil {
			return nil, normalizeTransportError(ctx, err)
		}
		value, err := decodeReply(frame)
		if err != nil {
			return nil, err
		}
		if value.kind == '+' || value.kind == '$' {
			if value.str == "OK" {
				// Authenticated; fall through to the single read command.
			} else {
				return nil, ErrAuthFailed
			}
		} else {
			return nil, ErrAuthFailed
		}
	}
	if err := writeCommand(conn, request.Command); err != nil {
		return nil, normalizeTransportError(ctx, err)
	}
	frame, err := readFrame(reader, limit)
	if err != nil {
		return nil, normalizeTransportError(ctx, err)
	}
	if _, err := decodeReply(frame); err != nil {
		return nil, err
	}
	return frame, nil
}

func normalizeTransportError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, ErrAuthFailed), errors.Is(err, ErrAuthRequired), errors.Is(err, ErrUnsupported),
		errors.Is(err, ErrRemoteError), errors.Is(err, ErrMalformedReply), errors.Is(err, ErrReplyTooLarge), errors.Is(err, ErrTimeout), errors.Is(err, ErrUnreachable):
		return err
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return ErrTimeout
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return ErrMalformedReply
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return ErrTimeout
	}
	if ctx.Err() != nil {
		return normalizeTransportError(context.Background(), ctx.Err())
	}
	return ErrUnreachable
}

func writeCommand(writer io.Writer, command Command) error {
	args := append([]string{strings.ToUpper(strings.TrimSpace(command.Name))}, command.Args...)
	var buf bytes.Buffer
	buf.WriteString("*" + strconv.Itoa(len(args)) + "\r\n")
	for _, arg := range args {
		buf.WriteString("$" + strconv.Itoa(len(arg)) + "\r\n")
		buf.WriteString(arg)
		buf.WriteString("\r\n")
	}
	_, err := writer.Write(buf.Bytes())
	return err
}

func readFrame(reader *bufio.Reader, limit int) ([]byte, error) {
	var buf bytes.Buffer
	if err := readFrameInto(reader, &buf, limit, 0); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readFrameInto(reader *bufio.Reader, buf *bytes.Buffer, limit, depth int) error {
	if depth > maxRESPDepth {
		return ErrReplyTooLarge
	}
	line, err := readResponseline(reader, buf, limit)
	if err != nil {
		return err
	}
	if line == "" {
		return ErrMalformedReply
	}
	switch line[0] {
	case '+', '-', ':':
		return nil
	case '$':
		length, convErr := strconv.Atoi(line[1:])
		if convErr != nil || length < -1 || length > maxRESPBulkBytes {
			return ErrMalformedReply
		}
		if length == -1 {
			return nil
		}
		if buf.Len()+length+2 > limit {
			return ErrReplyTooLarge
		}
		if _, err := io.CopyN(buf, reader, int64(length+2)); err != nil {
			return err
		}
		return nil
	case '*':
		count, convErr := strconv.Atoi(line[1:])
		if convErr != nil || count < -1 || count > maxRESPElements {
			return ErrMalformedReply
		}
		if count == -1 {
			return nil
		}
		for index := 0; index < count; index++ {
			if err := readFrameInto(reader, buf, limit, depth+1); err != nil {
				return err
			}
		}
		return nil
	default:
		return ErrMalformedReply
	}
}

func readResponseline(reader *bufio.Reader, buf *bytes.Buffer, limit int) (string, error) {
	var line []byte
	for {
		fragment, err := reader.ReadSlice('\n')
		if buf.Len()+len(line)+len(fragment) > limit {
			return "", ErrReplyTooLarge
		}
		line = append(line, fragment...)
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if err != nil {
			return "", err
		}
		break
	}
	buf.Write(line)
	return strings.TrimRight(string(line), "\r\n"), nil
}
