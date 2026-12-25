package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
)

type clockTick uint64

type questionClock struct {
	elapsed, limit time.Duration
	last           time.Time
	running        bool
	tick           clockTick
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	c := &m.clock
	tick, isTick := msg.(clockTick)
	if isTick && (!c.running || tick != c.tick) {
		return m, nil
	}

	now := m.now()
	if c.running {
		c.elapsed += now.Sub(c.last)
		c.last = now
		m.round.Elapsed = c.elapsed
		if c.limit > 0 && c.elapsed >= c.limit {
			c.elapsed = c.limit
			m.round.Elapsed = c.limit
			c.running = false
			m.scheduleError = m.round.Timeout(&m.Progress, now) != nil
			// A late Enter must not skip the timeout feedback.
			if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "enter" {
				return m, nil
			}
		}
	}

	before := m.round
	cmd := m.handle(msg)
	if before != m.round {
		*c = questionClock{tick: c.tick}
		if m.Settings.Countdown {
			c.limit = time.Duration(m.Settings.seconds()) * time.Second
		}
	}
	if m.round == nil || m.round.Done() || m.small() || m.help || m.settingsOpen || m.scheduleError || cmd != nil {
		c.running = false
		return m, cmd
	}
	if c.running && !isTick {
		return m, nil
	}
	c.running = true
	c.last = now
	c.tick++
	id := c.tick
	return m, tea.Tick(time.Second-c.elapsed%time.Second, func(time.Time) tea.Msg { return id })
}

func (m *Model) timerLabel() string {
	c := m.clock
	seconds := int(c.elapsed / time.Second)
	label := m.text("Elapsed", "用时")
	if c.limit > 0 {
		label = m.text("Left", "剩余")
		seconds = int(c.limit/time.Second) - seconds
	}
	return fmt.Sprintf("%s %02d:%02d", label, seconds/60, seconds%60)
}
