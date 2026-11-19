// Package loot defines NPC loot lists and pure grant selection; persistence
// performs the actual grant of character-owned items.
package loot

import "gotest/internal/item"

type Entry struct {
	Item   item.Template
	Weight int
}

// Table is already filtered by class and the NPC placement's level.
// DropChanceBP is one roll for the entire list (10000 = 100%). On success,
// at most one eligible entry is chosen by its relative weight. It is not
// an independent chance per entry or per class variant.
type Table struct {
	ID            int
	Code          string
	Name          string
	LocationNPCID int
	DropChanceBP  int
	Entries       []Entry
}
