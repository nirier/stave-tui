package ui

import (
	"fmt"
	"slices"
	"strings"

	"stave-tui/internal/practice"
	"stave-tui/internal/theory"
)

// The empty mode keeps older settings files on automatic detection.
func symbolModes() []string { return []string{"", "unicode", "ascii"} }

func (s Settings) ValidSymbolMode() bool { return slices.Contains(symbolModes(), s.SymbolMode) }

func (m *Model) standardSymbols() bool {
	mode := m.Settings.SymbolMode
	if m.settingsOpen {
		mode = m.previewMode
	}
	return mode == "unicode" || (mode == "" && m.autoSymbols)
}

func (m *Model) settingsKeypress(k string) {
	modes := symbolModes()
	i := slices.Index(modes, m.previewMode)
	switch {
	case matches(prev, k):
		m.previewMode = modes[(i+len(modes)-1)%len(modes)]
	case matches(forward, k):
		m.previewMode = modes[(i+1)%len(modes)]
	case k == fastKey:
		m.previewFast = !m.previewFast
	case k == "enter":
		m.Settings.SymbolMode = m.previewMode
		m.Settings.FastMode = m.previewFast
		m.settingsOpen = false
	case k == "esc":
		m.settingsOpen = false
	}
}

func (m *Model) displaySettings() string {
	state := m.text("Off", "关")
	if m.previewFast {
		state = m.text("On", "开")
	}
	labels := map[string]string{"": m.text("Automatic", "自动"), "unicode": m.text("Standard", "标准"), "ascii": m.text("Simplified", "简化")}
	var b strings.Builder
	fmt.Fprintln(&b, m.accent(m.text("Settings  /  Staff symbols", "设置  /  五线谱符号")))
	fmt.Fprintln(&b)
	for _, mode := range symbolModes() {
		label := labels[mode]
		if mode == "" {
			result := "ascii"
			if m.autoSymbols {
				result = "unicode"
			}
			label += " (" + labels[result] + ")"
		}
		if mode == m.previewMode {
			fmt.Fprintln(&b, m.accent("> "+label))
		} else {
			fmt.Fprintln(&b, "  "+label)
		}
	}
	fmt.Fprintln(&b)
	fmt.Fprintln(&b, m.staff(practice.Question{Clef: theory.Treble, Note: theory.Note{Letter: 3, Octave: 4, Alter: 1}, Mark: "#"}))
	fmt.Fprintf(&b, m.text("\n%s Fast mode [%s]  Skip ahead on correct answers\n", "\n%s 快速模式 [%s]  答对自动进入下一题\n"), fastKey, state)
	fmt.Fprintf(&b, m.text("\n%s prev    %s next\nEnter apply  %s cancel\n%s", "\n%s 上一项    %s 下一项\nEnter 应用  %s 取消\n%s"), prev, forward, escapeHint, m.common())
	return b.String()
}
