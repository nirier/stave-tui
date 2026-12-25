package ui

import (
	lg "charm.land/lipgloss/v2"
	"fmt"
	"stave-tui/internal/practice"
	"stave-tui/internal/theory"
	"strings"
)

func (s studyState) clef() theory.Clef {
	if s.bass {
		return theory.Bass
	}
	return theory.Treble
}

func (m *Model) selection() []practice.Deck {
	s := &m.study
	f := s.filters
	filter := practice.Filter{Low: 14 + f[2], High: 14 + f[3], Clef: []theory.Clef{"", theory.Treble, theory.Bass}[f[1]], Lines: f[4] == 1, Spaces: f[4] == 2, Weak: f[5] == 1, Slow: f[5] == 2}
	if f[0] > 0 {
		filter.Deck = m.Catalog[f[0]-1].Name
	}
	return filter.Select(m.Catalog, s.analysis)
}

func (m *Model) focusKey(k string) {
	s := &m.study
	plan := practice.Plan{Limit: s.size(), New: s.size(), Drill: true}
	var decks []practice.Deck
	switch s.page {
	case heat:
		if k == "c" {
			s.bass = !s.bass
		}
		s.row = move(k, s.row, 17)
		if k != "enter" {
			return
		}
		pos := s.clef().Bottom() + 12 - s.row
		f := practice.Filter{Clef: s.clef(), Low: pos, High: pos}
		for _, d := range f.Select(m.Catalog, s.analysis) {
			if d.Cards[0].Rule == practice.Letter {
				decks = append(decks, d)
			}
		}
	case confusion:
		list := s.analysis.Confusions
		s.row = move(k, s.row, len(list))
		if k != "enter" || len(list) == 0 {
			return
		}
		decks = []practice.Deck{{Cards: []practice.Question{list[s.row].Question}}}
	case lessons:
		s.row = move(k, s.row, 6)
		if k != "enter" {
			return
		}
		decks = practice.Lesson(m.Catalog, s.row)
		plan.Limit = 100
	case custom:
		lengths := []int{len(m.Catalog) + 1, 3, 29, 29, 3, 3, 2}
		switch k {
		case "j", "down", "k", "up":
			s.row = move(k, s.row, len(lengths))
		case "h", "left", "l", "right":
			s.filters[s.row] = move(k, s.filters[s.row], lengths[s.row])
		case "n":
			s.limit = (s.limit + 1) % 4
		case "enter":
			decks = m.selection()
			plan.Drill = s.filters[6] == 0
		}
		if k != "enter" {
			return
		}
	}
	m.startBatch(decks, plan)
}

