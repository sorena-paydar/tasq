package ui

import (
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"

	"github.com/sorena-paydar/tasq/internal/config"
	"github.com/sorena-paydar/tasq/internal/model"
)

func TestTaskIndex(t *testing.T) {
	a := model.NewTask("a")
	b := model.NewTask("b")
	m := Model{tasks: []model.Task{a, b}}

	if got := m.taskIndex(b.ID); got != 1 {
		t.Errorf("taskIndex(b.ID) = %d, want 1", got)
	}
	if got := m.taskIndex("missing"); got != -1 {
		t.Errorf("taskIndex(\"missing\") = %d, want -1", got)
	}
}

func TestRebuildItemsAppliesProjectFilter(t *testing.T) {
	work := model.NewTask("work task")
	work.Project = "work"
	home := model.NewTask("home task")
	home.Project = "home"

	m := Model{
		tasks:  []model.Task{work, home},
		filter: model.FilterOptions{Project: "work", ShowDone: true},
		list:   list.New(nil, newTaskDelegate(DarkTheme), 0, 0),
	}
	m.rebuildItems()

	items := m.list.Items()
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	if got := items[0].(taskItem).Title(); got != work.Title {
		t.Errorf("visible item = %q, want %q", got, work.Title)
	}
}

func TestNewAppliesThemeFromConfig(t *testing.T) {
	st := newTestStore(t)
	cfg := config.Config{Theme: "dracula", DefaultSort: model.SortByPriority, ShowDone: false}

	m := New(st, cfg, filepath.Join(t.TempDir(), "config.json"))

	if m.theme.Name != "dracula" {
		t.Errorf("theme = %q, want %q", m.theme.Name, "dracula")
	}
	if m.sort != model.SortByPriority {
		t.Errorf("sort = %v, want %v", m.sort, model.SortByPriority)
	}
	if m.filter.ShowDone {
		t.Error("filter.ShowDone = true, want false (from cfg)")
	}
}

func TestSaveConfigPersistsCurrentTheme(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	m := Model{
		theme:      LightTheme,
		sort:       model.SortByDueDate,
		filter:     model.FilterOptions{ShowDone: true},
		configPath: configPath,
	}

	msg := m.saveConfig()
	saved, ok := msg.(configSavedMsg)
	if !ok {
		t.Fatalf("saveConfig() returned %T, want configSavedMsg", msg)
	}
	if saved.err != nil {
		t.Fatalf("saveConfig() error: %v", saved.err)
	}

	loaded, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("config.Load() error: %v", err)
	}
	if loaded.Theme != "light" {
		t.Errorf("persisted Theme = %q, want %q", loaded.Theme, "light")
	}
	if loaded.DefaultSort != model.SortByDueDate {
		t.Errorf("persisted DefaultSort = %v, want %v", loaded.DefaultSort, model.SortByDueDate)
	}
}

func TestThemeKeyCyclesAndTriggersSave(t *testing.T) {
	st := newTestStore(t)
	m := New(st, config.Default(), filepath.Join(t.TempDir(), "config.json"))
	startIdx := m.themeIdx

	newModel, cmd := m.updateList(keyMsg("t"))
	m = newModel.(Model)

	if m.themeIdx != (startIdx+1)%len(Themes) {
		t.Errorf("themeIdx = %d, want %d", m.themeIdx, (startIdx+1)%len(Themes))
	}
	if m.theme != Themes[m.themeIdx] {
		t.Error("theme field out of sync with themeIdx after cycling")
	}
	if cmd == nil {
		t.Error("expected a save command after cycling theme")
	}
}
