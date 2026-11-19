package loot_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"gotest/internal/item"
	"gotest/internal/loot"
)

func table(chance int, weights ...int) *loot.Table {
	t := &loot.Table{DropChanceBP: chance}
	for i, weight := range weights {
		t.Entries = append(t.Entries, loot.Entry{Item: item.Template{ID: i + 1}, Weight: weight})
	}
	return t
}

func TestSelectDropChanceBoundaries(t *testing.T) {
	if got, err := loot.Select(table(0, 1), 0, 0); err != nil || got != nil {
		t.Fatalf("zero chance: got %v, %v", got, err)
	}
	if got, err := loot.Select(table(10000, 1), math.Nextafter(1, 0), 0); err != nil || got == nil {
		t.Fatalf("100%% chance: got %v, %v", got, err)
	}
	if got, err := loot.Select(table(5000, 1), .5, 0); err != nil || got != nil {
		t.Fatalf("exact threshold should miss: got %v, %v", got, err)
	}
	if got, err := loot.Select(table(5000, 1), math.Nextafter(.5, 0), 0); err != nil || got == nil {
		t.Fatalf("below threshold should hit: got %v, %v", got, err)
	}
}

func TestSelectUsesWeightedDrawAndReturnsTemplate(t *testing.T) {
	tbl := table(10000, 1, 3)
	for _, tc := range []struct {
		roll float64
		id   int
	}{{0, 1}, {.249999, 1}, {.25, 2}, {math.Nextafter(1, 0), 2}} {
		got, err := loot.Select(tbl, 0, tc.roll)
		if err != nil || got == nil || got.ID != tc.id {
			t.Errorf("item roll %v: got %v, %v; want id %d", tc.roll, got, err, tc.id)
		}
	}
}

func TestSelectNoDropForNilOrEmpty(t *testing.T) {
	for _, tbl := range []*loot.Table{nil, {}, {DropChanceBP: 10000}} {
		if got, err := loot.Select(tbl, 0, 0); err != nil || got != nil {
			t.Errorf("got %v, %v; want no drop", got, err)
		}
	}
}

func TestSelectRejectsInvalidDrawsAndTables(t *testing.T) {
	for _, roll := range []float64{-1, 1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := loot.Select(table(10000, 1), roll, 0); err == nil {
			t.Errorf("drop roll %v accepted", roll)
		}
		if _, err := loot.Select(table(10000, 1), 0, roll); err == nil {
			t.Errorf("item roll %v accepted", roll)
		}
	}
	for _, chance := range []int{-1, 10001} {
		if _, err := loot.Select(table(chance, 1), 0, 0); err == nil {
			t.Errorf("chance %d accepted", chance)
		}
	}
	for _, weights := range [][]int{{0}, {-1}, {math.MaxInt, 1}} {
		if _, err := loot.Select(table(10000, weights...), 0, 0); err == nil {
			t.Errorf("weights %v accepted", weights)
		}
	}
}

func TestSelectDoesNotMutateTable(t *testing.T) {
	tbl := table(10000, 1, 3)
	before := append([]loot.Entry(nil), tbl.Entries...)
	if _, err := loot.Select(tbl, 0, .5); err != nil {
		t.Fatal(err)
	}
	for i := range before {
		if tbl.Entries[i] != before[i] {
			t.Fatalf("entry %d mutated", i)
		}
	}
}

func TestRewardSnapshotJSONShape(t *testing.T) {
	data, err := json.Marshal(loot.Reward{ItemID: 42, Template: item.Template{ID: 7, Name: "snapshot"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"item_id":"42"`) || !strings.Contains(string(data), `"template":{"id":7,"code":"","name":"snapshot"`) {
		t.Fatalf("unexpected reward snapshot JSON: %s", data)
	}
}