func (m *Model) focusLines(lines []string) ([]string, string) {
	s := &m.study
	hint := m.text("h/j/k/l arrows move  Enter drill", "h/j/k/l 方向键移动  Enter 强化")
	switch s.page {
	case heat:
		c := s.clef()
		lines = append(lines, m.term(string(c))+m.text("   Letter   Accuracy   Median   N", "   字母题   正确率   中位用时  次数"))
		for i := range 17 {
			pos := 12 - i
			index := c.Bottom() + pos
			stats := s.analysis.Positions[c][index]
			bar := "     o     "
			if pos%2 == 0 {
				bar = "-----o-----"
				if pos < 0 || pos > 8 {
					bar = "   --o--   "
				}
			}
			label := "  -        --      --"
			if stats.Attempts > 0 {
				percent := 100 * stats.Correct / stats.Attempts
				grade := "!"
				if percent >= 90 {
					grade = "+"
				} else if percent >= 80 {
					grade = "~"
				}
				speed := "--"
				if stats.Correct > 0 {
					speed = fmt.Sprintf("%.2fs", stats.Median().Seconds())
				}
				label = fmt.Sprintf("%s %3d%%  %8s  %5d", grade, percent, speed, stats.Attempts)
				if m.color {
					color := map[string]string{"+": "#63DCC6", "~": "#E5AE44", "!": "#FF7777"}[grade]
					bar = lg.NewStyle().Foreground(lg.Color(color)).Render(bar)
				}
			}
			lines = append(lines, m.option(i == s.row, fmt.Sprintf("%s  %s  %s", bar, theory.At(index).Scientific(), label)))
		}
		lines = append(lines, m.text("+ >=90%  ~ >=80%  ! <80%   c change clef", "+ >=90%  ~ >=80%  ! <80%   c 切换谱表"))
	case confusion:
		list := s.analysis.Confusions
		if len(list) == 0 {
			return append(lines, m.text("No wrong answers yet. Timeouts excluded.", "暂无答错记录。超时单独统计。")), ""
		}
		lines = append(lines, m.text("Expected / submitted / count", "正解 / 误答 / 次数"))
		start := s.row / 12 * 12
		for i := start; i < min(len(list), start+12); i++ {
			item := list[i]
			lines = append(lines, m.option(i == s.row, fmt.Sprintf("%s / %s  x%d   %s", item.Question.Answer, item.Response, item.Count, m.term(item.Question.Skill))))
		}
		lines = append(lines, "", m.questionLabel(list[s.row].Question))
	case custom:
		f := s.filters
		all := m.text("All", "全部")
		deck := all
		if f[0] > 0 {
			deck = m.term(m.Catalog[f[0]-1].Name)
		}
		names := []string{m.text("Exercise", "练习"), m.text("Clef", "谱表"), m.text("Low", "最低音"), m.text("High", "最高音"), m.text("Position", "位置"), m.text("Focus", "重点"), m.text("Mode", "模式")}
		values := []string{deck, []string{all, m.term("Treble"), m.term("Bass")}[f[1]], theory.At(14 + f[2]).Scientific(), theory.At(14 + f[3]).Scientific(),
			[]string{all, m.text("Lines", "线"), m.text("Spaces", "间")}[f[4]], []string{all, m.text("Accuracy <80%", "正确率低于 80%"), m.text("Median >3s", "中位用时超过 3 秒")}[f[5]], []string{m.text("Drill only", "强化，不改排期"), m.text("FSRS due + new", "FSRS 到期题和新题")}[f[6]]}
		for i, name := range names {
			lines = append(lines, m.option(s.row == i, column(name, 18)+values[i]))
		}
		n := 0
		for _, d := range m.selection() {
			n += len(d.Cards)
		}
		lines = append(lines, "", fmt.Sprintf(m.text("Matching %d   Session limit %s", "匹配 %d   本轮题数上限 %s"), n, m.sizeLabel()),
			m.text("Range applies to staff prompts only.", "音域仅用于谱面题。"),
			m.text("j/k up/down row     h/l left/right change", "j/k 上下键选择项目   h/l 左右键调整"))
		hint = m.text("n size  Enter start", "n 题数  Enter 开始")
	case lessons:
		titles := []string{m.text("Landmarks", "地标音"), m.text("One step", "相邻音"), m.text("Two steps", "三度跳进"), m.text("Both clefs", "高低音谱表"), m.term("Ledger lines"), m.term("Grand staff")}
		for i, title := range titles {
			var correct, total int
			for _, q := range practice.Lesson(m.Catalog, i)[0].Cards {
				stats := s.analysis.Cards[q]
				total += stats.Attempts
				correct += stats.Correct
			}
			lines = append(lines, m.option(s.row == i, fmt.Sprintf("%d  %s %d/%d", i+1, column(title, 24), correct, total)))
		}
		tips := []string{m.text("Find C4 on the short line between staves.", "中央 C 在两谱表之间的短加线上。"), m.text("Line to next space is one step.", "从线到相邻的间，移动一级。"), m.text("Line to next line is a third.", "从线到相邻的线，距离是三度。"), m.text("Read the clef before naming the note.", "先看谱号，再判断音名。"), m.text("Keep alternating lines and spaces.", "加线和间依然交替排列。"), m.text("Use middle C to connect both staves.", "用中央 C 连接高低音谱表。")}
		lines = append(lines, "", tips[s.row], "", m.text("Treble  G4 line 2    C5 space 3", "高音谱表  G4 第二线    C5 第三间"), m.text("Bass    F3 line 4    C3 space 2", "低音谱表  F3 第四线    C3 第二间"), m.text("i explains each answer. Drills keep FSRS intact.", "答题后按 i 看解析。课程强化不改排期。"))
	}
	return lines, hint
}

func (m *Model) explanation(q practice.Question) string {
	lines := []string{m.accent(m.text("STAVE / Explanation", "STAVE / 答题解析")), m.term(q.Skill), "", m.questionLabel(q), m.text("Correct answer  ", "正确答案  ") + m.answerName(q, q.Answer), ""}
	if q.Extended() {
		return m.panel(append(lines, m.figureExplanation(q)...), m.text("i / Enter close", "i / Enter 关闭"))
	}
	if q.Clef != "" {
		anchor, delta := theory.Landmark(q.Clef, q.Note)
		lines = append(lines, fmt.Sprintf(m.text("Nearest landmark  %s    Steps %+d", "最近地标音  %s    移动级数 %+d"), anchor.Scientific(), delta),
			m.text("Up one line or space = next letter.", "每向上移动一个线或间，音名就前进一级。"))
		if q.Mark != "" {
			lines = append(lines, m.text("Read the mark without moving the note.", "临时变音记号改变音高，谱位保持不变。"), m.text("# raises, b lowers, n restores the natural.", "# 升半音，b 降半音，n 还原。"))
		}
	} else {
		label, _, _ := strings.Cut(q.Prompt, " / ")
		for sig := theory.Signature(-7); sig <= 7; sig++ {
			kind := theory.Kind(q.Skill)
			direction := theory.Up
			if q.Skill == "Key signatures" {
				kind = theory.Kind(label)
				if !strings.Contains(q.Prompt, " / "+sig.String()+" / ") {
					continue
				}
			} else {
				if strings.HasSuffix(label, "descending") {
					direction = theory.Down
				}
				if !strings.HasPrefix(label, sig.Degrees(kind, direction)[0].Name()+" ") {
					continue
				}
			}
			notes := sig.Degrees(kind, direction)
			var names []string
			for _, n := range notes {
				names = append(names, n.Name())
			}
			lines = append(lines, m.text("Count from the tonic, starting at 1.", "从主音开始数，主音是第 1 级。"), strings.Join(names, "  "))
			if kind == theory.Harmonic {
				lines = append(lines, m.text("Raise degree 7.", "和声小调升高第 7 级。"))
			}
			if kind == theory.Melodic {
				lines = append(lines, m.text("Raise 6 and 7 ascending only.", "旋律小调仅上行升高第 6、7 级。"))
			}
			break
		}
	}
	return m.panel(lines, m.text("i / Enter close", "i / Enter 关闭"))
}
