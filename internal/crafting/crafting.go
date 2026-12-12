// Package crafting describes personal crew skills and timed crafting work.
package crafting

import (
	"context"
	"errors"
	"math"
	"regexp"
	"time"

	"gotest/internal/character"
	"gotest/internal/item"
)

var (
	ErrInvalid     = errors.New("crafting: invalid command")
	ErrBusy        = errors.New("crafting: character is working")
	ErrSlots       = errors.New("crafting: profession slots occupied")
	ErrUnavailable = errors.New("crafting: profession or recipe unavailable")
	ErrMaterials   = errors.New("crafting: insufficient materials")
	ErrChanged     = errors.New("crafting: price or replay mismatch")
)
var requestKey = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:._/-]{0,127}$`)

const DiscoveryGuarantee = 20

type Discovery struct {
	Attempt      int `json:"attempt"`
	GuaranteedAt int `json:"guaranteed_at"`
	ChanceBP     int `json:"chance_bp"`
}

// NextDiscovery calculates the next roll using only completed, eligible misses.
// A zero catalog chance disables discovery for this mission.
func NextDiscovery(baseBP, misses int) *Discovery {
	if baseBP <= 0 {
		return nil
	}
	attempt := min(misses, DiscoveryGuarantee-1) + 1
	chance := min(10000, baseBP+200*max(0, attempt-6))
	if attempt == DiscoveryGuarantee {
		chance = 10000
	}
	return &Discovery{Attempt: attempt, GuaranteedAt: DiscoveryGuarantee, ChanceBP: chance}
}

// Discovered compares a uniform roll in [0,10000) with a probability in basis points.
func Discovered(chance, roll int) bool { return roll >= 0 && roll < chance && roll < 10000 }

type TrainInput struct {
	CharacterID   int    `json:"character_id"`
	Kind          string `json:"kind"`
	TargetID      int    `json:"target_id"`
	ExpectedPrice int    `json:"expected_price"`
	RequestID     string `json:"request_id"`
}
type StartInput struct {
	CharacterID    int    `json:"character_id"`
	Kind           string `json:"kind"`
	TargetID       int    `json:"target_id"`
	ExpectedPrice  int    `json:"expected_price"`
	ItemTemplateID int    `json:"item_template_id,omitempty"`
	RequestID      string `json:"request_id"`
}
type Result struct {
	Replayed bool  `json:"replayed"`
	JobID    int64 `json:"job_id,string,omitempty"`
}
type Profession struct {
	ID    int    `json:"id"`
	Code  string `json:"code"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Price int    `json:"price_credits"`
	Skill int    `json:"skill"`
}
type Material struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	ProfessionID int    `json:"profession_id"`
	Grade        int    `json:"grade"`
	Quantity     int64  `json:"quantity,string"`
}
type Mission struct {
	ID           int        `json:"id"`
	Name         string     `json:"name"`
	ProfessionID int        `json:"profession_id"`
	MaterialID   int        `json:"material_id"`
	Grade        int        `json:"grade"`
	Skill        int        `json:"min_skill"`
	Price        int        `json:"price_credits"`
	Seconds      int        `json:"duration_seconds"`
	Min          int        `json:"min_yield"`
	Max          int        `json:"max_yield"`
	Discovery    *Discovery `json:"discovery,omitempty"`
}
type Ingredient struct {
	MaterialID int `json:"material_id"`
	Quantity   int `json:"quantity"`
}
type Recipe struct {
	ID           int             `json:"id"`
	Name         string          `json:"name"`
	ProfessionID int             `json:"profession_id"`
	Source       string          `json:"source"`
	Grade        int             `json:"grade"`
	Skill        int             `json:"min_skill"`
	Price        int             `json:"price_credits"`
	Seconds      int             `json:"duration_seconds"`
	Learned      bool            `json:"learned"`
	Ingredients  []Ingredient    `json:"ingredients"`
	Outputs      []item.Template `json:"outputs"`
}
type Job struct {
	ID          int64      `json:"id,string"`
	Name        string     `json:"name"`
	StartedAt   time.Time  `json:"started_at"`
	FinishesAt  time.Time  `json:"finishes_at"`
	CompletedAt *time.Time `json:"completed_at"`
	Reward      string     `json:"reward"`
	Quantity    int        `json:"quantity"`
	Discovery   string     `json:"discovery"`
}
type View struct {
	CharacterID int          `json:"character_id"`
	Credits     int64        `json:"credits,string"`
	ServerTime  time.Time    `json:"server_time"`
	InBattle    bool         `json:"in_battle"`
	Professions []Profession `json:"professions"`
	Materials   []Material   `json:"materials"`
	Missions    []Mission    `json:"missions"`
	Recipes     []Recipe     `json:"recipes"`
	Active      *Job         `json:"active,omitempty"`
	Recent      []Job        `json:"recent"`
	NextBefore  int64        `json:"next_before,string,omitempty"`
}
type Repository interface {
	View(context.Context, character.Actor, int, int64) (*View, error)
	Train(context.Context, character.Actor, TrainInput) (*Result, error)
	Start(context.Context, character.Actor, StartInput) (*Result, error)
}

func ValidateActor(ctx context.Context, a character.Actor, id int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if a.UserID <= 0 || a.SessionHash == "" {
		return character.ErrUnauthenticated
	}
	if id <= 0 || id > math.MaxInt32 {
		return ErrInvalid
	}
	return nil
}
func (in TrainInput) Valid() bool {
	return (in.Kind == "profession" || in.Kind == "recipe") && in.TargetID > 0 && in.TargetID <= math.MaxInt32 && in.ExpectedPrice > 0 && in.ExpectedPrice <= math.MaxInt32 && requestKey.MatchString(in.RequestID)
}
func (in StartInput) Valid() bool {
	if in.TargetID <= 0 || in.TargetID > math.MaxInt32 || !requestKey.MatchString(in.RequestID) {
		return false
	}
	return (in.Kind == "mission" && in.ItemTemplateID == 0 && in.ExpectedPrice > 0 && in.ExpectedPrice <= math.MaxInt32) || (in.Kind == "craft" && in.ItemTemplateID > 0 && in.ItemTemplateID <= math.MaxInt32 && in.ExpectedPrice == 0)
}
