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

`+dashboardKey+` dashboard from menu. Enter starts a deck.
FSRS schedules due questions before new ones.
Misses stay in Review until answered correctly.
`+settingsKey+` settings   `+practiceFastKey+` toggle fast mode in practice
Fast mode skips ahead on correct answers.
After mistakes, press Enter to continue.
Settings: `+timerKey+` timer, `+lessKey+`/`+moreKey+` seconds. Timeout = miss.
Press `+earlyKey+` when offered to review early.
Progress saves when you quit.
? / `+escapeHint+` close    q quit  `, `五线谱从下往上读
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

菜单按 `+dashboardKey+` 查看学习看板，Enter 开始练习。
FSRS 优先安排到期复习，再出新题。
错题会保留在复习列表中，直到答对。
`+settingsKey+` 设置   练习中按 `+practiceFastKey+` 切换快速模式
快速模式答对自动继续，答错按 Enter 继续。
设置中按 `+timerKey+` 切换计时，`+lessKey+`/`+moreKey+` 调整秒数。超时算错。
看到提前复习提示时按 `+earlyKey+` 继续练习。
退出时自动保存进度。
? / `+escapeHint+` 关闭    q 退出  `) + m.languageHint()
	case m.settingsOpen:
		body = m.displaySettings()
	case m.focus != nil:
		body = m.dashboard()
	case m.round == nil:
		body = m.menu()
	default:
		body = m.exercise()
	}
	if !m.small() {
		if !m.help && !m.settingsOpen {
			body = lg.Place(56, 24, lg.Left, lg.Top, body)
		}
		body = lg.Place(m.width, m.height, lg.Center, lg.Center, body)
	}
	v := tea.NewView(body)
	v.AltScreen = true
	return v
}
func (m *Model) menu() string {
	var b strings.Builder
	const scoreColumn = 31
	title := m.accent(m.text("STAVE  /  Piano practice", "STAVE  /  钢琴练习"))
	fmt.Fprintln(&b, column(title, scoreColumn)+m.text("Correct / Total", "正确 / 总数"))
	for i, d := range m.Decks {
		switch i {
		case 0:
			fmt.Fprintln(&b, m.text("\nNOTE READING", "\n识谱练习"))
		case 5:
			fmt.Fprintln(&b, m.text("\nSCALE PRACTICE", "\n音阶练习"))
		case 10:
			fmt.Fprintln(&b, m.text("\nREVIEW                 All review results", "\n复习                           全部复习成绩"))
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
		line := column(name, scoreColumn-2) + score
		if i == m.Settings.Cursor {
			fmt.Fprintln(&b, m.accent("> "+line))
		} else {
			fmt.Fprintln(&b, "  "+line)
		}
	}
	fmt.Fprintln(&b, dashboardKey+m.text(" dashboard", " 学习看板"))
	if m.exhausted {
		if m.nextDue.IsZero() {
			fmt.Fprintln(&b, m.text("No missed questions.", "暂无错题。"))
		} else {
			fmt.Fprintln(&b, m.text("Next review  ", "下次复习  ")+m.nextDue.Local().Format("2006-01-02 15:04:05")+"  "+m.text("Review early? ", "提前复习？")+earlyKey)
		}
	}
	b.WriteString(strings.Repeat("\n", max(0, 23-lg.Height(b.String()))))
	fmt.Fprintf(&b, m.text("%s prev    %s next\nEnter start  %s settings  %s", "%s 上一项    %s 下一项\nEnter 开始  %s 设置  %s"), prev, forward, settingsKey, m.common())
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
	lines[0] = column(lines[0], 41) + m.timerLabel()
	if r.Clef != "" {
		lines = append(lines, m.staff(r.Question))
	} else {
		lines = append(lines, "")
	}
	if r.Done() {
		if r.Submitted == r.Answer {
			lines = append(lines, m.accent(m.text("Correct!  ", "答对了！  ")+r.Answer))
		} else {
			wrong, correct := m.mistake()
			if r.Grand {
				lines[1] = lg.JoinHorizontal(lg.Center, lines[1], "  ", wrong+"\n\n"+correct)
			} else {
				lines = append(lines, lg.JoinHorizontal(lg.Top, wrong, "     ", correct))
			}
		}
		lines = append(lines, m.text("Enter next  ", "Enter下题 ")+escapeHint+m.text(" menu  ", " 菜单 ")+m.common())
	} else {
		hint := m.text("A-G answer", "A-G 作答")
		switch r.Rule {
		case practice.Degree:
			hint = m.text("1-7 answer", "1-7 作答")
		case practice.Spell:
			lines = append(lines, m.text("Your note: ", "你的音名：")+m.input+"_")
			hint = m.spelling()
		}
		lines = append(lines, hint, escapeHint+m.text(" menu  ", " 菜单 ")+m.common())
	}
	mode := m.text("Normal", "普通")
	if m.Settings.FastMode {
		mode = m.text("Fast", "快速")
	}
	controls := fmt.Sprintf(m.text("%s settings  %s switch [%s]", "%s 设置  %s 切换模式 [%s]"), settingsKey, practiceFastKey, mode)
	if m.scheduleError {
		lines[0] = m.text("Scheduling failed. Esc to return.", "复习调度失败，按 Esc 返回。")
	}
	if r.Grand && (!r.Done() || r.Submitted == r.Answer) {
		lines[len(lines)-2], lines[len(lines)-1] = lines[len(lines)-1], lines[len(lines)-2]+"  "+controls
	} else {
		lines = append(lines, controls)
	}
	// Keep the controls on the same rows across exercises.
	footer := len(lines) - 2
	if !r.Grand && !r.Done() {
		footer--
	}
	content := strings.Join(lines[:footer], "\n")
	hints := strings.Join(lines[footer:], "\n")
	return content + strings.Repeat("\n", max(1, 25-lg.Height(content)-lg.Height(hints))) + hints
}
