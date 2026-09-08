package ui

import (
	"testing"

	"github.com/sorena-paydar/tasq/internal/model"
)

func TestDistinctProjectsSortedAndDeduped(t *testing.T) {
	a := model.NewTask("a")
	a.Project = "work"
	b := model.NewTask("b")
	b.Project = "home"
	c := model.NewTask("c")
	c.Project = "work"
	d := model.NewTask("d") // no project

	got := distinctProjects([]model.Task{a, b, c, d})
	want := []string{"home", "work"}
	if len(got) != len(want) {
		t.Fatalf("distinctProjects() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("distinctProjects()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestDistinctTagsSortedAndDeduped(t *testing.T) {
	a := model.NewTask("a")
	a.Tags = []string{"urgent", "errand"}
	b := model.NewTask("b")
	b.Tags = []string{"errand"}

	got := distinctTags([]model.Task{a, b})
	want := []string{"errand", "urgent"}
	if len(got) != len(want) {
		t.Fatalf("distinctTags() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("distinctTags()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestNextFilterValueCycles(t *testing.T) {
	options := []string{"home", "work"}

	cases := []struct {
		current string
		want    string
	}{
		{"", "home"},
		{"home", "work"},
		{"work", ""},
		{"deleted-project", ""}, // not found in the cycle: wraps to "all"
	}
	for _, c := range cases {
		if got := nextFilterValue(options, c.current); got != c.want {
			t.Errorf("nextFilterValue(%v, %q) = %q, want %q", options, c.current, got, c.want)
		}
	}
}

func TestNextFilterValueWithNoOptions(t *testing.T) {
	if got := nextFilterValue(nil, ""); got != "" {
		t.Errorf("nextFilterValue(nil, \"\") = %q, want \"\"", got)
	}
}

func TestNextSortModeCyclesThroughAllModes(t *testing.T) {
	seen := map[model.SortMode]bool{}
	mode := model.SortByCreated
	for i := 0; i < numSortModes; i++ {
		seen[mode] = true
		mode = nextSortMode(mode)
	}
	if len(seen) != numSortModes {
		t.Errorf("cycled through %d distinct modes, want %d", len(seen), numSortModes)
	}
	if mode != model.SortByCreated {
		t.Errorf("after a full cycle, mode = %v, want back to %v", mode, model.SortByCreated)
	}
}
