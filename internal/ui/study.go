package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"stave-tui/internal/practice"
)

type page int

const (
	home page = iota
	center
	daily
	history
	forecast
	heat
	confusion
	custom
	lessons
	library
	circle
	summary
)

type studyState struct {
	page, origin         page
	menu, row, limit     int
	cards                map[string]practice.Question
	at                   time.Time
	batch                []practice.Round
	lastRow              int
	step, begin          int
	empty                bool
	analysis             practice.Analysis
	filters              [7]int
	bass, explain, drill bool
	position             int
}

func (m *Model) pages() []page {
	return []page{daily, history, forecast, heat, confusion, custom, lessons, library, circle}
}
func (m *Model) pageTitle(p page) string {
	switch p {
	case center:
		return m.text("Study center", "学习中心")
	case daily:
		return m.text("Daily practice", "每日练习")
	case history:
		return m.text("History & response time", "答题历史与反应时间")
	case forecast:
		return m.text("7-day forecast", "七日复习预测")
	case heat:
		return m.text("Staff heatmap", "谱位热力图")
	case confusion:
		return m.text("Frequent mix-ups", "易混淆题目")
	case custom:
		return m.text("Custom practice", "自定义练习")
	case lessons:
		return m.text("Guided lessons", "分级课程")
	case library:
		return m.text("Keyboard & theory", "键盘与综合乐理")
	case circle:
		return m.text("Circle of fifths", "五度圈")
	case summary:
		return m.text("Session report", "本次练习报告")
	}
	return ""
}

func (m *Model) openPage(p page) {
	m.study.page = p
	if p == heat || p == confusion || p == custom || p == lessons {
		m.study.analysis = m.Progress.Analyze(m.study.cards)
	}
	m.study.row = 0
	if p == circle {
		m.study.row = 7
	}
	m.refreshStudy()
}

func (m *Model) returnToStudy() {
	s := &m.study
	m.openPage(s.origin)
	s.row = s.lastRow
	if s.page == confusion {
		s.row = min(s.row, max(0, len(s.analysis.Confusions)-1))
	}
}

func (m *Model) refreshStudy() {
	m.study.at = m.now()
	m.study.empty = false
}

func (m *Model) startBatch(decks []practice.Deck, plan practice.Plan) {
	s := &m.study
	m.refreshStudy()
	s.batch = m.Progress.Plan(decks, plan, m.rng, s.at)
	if len(s.batch) == 0 {
		s.empty = true
		return
	}
	s.origin = s.page
	s.lastRow = s.row
	s.begin = len(m.Progress.History)
	s.step = -1
	m.advanceBatch()
}

func (m *Model) advanceBatch() {
	s := &m.study
	m.input = ""
	s.step++
	if s.step == len(s.batch) {
		m.round = nil
		s.batch = nil
		m.openPage(summary)
		return
	}
	m.round = &s.batch[s.step]
	s.position = 6
}

func move(k string, i, n int) int {
	if n == 0 {
		return 0
	}
	switch {
	case matches(prev, k):
		return (i + n - 1) % n
	case matches(forward, k):
		return (i + 1) % n
	}
	return i
}

