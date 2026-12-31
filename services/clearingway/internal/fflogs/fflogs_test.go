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

	_, err := ffl.CheckCharacterClears(context.Background(), 12345, []int64{1077, 97, 1068, 97})

	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
	assert.Equal(t, map[string]interface{}{"lodestoneId": int64(12345)}, capturedVariables)
	// IDs are de-duplicated and sorted
	assert.Equal(t, "query CharacterClears($lodestoneId: Int!) { characterData { character(lodestoneID: $lodestoneId) {"+
		" e97: encounterRankings(encounterID: 97)"+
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
		"e5": {"error": "Invalid encounter id specified."}
	}}}`))

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []int64{1, 2, 3, 4, 5, 6})

	assert.NoError(t, err)
	require.Len(t, results, 6)
	assert.Equal(t, EncounterClear{Cleared: true}, results[1])
	assert.Equal(t, EncounterClear{}, results[2])
	assert.Equal(t, EncounterClear{}, results[3])
	assert.Equal(t, EncounterClear{}, results[4])
	assert.EqualError(t, results[5].Err, "Invalid encounter id specified.")
	assert.False(t, results[5].Cleared)
	// Missing from the response entirely
	assert.Equal(t, EncounterClear{}, results[6])
}

func TestCheckCharacterClears_InvalidEncounterRankings(t *testing.T) {
	ffl := NewTestFFLogs(execRawReturning(`{"characterData": {"character": {"e1": "not an object"}}}`))

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []int64{1})

	assert.NoError(t, err)
	assert.Error(t, results[1].Err)
}

func TestCheckCharacterClears_CharacterNotOnFFLogs(t *testing.T) {
	ffl := NewTestFFLogs(execRawReturning(`{"characterData": {"character": null}}`))

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []int64{1, 2})

	assert.NoError(t, err)
	assert.Equal(t, map[int64]EncounterClear{1: {}, 2: {}}, results)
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

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []int64{1})

	assert.ErrorIs(t, err, expectedErr)
	assert.Nil(t, results)
}

func TestCheckCharacterClears_InvalidJSON(t *testing.T) {
	ffl := NewTestFFLogs(execRawReturning(`invalid json`))

	results, err := ffl.CheckCharacterClears(context.Background(), 12345, []int64{1})

	assert.Error(t, err)
	assert.Nil(t, results)
}

func TestCheckCharacterClears_Concurrent(t *testing.T) {
	ffl := NewTestFFLogs(execRawReturning(`{"characterData": {"character": {"e1": {"totalKills": 1}}}}`))

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			results, err := ffl.CheckCharacterClears(context.Background(), 12345, []int64{1})
			assert.NoError(t, err)
			assert.True(t, results[1].Cleared)
		})
	}
	wg.Wait()
}
