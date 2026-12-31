package config

import (
	"fmt"
	"strconv"
	"strings"
)

type Difficulty string

const (
	DifficultySavage   Difficulty = "Savage"
	DifficultyExtreme  Difficulty = "Extreme"
	DifficultyUltimate Difficulty = "Ultimate"
)

type RoleType string

const (
	RoleTypeCleared   RoleType = "Cleared"
	RoleTypeProg      RoleType = "Prog"
	RoleTypeRecleared RoleType = "Reclear"
	RoleTypeC4X       RoleType = "C4X"
	RoleTypeNameColor RoleType = "Name Color"
)

type EncounterRole struct {
	Name  string   `json:"name"`
	Type  RoleType `json:"type"`
	Color string   `json:"color"`
}

type EncounterConfig struct {
	IDs        []int      `json:"ids"`
	Name       string     `json:"name"`
	Difficulty Difficulty `json:"difficulty"`
	// Order - Display order within the encounter's difficulty, lower values are shown first
	Order int             `json:"order"`
	Roles []EncounterRole `json:"roles"`
}

// RoleByType - Returns the first role of the given type configured for the encounter, or nil if there is none
func (e *EncounterConfig) RoleByType(roleType RoleType) *EncounterRole {
	for i := range e.Roles {
		if e.Roles[i].Type == roleType {
			return &e.Roles[i]
		}
	}
	return nil
}

// ColorValue - Parses the role's hex color (e.g. "0xa3f8e3" or "#a3f8e3") into the decimal value Discord expects
func (r *EncounterRole) ColorValue() (int, error) {
	hex := strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(r.Color)), "#"), "0x")
	value, err := strconv.ParseUint(hex, 16, 24)
	if err != nil {
		return 0, fmt.Errorf("invalid color %q for role %q: %w", r.Color, r.Name, err)
	}
	return int(value), nil
}
