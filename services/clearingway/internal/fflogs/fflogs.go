package fflogs

import (
	"clearingway/internal/env"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/hasura/go-graphql-client"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

type GraphQLClientInterface interface {
	ExecRaw(ctx context.Context, query string, variables map[string]interface{}, opts ...graphql.Option) ([]byte, error)
}

// Difficulty - An FFLogs difficulty ID. Normal and Savage versions of a fight share an encounter ID, so the difficulty
// must be specified to distinguish them.
type Difficulty int

const (
	// DifficultyDefault - Omits the difficulty argument, letting FFLogs pick (used for content with a single difficulty)
	DifficultyDefault Difficulty = 0
	DifficultyNormal  Difficulty = 100
	DifficultySavage  Difficulty = 101
)

// Encounter - An FFLogs encounter ID together with the difficulty to check it at
type Encounter struct {
	ID         int64
	Difficulty Difficulty
}

// EncounterClear - Whether a character has cleared an encounter, or the error FFLogs returned for it
type EncounterClear struct {
	Cleared bool
	Err     error
}

type FFLogs struct {
	ClientId      string
	ClientSecret  string
	OAuthToken    *oauth2.Token
	GraphQLClient GraphQLClientInterface

	// mu guards OAuthToken and GraphQLClient, as queries may be executed concurrently
	mu sync.Mutex
}

// Init - Initializes the FFLogs struct by generating an OAuth token and setting up the GraphQL client
func Init(ctx context.Context, env *env.Env) *FFLogs {
	ffl := &FFLogs{
		ClientId:     env.FFLOGS_CLIENT_ID,
		ClientSecret: env.FFLOGS_CLIENT_SECRET,
	}

	// Generate initial OAuth token and set up GraphQL client
	ffl.RefreshOAuthClient(ctx)
	return ffl
}

// generateOAuthToken - Generates an OAuth token using the client credentials flow and stores it in the FFLogs struct
func (ffl *FFLogs) generateOAuthToken(ctx context.Context) *oauth2.Token {
	config := &clientcredentials.Config{
		ClientID:     ffl.ClientId,
		ClientSecret: ffl.ClientSecret,
		TokenURL:     "https://www.fflogs.com/oauth/token",
	}

	token, err := config.Token(ctx)
	if err != nil {
		log.Fatalf("Failed to generate OAuth token: %v", err)
	}

	ffl.OAuthToken = token
	return token
}

// newGraphQLClient - Initializes a new GraphQL client with the current OAuth token
func (ffl *FFLogs) newGraphQLClient(ctx context.Context) *graphql.Client {
	httpClient := oauth2.NewClient(ctx, oauth2.StaticTokenSource(ffl.OAuthToken))
	return graphql.NewClient("https://www.fflogs.com/api/v2/client", httpClient)
}

// RefreshOAuthClient - Refreshes the OAuth token and updates the GraphQL client with the new token
func (ffl *FFLogs) RefreshOAuthClient(ctx context.Context) {
	ffl.generateOAuthToken(ctx)
	ffl.GraphQLClient = ffl.newGraphQLClient(ctx)
}

// client - Returns the GraphQL client, refreshing the OAuth token first if it has expired
func (ffl *FFLogs) client(ctx context.Context) GraphQLClientInterface {
	ffl.mu.Lock()
	defer ffl.mu.Unlock()

	if ffl.OAuthToken == nil || ffl.OAuthToken.Expiry.Before(time.Now()) {
		ffl.RefreshOAuthClient(ctx)
	}
	return ffl.GraphQLClient
}

// CheckCharacterClears - Fetches character rankings for every provided encounter in a single request
func (ffl *FFLogs) CheckCharacterClears(ctx context.Context, lodestoneId int64, encounters []Encounter) (map[Encounter]EncounterClear, error) {
	encounters = slices.Compact(slices.SortedFunc(slices.Values(encounters), func(a, b Encounter) int {
		return cmp.Or(cmp.Compare(a.ID, b.ID), cmp.Compare(a.Difficulty, b.Difficulty))
	}))
	results := make(map[Encounter]EncounterClear, len(encounters))
	if len(encounters) == 0 {
		return results, nil
	}

	raw, err := ffl.client(ctx).ExecRaw(ctx, characterClearsQuery(encounters), map[string]interface{}{
		"lodestoneId": lodestoneId,
	})
	if err != nil {
		return nil, err
	}

	var resp characterClearsResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("error unmarshaling FFLogs response: %w", err)
	}

	character := resp.CharacterData.Character
	for _, encounter := range encounters {
		results[encounter] = parseEncounterClear(character[encounterAlias(encounter)])
	}
	return results, nil
}

// parseEncounterClear - Determines whether an encounterRankings JSON scalar contains a clear
func parseEncounterClear(raw json.RawMessage) EncounterClear {
	// Missing or null rankings mean no data for this encounter
	if len(raw) == 0 || string(raw) == "null" {
		return EncounterClear{}
	}

	var rankings encounterRankings
	if err := json.Unmarshal(raw, &rankings); err != nil {
		return EncounterClear{Err: fmt.Errorf("error unmarshaling encounter rankings: %w", err)}
	}
	if rankings.Error != "" {
		return EncounterClear{Err: errors.New(rankings.Error)}
	}
	return EncounterClear{Cleared: rankings.TotalKills > 0}
}
