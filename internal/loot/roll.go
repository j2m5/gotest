package loot

import (
	"errors"
	"fmt"
	"math"

	"gotest/internal/item"
)

// ErrInvalidSelection reports an invalid draw or malformed loot table.
var ErrInvalidSelection = errors.New("invalid loot selection")

// Reward is the immutable item snapshot attached to a won event.
type Reward struct {
	ItemID   int64         `json:"item_id,string"`
	Template item.Template `json:"template"`
}

// Select uses caller-supplied uniform draws in [0,1). dropRoll tests the
// table's single basis-point chance; itemRoll selects one entry by weight.
// The table is read-only and selection never mutates it.
func Select(table *Table, dropRoll, itemRoll float64) (*item.Template, error) {
	if !validRoll(dropRoll) || !validRoll(itemRoll) {
		return nil, fmt.Errorf("%w: draws must be finite values in [0,1)", ErrInvalidSelection)
	}
	if table == nil {
		return nil, nil
	}
	if table.DropChanceBP < 0 || table.DropChanceBP > 10000 {
		return nil, fmt.Errorf("%w: drop chance %d outside [0,10000]", ErrInvalidSelection, table.DropChanceBP)
	}

	maxInt := int(^uint(0) >> 1)
	total := 0
	for i, entry := range table.Entries {
		if entry.Weight <= 0 {
			return nil, fmt.Errorf("%w: entry %d has nonpositive weight", ErrInvalidSelection, i)
		}
		if total > maxInt-entry.Weight {
			return nil, fmt.Errorf("%w: total entry weight overflows int", ErrInvalidSelection)
		}
		total += entry.Weight
	}
	if table.DropChanceBP == 0 || len(table.Entries) == 0 || dropRoll*10000 >= float64(table.DropChanceBP) {
		return nil, nil
	}

	target := itemRoll * float64(total)
	cumulative := 0.0
	for i := range table.Entries {
		cumulative += float64(table.Entries[i].Weight)
		if target < cumulative {
			selected := table.Entries[i].Item
			return &selected, nil
		}
	}
	// Floating-point rounding at very large totals can put a value immediately
	// below 1 at the endpoint. The last entry owns that residual interval.
	selected := table.Entries[len(table.Entries)-1].Item
	return &selected, nil
}

func validRoll(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v < 1 }
