package fflogs

import (
	"encoding/json"
	"fmt"
	"strings"
)

// characterClearsResponse - The data returned by a characterClearsQuery, keyed by encounterAlias
type characterClearsResponse struct {
	CharacterData struct {
		Character map[string]json.RawMessage `json:"character"`
	} `json:"characterData"`
}

// encounterRankings - The fields of an encounterRankings JSON scalar needed to determine a clear
type encounterRankings struct {
	TotalKills float64 `json:"totalKills"`
	Error      string  `json:"error"`
}

// encounterAlias - Returns the GraphQL alias used for an encounter within a characterClearsQuery
func encounterAlias(encounter Encounter) string {
	if encounter.Difficulty == DifficultyDefault {
		return fmt.Sprintf("e%d", encounter.ID)
	}
	return fmt.Sprintf("e%d_d%d", encounter.ID, encounter.Difficulty)
}

// characterClearsQuery - Builds a query fetching encounterRankings for every encounter in a single request, using
// an alias per encounter. IDs and difficulties are integers so are safe to interpolate; the Lodestone ID is passed as a variable.
func characterClearsQuery(encounters []Encounter) string {
	var sb strings.Builder
	sb.WriteString("query CharacterClears($lodestoneId: Int!) { characterData { character(lodestoneID: $lodestoneId) {")
	for _, encounter := range encounters {
		if encounter.Difficulty == DifficultyDefault {
			fmt.Fprintf(&sb, " %s: encounterRankings(encounterID: %d)", encounterAlias(encounter), encounter.ID)
		} else {
			fmt.Fprintf(&sb, " %s: encounterRankings(encounterID: %d, difficulty: %d)", encounterAlias(encounter), encounter.ID, encounter.Difficulty)
		}
	}
	sb.WriteString(" } } }")
	return sb.String()
}
