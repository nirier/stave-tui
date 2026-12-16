package main

import (
	tea "charm.land/bubbletea/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"stave-tui/internal/practice"
	"stave-tui/internal/storage"
	"stave-tui/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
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
	if !m.Progress.Valid(m.Decks) {
		return fmt.Errorf("invalid progress in %s", data)
	}
	if err := storage.Load(settings, &m.Settings); err != nil {
		return fmt.Errorf("%s: %w", settings, err)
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
