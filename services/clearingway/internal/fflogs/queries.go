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

// encounterAlias - Returns the GraphQL alias used for an encounter ID within a characterClearsQuery
func encounterAlias(encounterId int64) string {
	return fmt.Sprintf("e%d", encounterId)
}

// characterClearsQuery - Builds a query fetching encounterRankings for every encounter ID in a single request, using
// an alias per encounter. Encounter IDs are integers so are safe to interpolate; the Lodestone ID is passed as a variable.
func characterClearsQuery(encounterIds []int64) string {
	var sb strings.Builder
	sb.WriteString("query CharacterClears($lodestoneId: Int!) { characterData { character(lodestoneID: $lodestoneId) {")
	for _, encounterId := range encounterIds {
		fmt.Fprintf(&sb, " %s: encounterRankings(encounterID: %d)", encounterAlias(encounterId), encounterId)
	}
	sb.WriteString(" } } }")
	return sb.String()
}
