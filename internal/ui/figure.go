package ui

import (
	"fmt"
	"strings"

	"stave-tui/internal/practice"
	"stave-tui/internal/theory"
)

func (m *Model) figureAnswer(k string) {
	r := m.round
	s := &m.study
	answer := ""
	switch r.Rule {
	case practice.Keyboard:
		s.position = move(k, s.position, 24)
		if k == "enter" {
			answer = theory.PianoKey(r.KeyboardStart(), s.position).Scientific()
		}
	case practice.Place:
		// Up on the screen means a higher staff position.
		if matches("up/k", k) {
			k = "right"
		} else if matches("down/j", k) {
			k = "left"
		}
		s.position = move(k, s.position, 13)
		if k == "enter" {
			answer = theory.At(r.Clef.Bottom() + s.position - 2).Scientific()
		}
	case practice.Octave:
		if len(k) == 1 && strings.Contains("ABCDEFGabcdefg", k) {
			m.input = strings.ToUpper(k)
		}
		if len(k) == 1 && strings.Contains("23456", k) && m.input != "" {
			answer = m.input + k
		}
	case practice.Read:
		if len(k) == 1 && strings.Contains("ABCDEFGabcdefg", k) && len(m.input) < r.Figure.Count {
			m.input += strings.ToUpper(k)
		}
		if k == "backspace" && len(m.input) > 0 {
			m.input = m.input[:len(m.input)-1]
		}
		if k == "enter" && len(m.input) == r.Figure.Count {
			answer = m.input
		}
	case practice.Distance, practice.Chord, practice.Rhythm:
		keys := "1234"
		if r.Rule == practice.Distance {
			keys = "12345678"
		}
		if len(k) == 1 && strings.Contains(keys, k) {
			answer = k
		}
	}
	if answer != "" {
		m.scheduleError = r.Submit(&m.Progress, answer, m.now()) != nil
	}
}

func (m *Model) figurePrompt(q practice.Question) (string, string) {
	switch q.Rule {
	case practice.Keyboard:
		return m.text("Select the matching piano key.", "选择与谱面对应的琴键。"), m.text("h/j/k/l arrows move   Enter submit", "h/j/k/l 方向键选键   Enter 提交")
	case practice.Octave:
		return m.text("Name the letter and octave.", "写出音名字母和八度。"), m.text("A-G letter, then 2-6 octave submits", "A-G 音名，再按 2-6 输入八度并提交")
	case practice.Place:
		return m.text("Place on the staff  ", "在谱上标出  ") + q.Answer, m.text("k/l up  h/j down  arrows move  Enter submit", "k/l 上移  h/j 下移  方向键移动  Enter 提交")
	case practice.Signature:
		mode := theory.Major
		if strings.HasPrefix(q.Prompt, string(theory.Natural)) {
			mode = theory.Natural
		}
		return m.term(string(mode)) + m.text(" / Name the tonic.", " / 写出主音。"), m.spelling()
	case practice.Context:
		return m.text("Spell the last note, including alterations.", "写出最后一个音的音名，含升降记号。"), m.spelling()
	case practice.Distance:
		return m.text("Diatonic interval number, count both notes.", "判断音程度数，首尾两个音都计入。"), m.text("1-8 interval number", "1-8 音程度数")
	case practice.Chord:
		return m.text("Identify the root-position triad.", "识别原位三和弦。"), m.text("1 major  2 minor  3 diminished  4 augmented", "1 大三和弦  2 小三和弦  3 减三和弦  4 增三和弦")
	case practice.Rhythm:
		return m.text("4/4   How many beats including rests?", "4/4 拍   这组音符和休止符共几拍？"), m.text("1-4 beats", "1-4 拍")
	case practice.Read:
		return m.text("Read all letters from left to right.", "从左到右输入所有音名字母。"), m.text("A-G notes   Backspace undo   Enter submit", "A-G 音名   Backspace 撤销   Enter 提交")
	}
	return "", ""
}

