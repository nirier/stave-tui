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
		body = "Resize to 56x24  |  q quit"
	case m.help:
		body = m.accent("STAVE  /  Quick guide") + "\n\n" + `Read lines from bottom to top
  Treble    E G B D F     spaces    F A C E
  Bass      G B D F A     spaces    A C E G
  o note     # sharp     b flat     n natural

Degree 1 is the tonic in either direction.
Harmonic minor raises 7. Melodic minor raises
6 and 7 going up, then uses natural minor down.

A-G answers letter questions immediately.
1-7 answers degree questions immediately.
` + spellKeys + `

Misses stay in Review until answered correctly.
Progress saves when you quit.

? / Esc close    q quit`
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
	fmt.Fprintln(&b, m.accent("STAVE  /  Piano practice")+"           Correct / Total")
	for i, d := range m.Decks {
		switch i {
		case 0:
			fmt.Fprintln(&b, "\nNOTE READING")
		case 5:
			fmt.Fprintln(&b, "\nSCALE PRACTICE")
		case 10:
			fmt.Fprintln(&b, "\nREVIEW")
		}
		s := m.Progress.Scores[d.Name]
		name := d.Name
		if name == "Review" {
			name = fmt.Sprintf("Missed questions (%d)", len(m.Progress.Missed))
		}
		score := "--"
		if s.Attempts > 0 {
			score = fmt.Sprintf("%d/%d  %.0f%%", s.Correct, s.Attempts, 100*float64(s.Correct)/float64(s.Attempts))
		}
		line := fmt.Sprintf("%-28s %s", name, score)
		if i == m.Settings.Cursor {
			fmt.Fprintln(&b, m.accent("> "+line))
		} else {
			fmt.Fprintln(&b, "  "+line)
		}
	}
	fmt.Fprintf(&b, "\n%s prev    %s next\nEnter start    %s", prev, forward, common)
	return b.String()
}
func (m *Model) exercise() string {
	r := m.round
	title := r.Skill
	if r.Review {
		title = "Review / " + title
	}
	lines := []string{m.accent("STAVE  /  " + title), r.Prompt}
	if r.Grand {
		lines = []string{m.accent(title + "  /  " + r.Prompt)}
	}
	if r.Clef != "" {
		lines = append(lines, staff(r.Question))
	} else {
		lines = append(lines, "")
	}
	if r.Submitted != "" {
		result := "Correct!  " + r.Answer
		if r.Submitted != r.Answer {
			result = "You chose " + r.Submitted + "    Correct answer: " + r.Answer
		}
		lines = append(lines, m.accent(result), "Enter next    Esc menu    "+common)
	} else {
		hint := "A-G answer"
		switch r.Rule {
		case practice.Degree:
			hint = "1-7 answer"
		case practice.Spell:
			lines = append(lines, "Your note: "+m.input+"_")
			hint = spellKeys
		}
		lines = append(lines, hint, "Esc menu    "+common)
	}
	return strings.Join(lines, "\n")
}
