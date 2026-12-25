package ui

import (
	lg "charm.land/lipgloss/v2"
	"strings"
)

func (m *Model) text(en, zh string) string {
	if m.Settings.Chinese {
		return zh
	}
	return en
}

func (m *Model) languageHint() string {
	return languageKey + m.text(" 中文", " English")
}

func (m *Model) common() string {
	return m.text("? help  q quit  ", "? 帮助 q 退出 ") + m.languageHint()
}

func (m *Model) spelling() string {
	return m.text(spellKeys, "A-G  + 升号  - 降号  n 还原号  Enter 提交")
}

func column(label string, width int) string {
	return label + strings.Repeat(" ", max(0, width-lg.Width(label)))
}

func (m *Model) term(s string) string {
	if !m.Settings.Chinese {
		return s
	}
	switch s {
	case "Keyboard":
		return "虚拟钢琴"
	case "Octaves":
		return "八度识别"
	case "Place note":
		return "反向识谱"
	case "Staff signatures":
		return "谱面调号"
	case "Accidental scope":
		return "临时变音范围"
	case "Intervals":
		return "音程"
	case "Triads":
		return "三和弦"
	case "Rhythm":
		return "节奏时值"
	case "Reading runs":
		return "连续读谱"
	case "Treble":
		return "高音谱表"
	case "Bass":
		return "低音谱表"
	case "Grand staff":
		return "大谱表"
	case "Ledger lines":
		return "加线"
	case "Accidentals":
		return "临时变音记号"
	case "Major":
		return "大调音阶"
	case "Natural minor":
		return "自然小调音阶"
	case "Harmonic minor":
		return "和声小调音阶"
	case "Melodic minor":
		return "旋律小调音阶"
	case "Key signatures":
		return "调号"
	case "no sharps or flats":
		return "无升降号"
	}
	return s
}

// Keep the original prompt intact for saved review questions.
func (m *Model) prompt(s string) string {
	if !m.Settings.Chinese {
		return s
	}
	switch s {
	case "Name the letter":
		return "写出音名字母"
	case "Spell the note":
		return "写出音名（含升降记号）"
	}
	label, task, _ := strings.Cut(s, " / ")
	if signature, ok := strings.CutSuffix(task, " / tonic?"); ok {
		return m.term(label) + " / " + m.term(signature) + " / 主音是？"
	}
	tonic, kind, _ := strings.Cut(label, " ")
	direction := ""
	if base, ok := strings.CutSuffix(kind, " ascending"); ok {
		kind, direction = base, "上行"
	} else if base, ok := strings.CutSuffix(kind, " descending"); ok {
		kind, direction = base, "下行"
	}
	prefix := tonic + " " + m.term(kind) + direction + " / "
	if note, ok := strings.CutPrefix(task, "degree of "); ok {
		return prefix + strings.TrimSuffix(note, "?") + " 是第几级音？"
	}
	if degree, ok := strings.CutPrefix(task, "degree "); ok {
		return prefix + "第 " + strings.TrimSuffix(degree, " = ?") + " 级音是？"
	}
	return s
}