func (m *Model) figureView() string {
	r := m.round
	prompt, hint := m.figurePrompt(r.Question)
	title := m.term(r.Skill)
	if r.Drill {
		title = m.text("Drill / ", "强化 / ") + title
	} else if r.Review {
		title = m.text("Review / ", "复习 / ") + title
	}
	if m.study.batch != nil {
		title += fmt.Sprintf("  %d/%d", m.study.step+1, len(m.study.batch))
	}
	lines := []string{column(m.accent(title), 40) + m.timerLabel(), prompt}
	switch r.Rule {
	case practice.Keyboard, practice.Octave, practice.Place:
		q := r.Question
		if q.Rule == practice.Place {
			q.Note = theory.At(q.Clef.Bottom() + m.study.position - 2)
		}
		lines = append(lines, strings.Split(m.staff(q), "\n")...)
		if q.Rule == practice.Keyboard {
			lines = append(lines, piano(q.KeyboardStart(), m.study.position)...)
		}
	case practice.Rhythm:
		lines = append(lines, "", "        |  "+strings.ReplaceAll(r.Prompt, " ", "    ")+"  |", "",
			m.text("W whole  H half  Q quarter  E eighth", "W 全音符  H 二分音符  Q 四分音符  E 八分音符"),
			m.text("R quarter rest    One beat = one quarter", "R 四分休止符    四分音符为一拍"))
	default:
		lines = append(lines, m.scoreRows(r.Question)...)
	}
	if !r.Done() {
		switch r.Rule {
		case practice.Octave, practice.Signature, practice.Context, practice.Read:
			lines = append(lines, m.text("Input  ", "输入  ")+m.input+"_")
		}
	} else {
		correct := m.answerName(r.Question, r.Answer)
		result := m.text("Correct!  ", "答对了！  ") + correct
		if r.Submitted != r.Answer {
			result = m.text("Your answer ", "作答 ") + m.response(r.Submitted) + m.text("   Correct ", "   正解 ") + correct
		}
		lines = append(lines, m.accent(result))
		hint = m.text("Enter next   i explain", "Enter 下一题   i 解析")
	}
	if m.scheduleError {
		lines[0] = m.text("Scheduling failed. Esc to return.", "复习调度失败，按 Esc 返回。")
	}
	lines = append(lines, m.practiceControls())
	return m.panel(lines, hint)
}

func piano(octave, cursor int) []string {
	black, white, marker := []byte(strings.Repeat(" ", 44)), []byte(strings.Repeat(" ", 44)), []byte(strings.Repeat(" ", 44))
	white[0] = '|'
	x := 0
	for i := range 24 {
		note := theory.PianoKey(octave, i)
		center := x
		if note.Alter == 0 {
			center = x + 2
			white[x+1] = note.Name()[0]
			white[x+2] = byte('0' + note.Octave)
			x += 3
			white[x] = '|'
		} else {
			black[center] = '#'
		}
		if i == cursor {
			marker[center] = '^'
		}
	}
	return []string{string(black), string(white), string(marker)}
}

// Lay out the key, accidentals, barline and simultaneous or successive
// noteheads on separate columns. All calculations are in staff positions.
func (m *Model) scoreRows(q practice.Question) []string {
	sig := q.Figure.Signature.SignatureNotes(q.Clef)
	notes := q.Written()
	bottom, top := 0, 8
	include := func(i int) { pos := i - q.Clef.Bottom(); bottom = min(bottom, pos); top = max(top, pos) }
	for _, n := range sig {
		include(n.Index())
	}
	for _, n := range notes {
		include(n.Index)
	}
	line, bar, head := "-", "|", "o"
	mark := func(v string) string { return v }
	if m.standardSymbols() {
		line, bar, head = "─", "│", "◯"
		mark = func(v string) string { return map[string]string{"#": "♯", "b": "♭", "n": "♮"}[v] }
	}
	var result []string
	for y := top; y >= bottom; y-- {
		row := strings.Split(strings.Repeat(" ", 37), "")
		if y >= 0 && y <= 8 && y%2 == 0 {
			for i := range row {
				row[i] = line
			}
		}
		for i, n := range sig {
			if n.Index() == q.Clef.Bottom()+y {
				row[1+2*i] = mark(n.Mark())
			}
		}
		start := 2*len(sig) + 2
		for i, n := range notes {
			x := start + (2*i+1)*(36-start)/(2*len(notes))
			if q.Rule == practice.Chord {
				x = 20
			}
			if q.Figure.Bar > 0 && i == q.Figure.Bar && y >= 0 && y <= 8 {
				row[x-4] = bar
			}
			pos := n.Index - q.Clef.Bottom()
			if y%2 == 0 && (y > 8 && pos >= y || y < 0 && pos <= y) {
				for j := x - 2; j <= x+2; j++ {
					row[j] = line
				}
			}
			if pos == y {
				row[x] = head
				if n.Mark != "" {
					row[x-3] = mark(n.Mark)
				}
			}
		}
		label := ""
		if m.standardSymbols() && y >= 0 && y <= 8 {
			label = clefArt(q.Clef)[8-y]
		} else if y == 4 {
			label = m.term(string(q.Clef))
		}
		result = append(result, column(label, 9)+bar+strings.Join(row, "")+bar)
	}
	return result
}

