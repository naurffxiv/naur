package fflogs

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/hasura/go-graphql-client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

func NewTestFFLogs(client GraphQLClientInterface) *FFLogs {
	return &FFLogs{
		OAuthToken: &oauth2.Token{
			Expiry: time.Now().Add(time.Hour),
		},
		GraphQLClient: client,
	}
}

// ============== CheckCharacterClears ==============

// execRawReturning - Returns a MockGraphQLClient whose ExecRaw responds with the provided data JSON
func execRawReturning(data string) *MockGraphQLClient {
	return &MockGraphQLClient{
		ExecRawFunc: func(ctx context.Context, query string, variables map[string]interface{}, opts ...graphql.Option) ([]byte, error) {
			return []byte(data), nil
		},
	}
}

func TestCheckCharacterClears_SingleRequest(t *testing.T) {
	var calls int
	var capturedQuery string
	var capturedVariables map[string]interface{}
	ffl := NewTestFFLogs(&MockGraphQLClient{
		ExecRawFunc: func(ctx context.Context, query string, variables map[string]interface{}, opts ...graphql.Option) ([]byte, error) {
			calls++
			capturedQuery = query
			capturedVariables = variables
			return []byte(`{"characterData": {"character": {}}}`), nil
		},
	})

	_, err := ffl.CheckCharacterClears(context.Background(), 12345, []Encounter{
		{ID: 1077}, {ID: 97, Difficulty: DifficultySavage}, {ID: 1068}, {ID: 97, Difficulty: DifficultySavage}, {ID: 97, Difficulty: DifficultyNormal},
	})

	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
	assert.Equal(t, map[string]interface{}{"lodestoneId": int64(12345)}, capturedVariables)
	// Encounters are de-duplicated and sorted, and the difficulty is passed when specified
	assert.Equal(t, "query CharacterClears($lodestoneId: Int!) { characterData { character(lodestoneID: $lodestoneId) {"+
		" e97_d100: encounterRankings(encounterID: 97, difficulty: 100)"+
		" e97_d101: encounterRankings(encounterID: 97, difficulty: 101)"+
		" e1068: encounterRankings(encounterID: 1068)"+
		" e1077: encounterRankings(encounterID: 1077)"+
		" } } }", capturedQuery)
}

func TestCheckCharacterClears_ParsesResults(t *testing.T) {
	ffl := NewTestFFLogs(execRawReturning(`{"characterData": {"character": {
		"e1": {"totalKills": 3},
		"e2": {"totalKills": 0},
		"e3": {"bestAmount": 0},
		"e4": null,
		"e5": {"error": "Invalid encounter id specified."},
		"e7_d100": {"totalKills": 2},
		"e7_d101": {"totalKills": 0}
	}}}`))

	normal := Encounter{ID: 7, Difficulty: DifficultyNormal}
	savage := Encounter{ID: 7, Difficulty: DifficultySavage}
	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []Encounter{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 5}, {ID: 6}, normal, savage})

	assert.NoError(t, err)
	require.Len(t, results, 8)
	assert.Equal(t, EncounterClear{Cleared: true}, results[Encounter{ID: 1}])
	assert.Equal(t, EncounterClear{}, results[Encounter{ID: 2}])
	assert.Equal(t, EncounterClear{}, results[Encounter{ID: 3}])
	assert.Equal(t, EncounterClear{}, results[Encounter{ID: 4}])
	assert.EqualError(t, results[Encounter{ID: 5}].Err, "Invalid encounter id specified.")
	assert.False(t, results[Encounter{ID: 5}].Cleared)
	// Missing from the response entirely
	assert.Equal(t, EncounterClear{}, results[Encounter{ID: 6}])
	// The same encounter ID is tracked separately per difficulty
	assert.Equal(t, EncounterClear{Cleared: true}, results[normal])
	assert.Equal(t, EncounterClear{}, results[savage])
}

func TestCheckCharacterClears_InvalidEncounterRankings(t *testing.T) {
	ffl := NewTestFFLogs(execRawReturning(`{"characterData": {"character": {"e1": "not an object"}}}`))

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []Encounter{{ID: 1}})

	assert.NoError(t, err)
	assert.Error(t, results[Encounter{ID: 1}].Err)
}

func TestCheckCharacterClears_CharacterNotOnFFLogs(t *testing.T) {
	ffl := NewTestFFLogs(execRawReturning(`{"characterData": {"character": null}}`))

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []Encounter{{ID: 1}, {ID: 2}})

	assert.NoError(t, err)
	assert.Equal(t, map[Encounter]EncounterClear{{ID: 1}: {}, {ID: 2}: {}}, results)
}

func TestCheckCharacterClears_NoEncounters(t *testing.T) {
	ffl := NewTestFFLogs(&MockGraphQLClient{
		ExecRawFunc: func(ctx context.Context, query string, variables map[string]interface{}, opts ...graphql.Option) ([]byte, error) {
			t.Fatal("no request should be made without encounters")
			return nil, nil
		},
	})

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, nil)

	assert.NoError(t, err)
	assert.Empty(t, results)
}

func TestCheckCharacterClears_RequestError(t *testing.T) {
	expectedErr := errors.New("graphQL query failed")
	ffl := NewTestFFLogs(&MockGraphQLClient{
		ExecRawFunc: func(ctx context.Context, query string, variables map[string]interface{}, opts ...graphql.Option) ([]byte, error) {
			return nil, expectedErr
		},
	})

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []Encounter{{ID: 1}})

	assert.ErrorIs(t, err, expectedErr)
	assert.Nil(t, results)
}

func TestCheckCharacterClears_InvalidJSON(t *testing.T) {
	ffl := NewTestFFLogs(execRawReturning(`invalid json`))

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []Encounter{{ID: 1}})

	assert.Error(t, err)
	assert.Nil(t, results)
}

func TestCheckCharacterClears_Concurrent(t *testing.T) {
	ffl := NewTestFFLogs(execRawReturning(`{"characterData": {"character": {"e1": {"totalKills": 1}}}}`))

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			results, err := ffl.CheckCharacterClears(context.Background(), 12345, []Encounter{{ID: 1}})
			assert.NoError(t, err)
			assert.True(t, results[Encounter{ID: 1}].Cleared)
		})
	}
	wg.Wait()
}
