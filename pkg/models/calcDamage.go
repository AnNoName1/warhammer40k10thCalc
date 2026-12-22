// Copyright (c) 2025 Olbutov Aleksandr
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package damagerequest

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	calculator "github.com/AnNoName1/warhammer40k10thCalc/internal/calculator"
)

// DamageRequestDTO is the structured JSON body
type DamageRequestDTO struct {
	Attacker AttackerDTO `json:"attacker" validate:"required"`
	Target   TargetDTO   `json:"target" validate:"required"`
	Rules    RulesDTO    `json:"rules"`
}

// AttackerDTO includes weapon keywords and roll modifiers.
type AttackerDTO struct {
	NumModels     int    `json:"num_models" validate:"required" minimum:"1" example:"1"`
	AttacksString string `json:"attacks_string" validate:"required" example:"1"`
	BS            int    `json:"bs" example:"4"`
	S             int    `json:"s" validate:"required" minimum:"1" example:"4"`
	AP            int    `json:"ap"`
	D             string `json:"d" validate:"required" example:"1"`
	// Weapon Keywords
	Blast             bool `json:"blast,omitempty"`
	SustainedHits     int  `json:"sustained_hits,omitempty"`
	LethalHits        bool `json:"lethal_hits,omitempty"`
	DevastatingWounds bool `json:"devastating_wounds,omitempty"`
	Torrent           bool `json:"torrent,omitempty"`
	HitModifier       int  `json:"hit_modifier,omitempty"`
	WoundModifier     int  `json:"wound_modifier,omitempty"`
}

// TargetDTO includes defensive layers and resilience rules.
type TargetDTO struct {
	T              int  `json:"t" validate:"required" minimum:"1" example:"4"`
	Save           int  `json:"save" validate:"required" minimum:"2" example:"3"`
	WoundsPerModel int  `json:"wounds_per_model" validate:"required" minimum:"1" example:"2"`
	ModelCount     *int `json:"model_count" minimum:"1"`
	Cover          bool `json:"cover"`
	Invulnerable   *int `json:"invulnerable,omitempty" minimum:"2" maximum:"6"`
	FeelNoPain     *int `json:"feel_no_pain,omitempty" minimum:"2" maximum:"6"` // FNP (e.g., 6)
}

type RerollType string

const (
	RerollNone RerollType = "none"
	RerollOnes RerollType = "ones"
	RerollFail RerollType = "fail"
)

var domainRerolls = map[RerollType]calculator.RerollType{
	RerollNone: calculator.RerollNone,
	RerollOnes: calculator.RerollOnes,
	RerollFail: calculator.RerollFail,
}

func (r *RerollType) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if _, ok := domainRerolls[RerollType(value)]; !ok {
		return fmt.Errorf("unknown reroll %q", value)
	}
	*r = RerollType(value)
	return nil
}

// RulesDTO handles rerolls, global modifiers, and critical thresholds.
type RulesDTO struct {
	HitReroll    RerollType `json:"hit_reroll,omitempty"`
	WoundReroll  RerollType `json:"wound_reroll,omitempty"`
	SaveReroll   RerollType `json:"save_reroll,omitempty"`
	SaveModifier int        `json:"save_modifier,omitempty"`
	// Thresholds allow for rules like "Critical hits on a 5+"
	CriticalHitThreshold   int `json:"critical_hit_threshold,omitempty" enums:"0,2,3,4,5,6"`
	CriticalWoundThreshold int `json:"critical_wound_threshold,omitempty" enums:"0,2,3,4,5,6"`
}

