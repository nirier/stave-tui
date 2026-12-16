package ui

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"fmt"
	"stave-tui/internal/practice"
	"strings"
)

func (m *Model) accent(s string) string {
	if !m.color {
		return s
	}
	return lg.NewStyle().Bold(true).Foreground(lg.Color("#63DCC6")).Render(s)
}
func (m *Model) View() tea.View {
	var body string
	switch {
	case m.small():
		body = m.text("Resize to 56x24  q quit  ", "请调整至 56x24  q 退出  ") + m.languageHint()
	case m.help:
		body = m.accent(m.text("STAVE  /  Quick guide", "STAVE  /  快速指南")) + "\n\n" + m.text(`Read lines from bottom to top
  Treble    E G B D F     spaces    F A C E
  Bass      G B D F A     spaces    A C E G
  o note     # sharp     b flat     n natural

Degree 1 is the tonic in either direction.
Harmonic minor raises 7. Melodic minor raises
6 and 7 going up, then uses natural minor down.

A-G answers letter questions immediately.
1-7 answers degree questions immediately.
`+m.spelling()+`

Misses stay in Review until answered correctly.
Progress saves when you quit.

? / Esc close    q quit  `, `五线谱从下往上读
  高音谱表  线 E G B D F   间 F A C E
  低音谱表  线 G B D F A   间 A C E G
  o 符头    # 升号    b 降号    n 还原号

音阶上行或下行时，主音都是第 1 级音。
和声小调升高第 7 级音。
旋律小调上行升高第 6、7 级音，
下行采用自然小调音阶。

音名字母题按 A-G 直接作答。
音级题按 1-7 直接作答。
`+m.spelling()+`

错题会保留在复习列表中，直到答对。
退出时自动保存进度。

? / Esc 关闭    q 退出  `) + m.languageHint()
	case m.round == nil:
		body = m.menu()
	default:
		body = m.exercise()
	}
	if !m.small() {
		body = lg.Place(m.width, m.height, lg.Center, lg.Center, body)
	}
	v := tea.NewView(body)
	v.AltScreen = true
	return v
}
func (m *Model) menu() string {
	var b strings.Builder
	fmt.Fprintln(&b, m.accent(m.text("STAVE  /  Piano practice", "STAVE  /  钢琴练习"))+m.text("           Correct / Total", "             正确 / 总数"))
	for i, d := range m.Decks {
		switch i {
		case 0:
			fmt.Fprintln(&b, m.text("\nNOTE READING", "\n识谱练习"))
		case 5:
			fmt.Fprintln(&b, m.text("\nSCALE PRACTICE", "\n音阶练习"))
		case 10:
			fmt.Fprintln(&b, m.text("\nREVIEW", "\n复习"))
		}
		s := m.Progress.Scores[d.Name]
		name := m.term(d.Name)
		if name == "Review" {
			name = fmt.Sprintf(m.text("Missed questions (%d)", "错题 (%d)"), len(m.Progress.Missed))
		}
		score := "--"
		if s.Attempts > 0 {
			score = fmt.Sprintf("%d/%d  %.0f%%", s.Correct, s.Attempts, 100*float64(s.Correct)/float64(s.Attempts))
		}
		line := column(name, 29) + score
		if i == m.Settings.Cursor {
			fmt.Fprintln(&b, m.accent("> "+line))
		} else {
			fmt.Fprintln(&b, "  "+line)
		}
	}
	fmt.Fprintf(&b, m.text("\n%s prev    %s next\nEnter start    %s", "\n%s 上一项    %s 下一项\nEnter 开始    %s"), prev, forward, m.common())
	return b.String()
}
func (m *Model) exercise() string {
	r := m.round
	title := m.term(r.Skill)
	if r.Review {
		title = m.text("Review / ", "复习 / ") + title
	}
	lines := []string{m.accent("STAVE  /  " + title), m.prompt(r.Prompt)}
	if r.Grand {
		lines = []string{m.accent(title + "  /  " + m.prompt(r.Prompt))}
	}
	if r.Clef != "" {
		lines = append(lines, m.staff(r.Question))
	} else {
		lines = append(lines, "")
	}
	if r.Submitted != "" {
		result := m.text("Correct!  ", "答对了！  ") + r.Answer
		if r.Submitted != r.Answer {
			result = m.text("You chose ", "你的答案：") + r.Submitted + m.text("    Correct answer: ", "    正确答案：") + r.Answer
		}
		lines = append(lines, m.accent(result), m.text("Enter next    Esc menu    ", "Enter 下一题  Esc 菜单  ")+m.common())
	} else {
		hint := m.text("A-G answer", "A-G 作答")
		switch r.Rule {
		case practice.Degree:
			hint = m.text("1-7 answer", "1-7 作答")
		case practice.Spell:
			lines = append(lines, m.text("Your note: ", "你的音名：")+m.input+"_")
			hint = m.spelling()
		}
		lines = append(lines, hint, m.text("Esc menu    ", "Esc 菜单    ")+m.common())
	}
	return strings.Join(lines, "\n")
}
