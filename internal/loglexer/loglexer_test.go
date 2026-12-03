package loglexer

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// tokens lexes line as the editor's highlighter does, merging neighbours of
// one type.
func tokens(t *testing.T, line string) []chroma.Token {
	t.Helper()

	it, err := chroma.Coalesce(Lexer).Tokenise(nil, line+"\n")
	if err != nil {
		t.Fatal(err)
	}

	return it.Tokens()
}

// typeOf is the type of the token that is exactly text, or "" if text isn't
// one token.
func typeOf(toks []chroma.Token, text string) string {
	for _, tok := range toks {
		if tok.Value == text {
			return tok.Type.String()
		}
	}

	return ""
}

func TestRegistered(t *testing.T) {
	for _, name := range []string{"log", "logs", "LOG"} {
		if l := lexers.Get(name); l == nil || l.Config().Name != Name {
			t.Errorf("lexers.Get(%q) doesn't find the log lexer", name)
		}
	}

	if l := lexers.Match("server.log"); l == nil || l.Config().Name != Name {
		t.Error("lexers.Match doesn't take *.log for the log lexer")
	}
}

func TestLexer(t *testing.T) {
	tests := []struct {
		name string
		line string
		want map[string]chroma.TokenType // token text → type
	}{
		{
			name: "postgres via docker compose",
			line: "bet-postgres  | 2026-12-03 19:41:41.534 UTC [30] LOG:  checkpoint complete: wrote 2 buffers (0.0%), write=0.207 s, distance=13 kB, lsn=0/4456D700",
			want: map[string]chroma.TokenType{
				"bet-postgres  |":             chroma.LiteralStringDoc,
				"2026-12-03 19:41:41.534 UTC": chroma.LiteralStringDoc,
				"[30]":                        chroma.LiteralStringDoc,
				"LOG":                         chroma.NameBuiltin,
				"2":                           chroma.LiteralNumber,
				"0.0":                         chroma.LiteralNumber,
				"write":                       chroma.NameAttribute,
				"0.207":                       chroma.LiteralNumber,
			},
		},
		{
			name: "postgres error colours the rest of the line",
			line: `2026-12-03 19:41:41.534 UTC [30] ERROR:  relation "users" does not exist at character 15`,
			want: map[string]chroma.TokenType{
				`ERROR:  relation "users" does not exist at character 15`: chroma.GenericError,
			},
		},
		{
			name: "postgres detail",
			line: `2026-12-03 19:41:41.534 UTC [30] STATEMENT:  select * from users`,
			want: map[string]chroma.TokenType{"STATEMENT": chroma.Keyword},
		},
		{
			name: "zone after the timestamp",
			line: "2026-12-03 19:41:41 CEST [1] LOG:  ready",
			want: map[string]chroma.TokenType{"2026-12-03 19:41:41 CEST": chroma.LiteralStringDoc},
		},
		{
			name: "warning",
			line: "2026-12-03T19:41:41Z WARN slow query took 1200ms",
			want: map[string]chroma.TokenType{
				"2026-12-03T19:41:41Z": chroma.LiteralStringDoc,
				"WARN":                 chroma.NameConstant,
				"1200ms":               chroma.LiteralNumber,
			},
		},
		{
			name: "logfmt",
			line: `time=2026-12-03T19:41:41Z level=error msg="connection refused" port=5432`,
			want: map[string]chroma.TokenType{
				"level": chroma.NameAttribute,
				`error msg="connection refused" port=5432`: chroma.GenericError,
			},
		},
		{
			name: "logfmt info",
			line: `level=info msg="listening" addr=":8080"`,
			want: map[string]chroma.TokenType{
				"info":        chroma.NameBuiltin,
				`"listening"`: chroma.LiteralString,
			},
		},
		{
			name: "bracketed lower-case level",
			line: "[warn] upstream timed out",
			want: map[string]chroma.TokenType{"warn": chroma.NameConstant},
		},
		{
			name: "lower-case level words in prose stay plain",
			line: "INFO finished with 0 errors and no warnings",
			want: map[string]chroma.TokenType{"INFO": chroma.NameBuiltin},
		},
		{
			name: "debug is dim",
			line: "19:41:41 DEBUG cache hit",
			want: map[string]chroma.TokenType{
				"19:41:41": chroma.LiteralStringDoc,
				"DEBUG":    chroma.LiteralStringDoc,
			},
		},
		{
			name: "apostrophes don't open strings",
			line: "INFO don't retry 'later'",
			want: map[string]chroma.TokenType{"'later'": chroma.LiteralString},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			toks := tokens(t, tt.line)

			for text, want := range tt.want {
				if got := typeOf(toks, text); got != want.String() {
					t.Errorf("%q is %q, want %s\ntokens: %v", text, got, want, toks)
				}
			}

			for _, tok := range toks {
				if tok.Type == chroma.GenericError && !strings.Contains(tt.line, "ERROR") && !strings.Contains(tt.line, "error") {
					t.Errorf("%q is coloured as an error", tok.Value)
				}
			}
		})
	}
}

// A line in prose shouldn't light up as an error.
func TestNoErrorInProse(t *testing.T) {
	for _, line := range []string{
		"INFO finished with 0 errors",
		"INFO retrying after error_count=3",
		"INFO errored jobs: none",
	} {
		for _, tok := range tokens(t, line) {
			if tok.Type == chroma.GenericError {
				t.Errorf("%q: %q is coloured as an error", line, tok.Value)
			}
		}
	}
}
