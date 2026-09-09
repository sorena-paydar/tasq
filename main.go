// Command tasq is a rich-feature terminal todo app.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/config"
	"github.com/sorena-paydar/tasq/internal/history"
	"github.com/sorena-paydar/tasq/internal/store"
	"github.com/sorena-paydar/tasq/internal/ui"
)

func main() {
	dataFile := flag.String("data-file", "", "path to tasks.json (defaults to the platform config dir)")
	flag.Parse()

	path := *dataFile
	if path == "" {
		var err error
		path, err = store.TasksFile()
		if err != nil {
			fmt.Fprintln(os.Stderr, "tasq: fatal:", err)
			os.Exit(1)
		}
	}

	configPath, err := config.File()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tasq: fatal:", err)
		os.Exit(1)
	}
	// A missing or corrupt config/history file falls back to defaults, so
	// their errors (if any) are intentionally not fatal here.
	cfg, _ := config.Load(configPath)

	historyPath, err := history.File()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tasq: fatal:", err)
		os.Exit(1)
	}
	hist, _ := history.Load(historyPath)

	st := store.New(path)
	p := tea.NewProgram(ui.New(st, cfg, configPath, hist, historyPath), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tasq: fatal:", err)
		os.Exit(1)
	}
}