func newLimits() []int { return []int{0, 5, 10, 20, 50} }
func (s Settings) ValidDaily() bool {
	return s.DailyNew == nil || slices.Contains(newLimits(), *s.DailyNew)
}
func (s Settings) newLimit() int {
	if s.DailyNew != nil {
		return *s.DailyNew
	}
	return 10
}
func (s studyState) size() int { return [...]int{10, 20, 50, 10000}[s.limit] }
func (m *Model) sizeLabel() string {
	if m.study.limit == 3 {
		return m.text("All", "全部")
	}
	return fmt.Sprint(m.study.size())
}
func (m *Model) studyKey(k string) {
	s := &m.study
	m.refreshStudy()
	if k == "esc" {
		switch s.page {
		case center:
			m.openPage(home)
		case summary:
			m.returnToStudy()
		default:
			m.openPage(center)
		}
		return
	}
	switch s.page {
	case center:
		pages := m.pages()
		s.menu = move(k, s.menu, len(pages))
		if k == "enter" {
			m.openPage(pages[s.menu])
		}
	case daily:
		choices := newLimits()
		i := move(k, slices.Index(choices, m.Settings.newLimit()), len(choices))
		m.Settings.DailyNew = new(choices[i])
		switch k {
		case "n":
			s.limit = (s.limit + 1) % 4
		case "enter":
			m.startBatch(m.Catalog, practice.Plan{Limit: s.size(), New: max(0, choices[i]-m.Progress.NewToday(s.at))})
		}
	case library, circle:
		m.libraryKey(k)
	case heat, confusion, custom, lessons:
		m.focusKey(k)
	case history:
		s.row = move(k, s.row, len(m.Progress.History))
	case summary:
		if k == "enter" {
			m.returnToStudy()
		}
	}
}

func (m *Model) studyView() string {
	s := &m.study
	lines := []string{m.accent("STAVE / " + m.pageTitle(s.page)), ""}
	nav := m.text("h/j/k/l arrows move  Enter select", "h/j/k/l 方向键移动  Enter 选择")
	hint := ""
	switch s.page {
	case center:
		for i, p := range m.pages() {
			lines = append(lines, m.option(i == s.menu, m.pageTitle(p)))
		}
		hint = nav
	case daily:
		due := 0
		rows := m.Progress.Dashboard(m.Catalog, s.at)
		for _, d := range rows {
			due += d.Due
		}
		lines = append(lines,
			fmt.Sprintf(m.text("Due now         %d", "已到期          %d"), due),
			fmt.Sprintf(m.text("New today       %d / %d", "今日已学新题    %d / %d"), m.Progress.NewToday(s.at), m.Settings.newLimit()),
			m.text("Session limit   ", "本轮题数上限    ")+m.sizeLabel(), "",
			m.text("Due cards first, then rotate across decks.", "先复习到期题，再轮流从不同题组抽取新题。"),
			m.text("Set new to 0 for review only.", "每日新题设为 0 时只复习。"),
			m.text("Inverse scale questions are spaced apart.", "同一音级的正反向新题会错开。"))
		if due > 0 {
			lines = append(lines, "", m.text("Due by exercise (up to 8)", "到期题组（最多显示 8 项）"))
			for _, row := range rows[:min(len(rows), 8)] {
				if row.Due > 0 {
					lines = append(lines, column(m.term(m.Catalog[row.Deck].Name), 25)+fmt.Sprint(row.Due))
				}
			}
		}
		hint = m.text("h/j/k/l arrows new/day  n size  Enter start", "h/j/k/l 方向键调整每日新题  n 题数  Enter 开始")
	case library, circle:
		lines, hint = m.libraryLines(lines)
	case heat, confusion, custom, lessons:
		lines, hint = m.focusLines(lines)
	case history:
		h := m.Progress.History
		if len(h) == 0 {
			lines = append(lines, m.text("No attempts yet.", "尚无答题记录。"))
			break
		}
		a := h[len(h)-1-s.row]
		q := s.cards[a.Card]
		mode := m.text("New", "新题")
		if a.Review {
			mode = m.text("Review", "复习")
		} else if a.Drill {
			mode = m.text("Drill", "强化")
		}
		lines = append(lines, fmt.Sprintf("%d / %d   %s", s.row+1, len(h), a.When.Local().Format("2006-01-02 15:04:05")),
			mode+" / "+m.term(q.Skill), m.questionLabel(q),
			m.text("Answer / expected  ", "作答 / 正解  ")+m.response(a.Submitted)+" / "+q.Answer,
			fmt.Sprintf(m.text("Time   %.2fs", "用时   %.2fs"), a.Elapsed.Seconds()), "",
			m.text("Same skill, input and study mode", "相同练习、输入方式与学习模式"))
		var stats, week, month practice.Stats
		today := time.Date(s.at.Year(), s.at.Month(), s.at.Day(), 0, 0, 0, 0, s.at.Location())
		for _, item := range h {
			other := s.cards[item.Card]
			if other.Skill == q.Skill && other.Rule == q.Rule && item.Review == a.Review && item.Drill == a.Drill {
				if !item.When.Before(today.AddDate(0, 0, -6)) {
					week.Add(item, other)
				}
				if !item.When.Before(today.AddDate(0, 0, -29)) {
					month.Add(item, other)
				}
				stats.Add(item, other)
			}
		}
		lines = append(lines, m.statsLines(stats)...)
		lines = append(lines, "", m.text("Last 7 days", "近 7 天"))
		lines = append(lines, m.statsLines(week)...)
		lines = append(lines, m.text("Last 30 days", "近 30 天"))
		lines = append(lines, m.statsLines(month)...)
		hint = m.text("h/j/k/l arrows browse newest first", "h/j/k/l 方向键浏览，最新在前")
	case forecast:
		days := m.Progress.Forecast(s.at)
		peak := max(1, slices.Max(days[:]))
		for i, n := range days {
			label := s.at.AddDate(0, 0, i).Format("01-02")
			lines = append(lines, fmt.Sprintf("%s  %4d  %s", label, n, strings.Repeat("#", (n*30+peak-1)/peak)))
		}
		lines = append(lines, "", m.text("Today includes overdue and later today.", "今天包含逾期题和今天稍后到期的题。"), m.text("Based on current due dates, local time.", "按当前排期和本地日期统计。"))
	case summary:
		var stats practice.Stats
		reviews := 0
		for _, a := range m.Progress.History[s.begin:] {
			stats.Add(a, s.cards[a.Card])
			if a.Review {
				reviews++
			}
		}
		lines = append(lines, m.statsLines(stats)...)
		if m.Progress.History[s.begin].Drill {
			lines = append(lines, m.text("Drill only. Schedule unchanged.", "强化练习，复习排期不变。"))
		} else {
			lines = append(lines, fmt.Sprintf(m.text("New %d   Review %d", "新题 %d   复习 %d"), stats.Attempts-reviews, reviews))
		}
		hint = m.text("Enter return", "Enter 返回")
	}
	if s.empty {
		lines = append(lines, m.text("No eligible cards. Change options or try later.", "暂无符合条件的题目，可调整选项或稍后再试。"))
	}
	return m.panel(lines, hint)
}

