// Package loglexer adds a chroma lexer for log output, which chroma lacks:
// `docker compose logs`, `kubectl logs`, Postgres, logfmt and the like.
// Importing the package registers it under Name, so the editor's highlighter
// finds it by name as it finds chroma's own lexers.
package loglexer

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// Name is the lexer's name, as given to `--lang` or the editor.
const Name = "log"

// Lexer reads one log line at a time. The tokens are chosen for the colours
// themes give them, not for what chroma means by them:
//
//   - error levels and the rest of their line: GenericError (red);
//   - warning levels: NameConstant (yellow);
//   - info levels: NameBuiltin (cyan);
//   - debug levels, timestamps, process ids and the `docker compose` prefix:
//     LiteralStringDoc (dim, and not italic as comments are);
//   - Postgres' DETAIL, HINT, STATEMENT… lines: Keyword;
//   - keys of key=value pairs and JSON objects: NameAttribute; quoted text:
//     LiteralString; numbers: LiteralNumber; null, true, false:
//     KeywordConstant.
//
// JSON log lines (`{"level": "error", "message": …}`) get the same colours:
// the level's value is coloured as a level, and the message is plain, as in a
// text log, so it reads first. On an error line the message is red, as is the
// text after an error level in a text log, wherever the level is in the
// object; the rest of the line keeps its colours, so it can still be read.
//
// Level words count in capitals (ERROR, WARN) anywhere, and in any case only
// where a logger puts them: after `level=` or a quote, or in brackets
// (`level=error`, `"level":"warn"`, `[info]`), so `0 errors` stays plain.
var Lexer = lexers.Register(chroma.MustNewLexer(
	&chroma.Config{
		Name:      Name,
		Aliases:   []string{"logs"},
		Filenames: []string{"*.log"},
	},
	rules,
))

const (
	errorWords = `ERROR|ERR|FATAL|PANIC|CRITICAL|CRIT|EMERG|ALERT|SEVERE`
	warnWords  = `WARNING|WARN`
	infoWords  = `INFO|LOG|NOTICE`
	debugWords = `DEBUG|TRACE|DBG|TRC`

	// zones are the time zone names Postgres and others put after a
	// timestamp. A list, not any capitals, which would take a level (`WARN`).
	zones = `UTC|GMT|[ECMP][SD]T|CES?T|EES?T|WES?T|BST|IST|JST|KST|MSK|AE[SD]T`

	// timestamp is an ISO date and time: 2026-12-03 19:41:41.534 UTC,
	// 2026-12-03T19:41:41Z, 2025-01-15 10:20:30,123, +02:00…
	timestamp = `\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(?::\d{2})?(?:[.,]\d+)?(?:Z|[+-]\d{2}:?\d{2})?(?: (?:` + zones + `)\b)?`

	// jsonString is a JSON string, quotes included.
	jsonString = `"(?:[^"\\\n]|\\.)*"`

	// levelKey is a JSON level key and its colon: `"level": `.
	levelKey = `"(?i:level|levelname|lvl|severity|loglevel)"\s*:\s*`

	// jsonError is an error level in JSON: `"level": "ERROR"`.
	jsonError = levelKey + `"(?i:` + errorWords + `)"`

	// messageKey is a JSON key for the message, or for an error's text, and
	// its colon.
	messageKey = `"(?i:message|msg|error|err|exc_info|exception)"\s*:\s*`

	// level is a level word in any case, where a logger puts one.
	levelBefore = `(?i)(?<=(?:level|lvl|severity)=|[\["<])"?(?:`
	levelAfter  = `)(?=["\]>\s,]|$)`
)

