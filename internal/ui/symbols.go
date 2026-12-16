package ui

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type symbolsMsg bool

func (m *Model) Init() tea.Cmd {
	return func() tea.Msg {
		return symbolsMsg(useSymbols(os.Getenv, musicFontAvailable))
	}
}

func useSymbols(env func(string) string, probe func() bool) bool {
	switch env("STAVE_SYMBOLS") {
	case "unicode":
		return true
	case "ascii":
		return false
	}
	if env("SSH_CONNECTION") != "" || env("SSH_TTY") != "" || env("TERM") == "dumb" || env("TERM") == "linux" {
		return false
	}
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if locale := strings.ToLower(env(key)); locale != "" {
			if !strings.Contains(locale, "utf-8") && !strings.Contains(locale, "utf8") {
				return false
			}
			break
		}
	}
	return probe()
}

// Fontconfig can identify available fallback fonts, but the terminal
// ultimately chooses which font to use for each character.
func musicFontAvailable() bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "fc-list", ":charset=25ef 2500 2502 266d-266f 2800-28ff", "family").Output()
	return err == nil && len(strings.TrimSpace(string(out))) > 0
}
