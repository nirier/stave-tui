package ui

import (
	"fmt"
	"strings"
)

func (m *Model) openDashboard() {
	// The last menu item is the shared missed list, not a separate skill.
	m.focus = m.Progress.Dashboard(m.Decks[:len(m.Decks)-1], m.now())
	m.focusIndex = 0
}

func (m *Model) dashboardKeypress(k string) {
	n := len(m.focus)
	switch {
	case k == "esc":
		m.focus = nil
	case k == dashboardKey:
		m.openDashboard()
	case n == 0:
		return
	case matches(prev, k):
		m.focusIndex = (m.focusIndex + n - 1) % n
	case matches(forward, k):
		m.focusIndex = (m.focusIndex + 1) % n
	case k == "enter":
		m.Settings.Cursor = m.focus[m.focusIndex].Deck
		m.focus = nil
		m.next()
	}
}

func (m *Model) dashboard() string {
	var b strings.Builder
	fmt.Fprintln(&b, m.accent(m.text("STAVE  /  Learning dashboard", "STAVE  /  学习看板")))
	if len(m.focus) > 0 && m.focus[0].Due > 0 {
		fmt.Fprintln(&b, m.text("Review first  ", "建议先复习  ")+m.term(m.Decks[m.focus[0].Deck].Name))
	} else {
		fmt.Fprintln(&b, m.text("No reviews due. Try a new question.", "暂无到期题，可以学习新题。"))
	}
	fmt.Fprintln(&b)
	line := func(name, seen, recall, due, miss string) string {
		return column(name, 19) + column(seen, 10) + column(recall, 9) + column(due, 7) + miss
	}
	fmt.Fprintln(&b, "  "+line(m.text("Skill", "练习"), m.text("Seen", "已学"), m.text("Recall", "回忆率"), m.text("Due", "到期"), m.text("Missed", "错题")))
	for i, row := range m.focus {
		d := m.Decks[row.Deck]
		recall := "--"
		if row.Seen > 0 {
			recall = fmt.Sprintf("%.0f%%", 100*row.Recall)
		}
		s := line(m.term(d.Name), fmt.Sprintf("%d/%d", row.Seen, len(d.Cards)), recall, fmt.Sprint(row.Due), fmt.Sprint(row.Missed))
		if i == m.focusIndex {
			fmt.Fprintln(&b, m.accent("> "+s))
		} else {
			fmt.Fprintln(&b, "  "+s)
		}
	}
	fmt.Fprintln(&b, m.text("\nRecall estimates the average for studied cards.\nLowest predicted recall among due cards goes first.", "\n回忆率为已学题目的平均预测值。\n优先复习到期题中预计最容易遗忘的题。"))
	fmt.Fprintf(&b, m.text("\n%s prev   %s next\nEnter start  %s refresh  %s back\n", "\n%s 上一项   %s 下一项\nEnter 开始  %s 刷新  %s 返回\n"), prev, forward, dashboardKey, escapeHint)
	return b.String() + m.common()
}
