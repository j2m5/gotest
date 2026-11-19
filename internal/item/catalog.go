// Package item defines equipment templates independently of ownership and combat.
package item

// Stats are the item's own fixed contributions, not the character's final stats.
// ArmorRating is an armor contribution, not SWTOR's item level or item rating.
type Stats struct {
	Mastery        int `json:"mastery"`
	Endurance      int `json:"endurance"`
	Power          int `json:"power"`
	ForceTechPower int `json:"force_tech_power"`
	Accuracy       int `json:"accuracy"`
	Alacrity       int `json:"alacrity"`
	Critical       int `json:"critical"`
	Defense        int `json:"defense"`
	Shield         int `json:"shield"`
	Absorption     int `json:"absorption"`
	ArmorRating    int `json:"armor_rating"`
}

// Template describes a monolithic item. A character-owned instance is separate.
type Template struct {
	ID            int    `json:"id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	ClassID       int    `json:"class_id"`
	Slot          string `json:"slot"`
	RequiredLevel int    `json:"required_level"`
	Quality       string `json:"quality"`
	Icon          string `json:"icon"`
	WeaponDamage  int    `json:"weapon_damage"`
	Stats         Stats  `json:"stats"`
	SourceURL     string `json:"-"`
	SourceID      string `json:"-"` // External GUIDs may exceed signed int64 and JS Number.
}
