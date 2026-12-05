// Command tasq is a rich-feature terminal todo app.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sorena-paydar/tasq/internal/config"
	"github.com/sorena-paydar/tasq/internal/store"
	"github.com/sorena-paydar/tasq/internal/ui"
)

// version is overridden at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	dataFile := flag.String("data-file", "", "path to tasks.json (defaults to the platform config dir)")
	showVersion := flag.Bool("version", false, "print the tasq version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("tasq", version)
		return
	}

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
	// A missing or corrupt config file falls back to config.Default(), so
	// its error (if any) is intentionally not fatal here.
	cfg, _ := config.Load(configPath)

	st := store.New(path)
	p := tea.NewProgram(ui.New(st, cfg, configPath), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tasq: fatal:", err)
		os.Exit(1)
	}
}