func rules() chroma.Rules {
	return chroma.Rules{
		"root": {
			// docker compose's `service-1  | ` prefix.
			rule(`^[\w.-]+ +\|`, chroma.LiteralStringDoc),

			// JSON levels.
			rule(`(`+levelKey+`)("(?i:`+errorWords+`)")`, chroma.ByGroups(chroma.NameAttribute, chroma.GenericError)),
			rule(`(`+levelKey+`)("(?i:`+warnWords+`)")`, chroma.ByGroups(chroma.NameAttribute, chroma.NameConstant)),
			rule(`(`+levelKey+`)("(?i:`+infoWords+`)")`, chroma.ByGroups(chroma.NameAttribute, chroma.NameBuiltin)),
			rule(`(`+levelKey+`)("(?i:`+debugWords+`)")`, chroma.ByGroups(chroma.NameAttribute, chroma.LiteralStringDoc)),
			// The message: red on an error line, the level before it or after
			// it; otherwise plain text, as in a text log.
			rule(`(?:(?<=`+jsonError+`[^\n]*)|(?=[^\n]*`+jsonError+`))(`+messageKey+`)(`+jsonString+`)`, chroma.ByGroups(chroma.NameAttribute, chroma.GenericError)),
			rule(`(`+messageKey+`)(`+jsonString+`)`, chroma.ByGroups(chroma.NameAttribute, chroma.Text)),
			// A timestamp in quotes.
			rule(`"`+timestamp+`"`, chroma.LiteralStringDoc),
			// Other keys.
			rule(jsonString+`(?=\s*:)`, chroma.NameAttribute),
			rule(`(?<=:\s?)(?:null|true|false)\b`, chroma.KeywordConstant),

			rule(timestamp, chroma.LiteralStringDoc),
			// syslog's Dec  3 19:41:41
			rule(`\b(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) [ \d]\d \d{2}:\d{2}:\d{2}\b`, chroma.LiteralStringDoc),
			// 19:41:41.534 alone
			rule(`\b\d{2}:\d{2}:\d{2}(?:[.,]\d+)?\b`, chroma.LiteralStringDoc),
			// [7], a process id
			rule(`\[\d+\]`, chroma.LiteralStringDoc),

			// A text log's error level, and the message after it. Not in
			// quotes: that is JSON, where the rest of the line isn't the
			// message, and with its quotes out of step (a line cut short) it
			// would turn the rest of the line red.
			rule(`(?<!")\b(?:`+errorWords+`)\b.*`, chroma.GenericError),
			rule(`\b(?:`+errorWords+`)\b`, chroma.GenericError),
			rule(levelBefore+`error|err|fatal|panic|critical|crit|emerg|alert|severe`+levelAfter+`.*`, chroma.GenericError),
			rule(`\b(?:`+warnWords+`)\b`, chroma.NameConstant),
			rule(levelBefore+`warning|warn`+levelAfter, chroma.NameConstant),
			rule(`\b(?:`+infoWords+`)\b`, chroma.NameBuiltin),
			rule(levelBefore+`info|notice`+levelAfter, chroma.NameBuiltin),
			rule(`\b(?:`+debugWords+`)\b`, chroma.LiteralStringDoc),
			rule(levelBefore+`debug|trace`+levelAfter, chroma.LiteralStringDoc),

			// Postgres' lines that follow an error.
			rule(`\b(?:DETAIL|HINT|CONTEXT|STATEMENT|QUERY|LOCATION)(?=:)`, chroma.Keyword),

			rule(jsonString, chroma.LiteralString),
			// Not after a letter, or don't would open a string.
			rule(`(?<!\w)'[^'\n]*'`, chroma.LiteralString),

			rule(`[\w.-]+(?==)`, chroma.NameAttribute),

			// 42, 0.207, 12ms, 6979kB: a number, alone or with a unit.
			rule(`\b\d+(?:\.\d+)?(?:ns|us|µs|ms|s|m|h|[kKMGT]i?B)?\b`, chroma.LiteralNumber),

			// Whole words, so a number inside one (`abc123`, `12AB34CD`)
			// isn't picked out.
			rule(`\w+`, chroma.Text),
			rule(`\s+`, chroma.Text),
			rule(`.`, chroma.Text),
		},
	}
}

// rule colours what pattern matches as tok: a token type, or ByGroups.
func rule(pattern string, tok chroma.Emitter) chroma.Rule {
	return chroma.Rule{Pattern: pattern, Type: tok}
}