func (m *Model) statsLines(s practice.Stats) []string {
	median := "--"
	if s.Correct > 0 {
		median = fmt.Sprintf("%.2fs", s.Median().Seconds())
	}
	return []string{fmt.Sprintf(m.text("Correct  %d/%d    Timeouts  %d", "正确  %d/%d    超时  %d"), s.Correct, s.Attempts, s.Timeouts),
		m.text("Median correct time  ", "答对用时中位数  ") + median}
}

func (m *Model) option(selected bool, label string) string {
	if selected {
		return m.accent("> " + label)
	}
	return "  " + label
}
func (m *Model) response(answer string) string {
	if answer == "" {
		return m.text("Timeout", "超时")
	}
	return answer
}
func (m *Model) questionLabel(q practice.Question) string {
	if q.Extended() {
		return m.figureLabel(q)
	}
	if q.Clef != "" {
		return fmt.Sprintf("%s %s%d", m.term(string(q.Clef)), q.Note.Name(), q.Note.Octave)
	}
	return m.prompt(q.Prompt)
}

func (m *Model) panel(lines []string, hint string) string {
	return strings.Join(lines, "\n") + strings.Repeat("\n", max(1, 23-len(lines))) + hint + "\n" + escapeHint + m.text(" back  ", " 返回  ") + m.common()
}
