package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"stave-tui/internal/practice"
	"stave-tui/internal/storage"
	"stave-tui/internal/ui"
)

// Release builds set version with -ldflags -X.
var version = "dev"

const usage = `Usage / 用法
  stave-tui                Start piano practice / 开始钢琴练习
            -h, --help     Show help and exit / 显示帮助并退出
            -v, --version  Show version and exit / 显示版本号并退出
`

func main() {
	os.Exit(execute(os.Args[1:], os.Stdout, os.Stderr))
}

func execute(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		if err := run(); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	if len(args) == 1 {
		switch args[0] {
		case "-h", "--help":
			fmt.Fprint(stdout, usage)
			return 0
		case "-v", "--version":
			fmt.Fprintln(stdout, "stave-tui", version)
			return 0
		}
	}
	fmt.Fprintf(stderr, "Invalid arguments / 参数无效 %q\n%s", args, usage)
	return 2
}

func run() error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, "stave-tui")
	data, settings := filepath.Join(dir, "progress.json"), filepath.Join(dir, "settings.json")
	m := ui.New(practice.Decks(), os.Getenv("NO_COLOR") == "")
	if err := storage.Load(data, &m.Progress); err != nil {
		return fmt.Errorf("%s: %w", data, err)
	}
	if !m.Progress.Valid(m.Catalog) {
		return fmt.Errorf("Invalid progress / 学习进度无效 %s", data)
	}
	if err := storage.Load(settings, &m.Settings); err != nil {
		return fmt.Errorf("%s: %w", settings, err)
	}
	if !m.Settings.ValidDaily() {
		return fmt.Errorf("Invalid daily limit / 每日新题上限无效 %s", settings)
	}
	if !m.Settings.ValidTimer() {
		if m.Settings.Chinese {
			return fmt.Errorf("%s 中的倒计时时长无效", settings)
		}
		return fmt.Errorf("invalid countdown duration in %s", settings)
	}
	if !m.Settings.ValidSymbolMode() {
		if m.Settings.Chinese {
			return fmt.Errorf("%s 中的五线谱显示模式无效", settings)
		}
		return fmt.Errorf("invalid staff display mode in %s", settings)
	}
	if m.Settings.Cursor < 0 || m.Settings.Cursor >= len(m.Decks) {
		return fmt.Errorf("invalid selection in %s", settings)
	}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		return err
	}
	return errors.Join(storage.Save(data, m.Progress), storage.Save(settings, m.Settings))
}