func (req *DamageRequestDTO) Validate() error {
	if err := validateExistence(req); err != nil {
		return err
	}
	if err := validateGameLegalRules(req); err != nil {
		return err
	}

	if req.Target.Invulnerable != nil {
		if *req.Target.Invulnerable < 2 || *req.Target.Invulnerable > 6 {
			return errors.New("invulnerable save must be between 2+ and 6+")
		}
	}

	if req.Target.FeelNoPain != nil {
		if *req.Target.FeelNoPain < 2 || *req.Target.FeelNoPain > 6 {
			return errors.New("fnp must be between 2+ and 6+")
		}
	}

	if req.Target.ModelCount != nil {
		if *req.Target.ModelCount <= 0 {
			return errors.New("target.model_count must be positive")
		}
	}

	if req.Rules.CriticalHitThreshold != 0 && (req.Rules.CriticalHitThreshold < 2 || req.Rules.CriticalHitThreshold > 6) {
		return errors.New("critical hit threshold must be between 2 and 6")
	}
	if req.Rules.CriticalWoundThreshold != 0 && (req.Rules.CriticalWoundThreshold < 2 || req.Rules.CriticalWoundThreshold > 6) {
		return errors.New("critical wound threshold must be between 2 and 6")
	}

	if req.Attacker.Blast {
		if req.Target.ModelCount == nil {
			return errors.New("target.model_count is required for Blast weapons")
		}
		if *req.Target.ModelCount <= 0 {
			return errors.New("target.model_count must be positive for Blast weapons")
		}
	}

	return nil
}

func validateExistence(req *DamageRequestDTO) error {
	if req.Attacker.NumModels <= 0 {
		return errors.New("attacker.num_models must be positive")
	}
	if req.Attacker.S <= 0 || req.Target.T <= 0 {
		return errors.New("strength and toughness must be positive")
	}
	if req.Target.WoundsPerModel <= 0 {
		return errors.New("target.wounds_per_model must be positive")
	}
	return nil
}

// validateGameLegalRules rejects values that are impossible under core dice
// mechanics, regardless of what the caller sends.
func validateGameLegalRules(req *DamageRequestDTO) error {
	// BS 1+ is impossible (rolls of 1 always fail). BS 6+ is the worst possible.
	if !req.Attacker.Torrent && (req.Attacker.BS < 2 || req.Attacker.BS > 6) {
		return errors.New("bs must be between 2 and 6 (unless Torrent)")
	}

	// Save 1+ is impossible.
	if req.Target.Save < 2 {
		return errors.New("save must be 2+ or higher")
	}

	return nil
}

var diceRegex = regexp.MustCompile(`(?i)^(\d*)d(\d+)\s*([+-]\s*\d+)?$`)

// ParseDiceString converts "2d6+1" or "4" into a clean DiceRoll struct
func ParseDiceString(input string) (calculator.DiceRoll, error) {
	input = strings.TrimSpace(input)

	// Fixed number, e.g. "4".
	if val, err := strconv.Atoi(input); err == nil {
		return calculator.DiceRoll{Count: 0, Sides: 0, Modifier: val}, nil
	}

	// Dice string, e.g. "2d6+1".
	matches := diceRegex.FindStringSubmatch(input)
	if matches == nil {
		return calculator.DiceRoll{}, fmt.Errorf("invalid format '%s'", input)
	}

	// Empty count defaults to 1, e.g. "d6" means 1d6.
	count := 1
	if matches[1] != "" {
		var err error
		count, err = strconv.Atoi(matches[1])
		if err != nil {
			return calculator.DiceRoll{}, fmt.Errorf("invalid dice count: %w", err)
		}
	}

	sides, err := strconv.Atoi(matches[2])
	if err != nil || sides <= 0 {
		return calculator.DiceRoll{}, fmt.Errorf("invalid die type")
	}

	mod := 0
	if matches[3] != "" {
		modifierWithoutSpaces := strings.ReplaceAll(matches[3], " ", "")
		mod, err = strconv.Atoi(modifierWithoutSpaces)
		if err != nil {
			return calculator.DiceRoll{}, fmt.Errorf("invalid modifier: %w", err)
		}
	}

	return calculator.DiceRoll{
		Count:    count,
		Sides:    sides,
		Modifier: mod,
	}, nil
}

