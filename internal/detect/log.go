package detect

import (
	"bytes"
	"regexp"

	"github.com/ionut-t/peek/internal/loglexer"
)

// logScanLines is how many non-blank lines isLog looks at: a log shows its
// shape from the first line.
const logScanLines = 50

var (
	// composePrefix is docker compose's `service-1  | ` before each line.
	composePrefix = regexp.MustCompile(`^[\w.-]+ +\| ?`)

	// logLine matches the start of a log line, after any compose prefix: a
	// timestamp (ISO, syslog or time of day), possibly in brackets, or a level
	// word followed by a colon, bracket or space (`INFO `, `[warn]`,
	// `error:`), or a logfmt line (`time=… level=…`).
	logLine = regexp.MustCompile(`^\[?(?:` +
		`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}` +
		`|(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) [ \d]\d \d{2}:\d{2}:\d{2}` +
		`|\d{2}:\d{2}:\d{2}` +
		`|(?i:error|err|fatal|panic|critical|crit|warning|warn|info|notice|debug|trace)\]?[:\s]` +
		`)|^time=|\blevel=`)

	// jsonLogLine is a JSON log line: an object with a level or time key.
	jsonLogLine = regexp.MustCompile(`(?i)^\{.*"(?:level|levelname|lvl|severity|timestamp|time|ts|@timestamp)"\s*:`)
)

// isLog reports whether data looks like log output: at least half its first
// non-blank lines start as log lines do, are JSON log lines, or carry docker
// compose's prefix (`docker compose logs` of a service that prints plain
// lines).
func isLog(data []byte) bool {
	var lines, logLines int

	for line := range bytes.Lines(data) {
		line = bytes.TrimRight(line, "\r\n")
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}

		if lines++; lines > logScanLines {
			lines--
			break
		}

		if prefix := composePrefix.Find(line); prefix != nil {
			logLines++
			continue
		}

		if logLine.Match(line) || jsonLogLine.Match(line) {
			logLines++
		}
	}

	return logLines > 0 && logLines*2 >= lines
}

// logLanguage is the name of the log lexer, which importing loglexer
// registers with chroma.
const logLanguage = loglexer.Name
