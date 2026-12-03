package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/ionut-t/goeditor"
	"github.com/ionut-t/goeditor/core"
	"github.com/ionut-t/peek/internal/save"
)

func TestNewModelLoadsInput(t *testing.T) {
	m := newModel([]byte("ls: /nope: No such file or directory\n"), "")

	if got := m.editor.GetCurrentContent(); !strings.Contains(got, "ls: /nope") {
		t.Errorf("content = %q, want the piped input", got)
	}

	if !strings.Contains(screen(t, m), "ls: /nope") {
		t.Error("piped input is not on screen")
	}
}

func TestSaveWithoutFileName(t *testing.T) {
	m := newModel([]byte("x"), "")

	err := m.editor.GetEditor().ExecuteCommand("w")
	if err == nil || !errors.Is(err, save.ErrNoFileName) {
		t.Fatalf("err = %v, want %v", err, save.ErrNoFileName)
	}
}

func TestSaveWritesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.txt")
	m := newModel([]byte("x"), "")

	if err := m.editor.GetEditor().ExecuteCommand("w " + path); err != nil {
		t.Fatalf(":w: %v", err)
	}

	if got := readFile(t, path); got != "x\n" {
		t.Errorf("file = %q, want %q", got, "x\n")
	}
}

func TestSaveMsgIsShown(t *testing.T) {
	path := "out.txt"
	m := update(t, newModel([]byte("x"), ""), goeditor.SaveMsg{Path: &path, Content: "x"})

	if got := screen(t, m); !strings.Contains(got, `"out.txt" written, 2 bytes`) {
		t.Errorf("screen does not show the write message:\n%s", got)
	}
}

func TestEditorErrorIsShown(t *testing.T) {
	m := update(t, newModel([]byte("x"), ""), goeditor.ErrorMsg{Error: errors.New("E37: No write since last change")})

	if got := screen(t, m); !strings.Contains(got, "E37: No write since last change") {
		t.Errorf("screen does not show the error:\n%s", got)
	}
}

func TestQuit(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.Msg
	}{
		{name: "editor quit (:q)", msg: goeditor.QuitMsg{}},
		{name: "ctrl+c", msg: tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
		{name: ":q with unsaved changes", msg: goeditor.ErrorMsg{ID: core.ErrUnsavedChangesId, Error: core.ErrUnsavedChanges}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cmd := newModel(nil, "").Update(tt.msg)
			if cmd == nil {
				t.Fatal("no command returned")
			}

			if _, ok := run(cmd).(tea.QuitMsg); !ok {
				t.Errorf("command does not quit")
			}
		})
	}
}

func TestCtrlLRepaints(t *testing.T) {
	_, cmd := newModel([]byte("x"), "").Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("no command returned")
	}

	if run(cmd) != tea.ClearScreen() {
		t.Error("ctrl+l does not repaint the screen")
	}
}

func TestLanguageTheme(t *testing.T) {
	if got := languageTheme(true); got != "catppuccin-mocha" {
		t.Errorf("dark theme = %q", got)
	}

	if got := languageTheme(false); got != "catppuccin-latte" {
		t.Errorf("light theme = %q", got)
	}
}

// run calls cmd and returns its message, or nil if it doesn't return within
// a second (commands such as the cursor blink wait on a timer).
func run(cmd tea.Cmd) tea.Msg {
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()

	select {
	case msg := <-done:
		return msg
	case <-time.After(time.Second):
		return nil
	}
}

// update sizes the editor, then sends msg.
func update(t *testing.T, m model, msg tea.Msg) model {
	t.Helper()

	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 10})
	next, _ = next.Update(msg)

	return next.(model)
}

// screen renders m with an 80x10 size and strips ANSI styling.
func screen(t *testing.T, m model) string {
	t.Helper()

	m.editor.SetSize(80, 10)

	return ansi.Strip(m.View().Content)
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(data)
}

func TestIsEmpty(t *testing.T) {
	for _, in := range []string{"", "\n", "  \n\t\n"} {
		if !isEmpty([]byte(in)) {
			t.Errorf("isEmpty(%q) = false, want true", in)
		}
	}

	for _, in := range []string{"x", "\n./main.go:1:1: error\n"} {
		if isEmpty([]byte(in)) {
			t.Errorf("isEmpty(%q) = true, want false", in)
		}
	}
}

// TestOpenMsg checks gx reaches open.Link and a refusal is shown; which
// links are opened is tested in internal/open.
func TestOpenMsg(t *testing.T) {
	refused := errors.New("gx: refused")

	var targets []string
	orig := openLink
	openLink = func(target string) error {
		targets = append(targets, target)
		if target == "./evil.command" {
			return refused
		}
		return nil
	}
	t.Cleanup(func() { openLink = orig })

	m := update(t, newModel([]byte("x"), ""), goeditor.OpenMsg{Target: "https://example.com"})
	m = update(t, m, goeditor.OpenMsg{Target: "./evil.command"})

	if len(targets) != 2 || targets[0] != "https://example.com" || targets[1] != "./evil.command" {
		t.Fatalf("targets = %q, want both passed to open.Link", targets)
	}

	if got := screen(t, m); !strings.Contains(got, refused.Error()) {
		t.Errorf("screen does not show the refusal:\n%s", got)
	}
}