// --- Converter (The Mapper) ---
func (req *DamageRequestDTO) ToDomain() (calculator.CombatSimulationRequest, error) {
	for _, r := range []RerollType{req.Rules.HitReroll, req.Rules.WoundReroll, req.Rules.SaveReroll} {
		if _, ok := domainRerolls[r]; r != "" && !ok {
			return calculator.CombatSimulationRequest{}, fmt.Errorf("unknown reroll %q", r)
		}
	}
	critHit := defaultThreshold(req.Rules.CriticalHitThreshold, 6)
	critWound := defaultThreshold(req.Rules.CriticalWoundThreshold, 6)

	attacks, err := ParseDiceString(req.Attacker.AttacksString)
	if err != nil {
		return calculator.CombatSimulationRequest{}, fmt.Errorf("attacker attacks: %w", err)
	}

	damage, err := ParseDiceString(req.Attacker.D)
	if err != nil {
		return calculator.CombatSimulationRequest{}, fmt.Errorf("attacker damage: %w", err)
	}

	model := calculator.CombatSimulationRequest{
		Attacker: calculator.AttackerProfile{
			Count:             req.Attacker.NumModels,
			Attacks:           attacks,
			BS:                req.Attacker.BS,
			Strength:          req.Attacker.S,
			AP:                req.Attacker.AP,
			Damage:            damage,
			SustainedHits:     req.Attacker.SustainedHits,
			Blast:             req.Attacker.Blast,
			LethalHits:        req.Attacker.LethalHits,
			DevastatingWounds: req.Attacker.DevastatingWounds,
			Torrent:           req.Attacker.Torrent,
		},
		Target: calculator.TargetProfile{
			Count:          req.Target.ModelCount,
			Toughness:      req.Target.T,
			Save:           req.Target.Save,
			Invulnerable:   req.Target.Invulnerable,
			WoundsPerModel: req.Target.WoundsPerModel,
			FeelNoPain:     req.Target.FeelNoPain,
			HasCover:       req.Target.Cover,
		},
		Settings: calculator.SimulationSettings{
			HitReroll:              domainRerolls[req.Rules.HitReroll],
			WoundReroll:            domainRerolls[req.Rules.WoundReroll],
			SaveReroll:             domainRerolls[req.Rules.SaveReroll],
			SaveModifier:           req.Rules.SaveModifier,
			CriticalHitThreshold:   critHit,
			CriticalWoundThreshold: critWound,

			HitModifier:   req.Attacker.HitModifier,
			WoundModifier: req.Attacker.WoundModifier,
		},
	}

	return model, nil
}

func defaultThreshold(v, fallback int) int {
	if v == 0 {
		return fallback
	}
	return v
}

type DamageResponseDTO struct {
	Summary       SummaryDTO       `json:"summary" validate:"required"`
	Distributions DistributionsDTO `json:"distributions" validate:"required"`

	Message     string `json:"message" validate:"required"`
	RequestUUID string `json:"request_uuid,omitempty"`
}

type SummaryDTO struct {
	AverageHits      float64 `json:"average_hits" validate:"required"`
	AverageDestroyed float64 `json:"average_destroyed" validate:"required"`
}

type DistributionsDTO struct {
	Hits      map[int]float64 `json:"hits" validate:"required"`
	Wounds    map[int]float64 `json:"wounds" validate:"required"`
	Saves     map[int]float64 `json:"saves_failed" validate:"required"`
	Damage    map[int]float64 `json:"damage" validate:"required"`
	Destroyed map[int]float64 `json:"models_destroyed" validate:"required"`
}

func MapResultToResponse(res calculator.SimulationResult, uuid string) DamageResponseDTO {
	return DamageResponseDTO{
		Summary: SummaryDTO{
			AverageHits:      res.AverageHits,
			AverageDestroyed: res.AverageDestroyed,
		},
		Distributions: DistributionsDTO{
			Hits:      res.HitDist,
			Wounds:    res.WoundDist,
			Saves:     res.PenDist,
			Damage:    res.DamageDist,
			Destroyed: res.DestroyedDist,
		},
		Message:     "Calculation successful",
		RequestUUID: uuid,
	}
}
