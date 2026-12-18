package ui

import (
	"fmt"
	"slices"
	"strings"

	"stave-tui/internal/practice"
	"stave-tui/internal/theory"
)

const maxSeconds = 600

func (s Settings) seconds() int {
	if s.Seconds == 0 {
		return 10
	}
	return s.Seconds
}

func (s Settings) ValidTimer() bool { return s.Seconds >= 0 && s.Seconds <= maxSeconds }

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
	case k == timerKey:
		m.previewCountdown = !m.previewCountdown
	case k == lessKey:
		m.previewSeconds = max(1, m.previewSeconds-1)
	case k == moreKey:
		m.previewSeconds = min(maxSeconds, m.previewSeconds+1)
	case k == fastKey:
		m.previewFast = !m.previewFast
	case k == "enter":
		m.Settings.SymbolMode = m.previewMode
		m.Settings.FastMode = m.previewFast
		m.Settings.Countdown, m.Settings.Seconds = m.previewCountdown, m.previewSeconds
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
	mode := m.text("Free", "自由模式")
	if m.previewCountdown {
		mode = m.text("Countdown", "倒计时模式")
	}
	fmt.Fprintf(&b, m.text("%s Timer [%s]  %s/%s limit %ds per question\n", "%s 计时 [%s]  %s/%s 每题限时 %d 秒\n"), timerKey, mode, lessKey, moreKey, m.previewSeconds)
	fmt.Fprintf(&b, m.text("\n%s prev    %s next\nEnter apply  %s cancel\n%s", "\n%s 上一项    %s 下一项\nEnter 应用  %s 取消\n%s"), prev, forward, escapeHint, m.common())
	return b.String()
}