func (m *Model) figureLabel(q practice.Question) string {
	switch q.Rule {
	case practice.Keyboard, practice.Place, practice.Octave:
		return m.term(string(q.Clef)) + "  " + q.Note.Scientific()
	case practice.Rhythm:
		return "4/4  " + q.Prompt
	case practice.Signature:
		prompt, _ := m.figurePrompt(q)
		return prompt + "  " + m.term(q.Figure.Signature.String())
	default:
		var parts []string
		for i, n := range q.Resolved() {
			if i > 0 && i == q.Figure.Bar {
				parts = append(parts, "|")
			}
			parts = append(parts, n.Scientific())
		}
		return m.term(string(q.Clef)) + "  " + strings.Join(parts, " ")
	}
}

func (m *Model) figureExplanation(q practice.Question) []string {
	switch q.Rule {
	case practice.Keyboard, practice.Place, practice.Octave:
		anchor, steps := theory.Landmark(q.Clef, q.Note)
		return []string{fmt.Sprintf(m.text("Landmark %s   Steps %+d", "地标音 %s   移动级数 %+d"), anchor.Scientific(), steps),
			m.text("Octave numbers change at C. Middle C is C4.", "每到 C，八度编号改变。中央 C 是 C4。"),
			m.text("A sharp moves one piano key to the right.", "升号表示在键盘上向右移动一个半音。")}
	case practice.Signature:
		sig := q.Figure.Signature
		return []string{m.text("Major tonic   ", "大调主音  ") + sig.Degrees(theory.Major, theory.Up)[0].Name(),
			m.text("Relative minor tonic   ", "关系小调主音  ") + sig.Degrees(theory.Natural, theory.Up)[0].Name(),
			m.text("Minor starts on degree 6 of the relative major.", "关系小调从大调的第 6 级开始。")}
	case practice.Context:
		lines := []string{m.text("Key signature   ", "调号  ") + q.Figure.Signature.String()}
		switch {
		case q.Figure.Bar > 0:
			lines = append(lines, m.text("The barline resets the local accidental.", "跨过小节线后临时变音失效，重新按调号读。"))
		case q.Figure.Notes[0].Index != q.Figure.Notes[2].Index:
			lines = append(lines, m.text("A different octave still follows the key.", "临时记号不影响其他八度，仍按调号读。"))
		default:
			lines = append(lines, m.text("The first mark still applies at this position.", "同小节同谱位，首音的临时记号仍然生效。"))
		}
		return lines
	case practice.Distance:
		notes := q.Resolved()
		span := theory.Between(notes[0], notes[1])
		quality := map[string]string{"P": m.text("perfect", "纯"), "M": m.text("major", "大"), "m": m.text("minor", "小"), "A": m.text("augmented", "增"), "d": m.text("diminished", "减")}
		direction := m.text("Ascending", "上行")
		if span.Direction == theory.Down {
			direction = m.text("Descending", "下行")
		} else if span.Number == 1 {
			direction = m.text("Unison", "同音")
		}
		return []string{direction + "  " + quality[span.Quality] + fmt.Sprintf(" (%s%d)", span.Quality, span.Number),
			m.text("Count written letters, including both ends.", "数音名字母，起点和终点都算一级。")}
	case practice.Chord:
		notes := q.Resolved()
		return []string{m.text("Root   ", "根音  ") + notes[0].Name(),
			fmt.Sprintf(m.text("Stacked thirds   %d + %d semitones", "叠置三度   %d + %d 个半音"), notes[1].Pitch()-notes[0].Pitch(), notes[2].Pitch()-notes[1].Pitch()),
			m.text("1 major 4+3    2 minor 3+4", "1 大三 4+3    2 小三 3+4"),
			m.text("3 diminished 3+3    4 augmented 4+4", "3 减三 3+3    4 增三 4+4")}
	case practice.Rhythm:
		var parts []string
		for v := range strings.FieldsSeq(q.Prompt) {
			parts = append(parts, fmt.Sprintf("%g", float64(theory.Value(v).Eighths())/2))
		}
		return []string{strings.Join(parts, " + ") + " = " + q.Answer, m.text("R counts one silent beat. Two E make one beat.", "R 休止一拍，两个 E 合计一拍。")}
	case practice.Read:
		notes := q.Resolved()
		var steps []string
		for i := 1; i < len(notes); i++ {
			steps = append(steps, fmt.Sprintf("%+d", notes[i].Index()-notes[i-1].Index()))
		}
		return []string{m.text("Letter steps from the first note", "从第一个音起依次移动的级数"), strings.Join(steps, "  "), m.text("0 repeats, + goes up, - goes down.", "0 重复，+ 上行，- 下行。")}
	}
	return nil
}

func (m *Model) answerName(q practice.Question, answer string) string {
	if q.Rule != practice.Chord {
		return answer
	}
	return map[string]string{
		"1": m.text("1 major", "1 大三和弦"),
		"2": m.text("2 minor", "2 小三和弦"),
		"3": m.text("3 diminished", "3 减三和弦"),
		"4": m.text("4 augmented", "4 增三和弦"),
	}[answer]
}
