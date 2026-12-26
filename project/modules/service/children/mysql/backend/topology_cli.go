package backend

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// defaultCLIQueryTimeout bounds a live read even when the caller context has no
// deadline. Runtime cancellation still wins immediately through CommandContext.
const defaultCLIQueryTimeout = 15 * time.Second

// cliQueryExecutor is the read-only production executor. It only runs fixed
// whitelisted templates through the mysql client, passes the password solely
// through MYSQL_PWD, and never records stdout/stderr or credentials.
type cliQueryExecutor struct {
	binary string
	target executionTarget
}

func newCLIQueryExecutor(_ context.Context, target executionTarget) (QueryExecutor, error) {
	return &cliQueryExecutor{binary: "mysql", target: target}, nil
}

// buildMySQLArgs builds the client argument list without any password material.
func buildMySQLArgs(target executionTarget, query Query) []string {
	port := target.port
	if port <= 0 {
		port = 3306
	}
	args := []string{
		"--batch",
		"--connect-timeout=5",
		"--host=" + target.host,
		"--port=" + strconv.Itoa(port),
	}
	if target.user != "" {
		args = append(args, "--user="+target.user)
	}
	return append(args, "--execute="+query.SQL)
}

// withMySQLPassword returns a copy of env where MYSQL_PWD is set to password
// when one was resolved. An empty password leaves the existing environment
// untouched so credentials never appear on the command line or in logs.
func withMySQLPassword(env []string, password string) []string {
	if password == "" {
		return append([]string(nil), env...)
	}
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		name := entry
		if index := strings.IndexByte(entry, '='); index >= 0 {
			name = entry[:index]
		}
		if strings.EqualFold(name, "MYSQL_PWD") {
			continue
		}
		out = append(out, entry)
	}
	return append(out, "MYSQL_PWD="+password)
}

// Query guards the template again at the execution boundary, runs the mysql
// client under the caller context, and returns only a tabular result or a
// sanitized QueryError. No raw stderr or output is ever embedded in an error.
func (e *cliQueryExecutor) Query(ctx context.Context, query Query) (ResultSet, error) {
	if err := ValidateQuery(query); err != nil {
		return ResultSet{}, err
	}
	if e == nil || strings.TrimSpace(e.target.host) == "" {
		return ResultSet{}, &QueryError{Status: StatusDegraded, Reason: "missing_target_host"}
	}
	binary := e.binary
	if binary == "" {
		binary = "mysql"
	}
	queryCtx := ctx
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		queryCtx, cancel = context.WithTimeout(ctx, defaultCLIQueryTimeout)
		defer cancel()
	}
	cmd := exec.CommandContext(queryCtx, binary, buildMySQLArgs(e.target, query)...)
	cmd.Env = withMySQLPassword(os.Environ(), e.target.password)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ResultSet{}, ctxErr
	}
	if queryErr := queryCtx.Err(); queryErr != nil {
		return ResultSet{}, queryErr
	}
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return ResultSet{}, &QueryError{Status: StatusUnsupported, Reason: "mysql_client_unavailable"}
		}
		status, reason := classifyErrorText(stderr.String())
		if status != StatusForbidden && status != StatusUnsupported {
			status, reason = StatusDegraded, "client_failed"
		}
		return ResultSet{}, &QueryError{Status: status, Reason: reason}
	}
	result, parseErr := parseBatchOutput(stdout.String())
	if parseErr != nil {
		return ResultSet{}, &QueryError{Status: StatusDegraded, Reason: "malformed_result"}
	}
	return result, nil
}

// parseBatchOutput parses mysql --batch output: tab-separated columns on the
// first line followed by one row per line. Cells use mysql batch escapes
// (\\t, \\n, \\\\) which are decoded before normalization.
func parseBatchOutput(output string) (ResultSet, error) {
	if output == "" {
		return ResultSet{}, nil
	}
	output = strings.TrimSuffix(output, "\n")
	lines := strings.Split(output, "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	if len(lines)-1 > maxObservationRows {
		return ResultSet{}, errors.New("mysql topology: batch output row limit exceeded")
	}
	header := strings.Split(lines[0], "\t")
	if len(header) == 0 || strings.TrimSpace(header[0]) == "" {
		return ResultSet{}, errors.New("mysql topology: malformed batch output header")
	}
	columns := make([]string, len(header))
	for i, column := range header {
		columns[i] = unescapeBatchCell(column)
	}
	rows := make([][]string, 0, len(lines)-1)
	for _, line := range lines[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != len(columns) {
			return ResultSet{}, errors.New("mysql topology: malformed batch output row")
		}
		row := make([]string, len(cells))
		for i, cell := range cells {
			row[i] = unescapeBatchCell(cell)
		}
		rows = append(rows, row)
	}
	return ResultSet{Columns: columns, Rows: rows}, nil
}

func unescapeBatchCell(cell string) string {
	if !strings.ContainsRune(cell, '\\') {
		return cell
	}
	var b strings.Builder
	b.Grow(len(cell))
	for i := 0; i < len(cell); i++ {
		if cell[i] != '\\' || i+1 >= len(cell) {
			b.WriteByte(cell[i])
			continue
		}
		i++
		switch cell[i] {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case '0':
			b.WriteByte(0)
		case '\\':
			b.WriteByte('\\')
		default:
			b.WriteByte(cell[i])
		}
	}
	return b.String()
}
