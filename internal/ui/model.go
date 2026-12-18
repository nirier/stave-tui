package ui

import (
	tea "charm.land/bubbletea/v2"
	"math/rand/v2"
	"stave-tui/internal/practice"
	"strings"
	"time"
)

type Settings struct {
	Cursor     int
	Chinese    bool
	SymbolMode string
	FastMode   bool
	Countdown  bool
	Seconds    int
}
type Model struct {
	Settings                 Settings
	focus                    []practice.Focus
	focusIndex               int
	Progress                 practice.Progress
	Decks                    []practice.Deck
	rng                      *rand.Rand
	now                      func() time.Time
	nextDue                  time.Time
	exhausted, scheduleError bool
	width, height            int
	color, help              bool
	autoSymbols              bool
	settingsOpen             bool
	previewMode              string
	previewFast              bool
	previewCountdown         bool
	previewSeconds           int
	early                    bool
	clock                    questionClock
	round                    *practice.Round
	input                    string
}

func New(decks []practice.Deck, color bool) *Model {
	return &Model{now: time.Now, Decks: append(decks, practice.Deck{Name: "Review"}), color: color, rng: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))}
}
func (m *Model) small() bool { return m.width < 56 || m.height < 24 }
func (m *Model) next() {
	d := m.Decks[m.Settings.Cursor]
	review := d.Name == "Review"
	if review {
		d.Cards = m.Progress.Missed
	}
	m.input = ""
	m.round = nil
	r, due, ok := m.Progress.DrawWithEarlyReview(d.Cards, m.rng, m.now(), m.early)
	m.nextDue, m.exhausted = due, !ok
	if ok {
		m.round = &r
	} else {
		m.early = false
	}
}

const (
	earlyKey        = "y"
	timerKey        = "t"
	lessKey         = "-"
	moreKey         = "+"
	dashboardKey    = "d"
	settingsKey     = "s"
	escapeAlias     = "ctrl+["
	escapeHint      = "Esc/" + escapeAlias
	fastKey         = "f"
	practiceFastKey = "ctrl+f"
	prev            = "h/k/left/up"
	forward         = "j/l/right/down"
	languageKey     = "ctrl+l"
	spellKeys       = "A-G  + sharp  - flat  n natural  Enter submit"
)

func matches(keys, k string) bool {
	for key := range strings.SplitSeq(keys, "/") {
		if key == k {
			return true
		}
	}
	return false
}
func (m *Model) handle(msg tea.Msg) tea.Cmd {
	switch v := msg.(type) {
	case symbolsMsg:
		m.autoSymbols = bool(v)
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case tea.KeyPressMsg:
		k := v.String()
		if k == escapeAlias {
			k = "esc"
		}
		if k == languageKey {
			m.Settings.Chinese = !m.Settings.Chinese
			return nil
		}
		if k == "q" {
			return tea.Quit
		}
		if m.small() {
			return nil
		}
		if k == "?" {
			m.help = !m.help
			return nil
		}
		if m.help {
			if k == "esc" {
				m.help = false
			}
			return nil
		}
		if m.settingsOpen {
			m.settingsKeypress(k)
			return nil
		}
		if m.focus != nil {
			m.dashboardKeypress(k)
			return nil
		}
		if k == settingsKey {
			m.settingsOpen = true
			m.previewMode = m.Settings.SymbolMode
			m.previewFast = m.Settings.FastMode
			m.previewCountdown = m.Settings.Countdown
			m.previewSeconds = m.Settings.seconds()
			return nil
		}
		if m.round != nil && k == practiceFastKey {
			m.Settings.FastMode = !m.Settings.FastMode
			return nil
		}
		if k == "esc" {
			m.early, m.exhausted = false, false
			m.scheduleError = false
			m.round = nil
			m.input = ""
			return nil
		}
		if m.round == nil {
			if k == earlyKey && m.exhausted && !m.nextDue.IsZero() {
				m.early = true
				m.next()
				return nil
			}
			m.exhausted = false
			n := len(m.Decks)
			switch {
			case k == dashboardKey:
				m.openDashboard()
			case matches(prev, k):
				m.Settings.Cursor = (m.Settings.Cursor + n - 1) % n
			case matches(forward, k):
				m.Settings.Cursor = (m.Settings.Cursor + 1) % n
			case k == "enter":
				m.next()
			}
		} else if m.round.Done() {
			if k == "enter" {
				m.next()
			}
		} else {
			m.answer(k)
			if m.Settings.FastMode && m.round.Done() && m.round.Submitted == m.round.Answer {
				m.next()
			}
		}
	}
	return nil
}
func (m *Model) answer(k string) {
	r := m.round
	if len(k) == 1 && strings.Contains("ABCDEFGabcdefg", k) && r.Rule != practice.Degree {
		m.input = strings.ToUpper(k)
		if r.Rule == practice.Letter {
			m.scheduleError = r.Submit(&m.Progress, m.input, m.now()) != nil
		}
	} else if r.Rule == practice.Degree && len(k) == 1 && strings.Contains("1234567", k) {
		m.scheduleError = r.Submit(&m.Progress, k, m.now()) != nil
	} else if r.Rule == practice.Spell && m.input != "" {
		switch k {
		case "+":
			m.input = m.input[:1] + "#"
		case "-":
			m.input = m.input[:1] + "b"
		case "n":
			m.input = m.input[:1]
		case "enter":
			m.scheduleError = r.Submit(&m.Progress, m.input, m.now()) != nil
		}
	}
}
