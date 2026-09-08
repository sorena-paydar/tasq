package ui

import (
	"testing"

	"github.com/sorena-paydar/tasq/internal/model"
)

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
