package ui

import (
	lg "charm.land/lipgloss/v2"
	"strings"
)

// Five rows of bits per character keep feedback legible in ASCII mode.
func largeAnswer(answer string) string {
	glyphs := map[rune][5]int{
		'A': {14, 17, 31, 17, 17}, 'B': {30, 17, 30, 17, 30}, 'C': {15, 16, 16, 16, 15},
		'D': {30, 17, 17, 17, 30}, 'E': {31, 16, 30, 16, 31}, 'F': {31, 16, 30, 16, 16}, 'G': {15, 16, 23, 17, 15},
		'1': {4, 12, 4, 4, 14}, '2': {30, 1, 14, 16, 31}, '3': {30, 1, 14, 1, 30}, '4': {18, 18, 31, 2, 2},
		'5': {31, 16, 30, 1, 30}, '6': {14, 16, 30, 17, 14}, '7': {31, 2, 4, 8, 8},
		'#': {10, 31, 10, 31, 10}, 'b': {16, 16, 30, 17, 30},
	}
	var rows [5]string
	for i := range rows {
		for _, ch := range answer {
			if rows[i] != "" {
				rows[i] += " "
			}
			for bit := 4; bit >= 0; bit-- {
				if glyphs[ch][i]&(1<<bit) != 0 {
					rows[i] += "#"
				} else {
					rows[i] += " "
				}
			}
		}
	}
	return strings.Join(rows[:], "\n")
}

func (m *Model) mistake() (string, string) {
	r := m.round
	bad, good := m.text("Wrong: ", "答错："), m.text("Correct answer: ", "正确答案：")
	if r.Grand {
		good = m.text("Right: ", "正确：")
	}
	panel := func(label, answer string) string {
		return lg.JoinVertical(lg.Center, label+answer, largeAnswer(answer))
	}
	wrong := panel(bad, r.Submitted)
	if r.TimedOut {
		wrong = m.text("Time up!", "超时！")
	}
	correct := panel(good, r.Answer)
	if m.color {
		wrong = lg.NewStyle().Bold(true).Foreground(lg.Color("#FF5555")).Render(wrong)
	}
	return wrong, m.accent(correct)
}
