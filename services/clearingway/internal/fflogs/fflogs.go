package fflogs

import (
	"clearingway/internal/env"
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

// CheckCharacterClears - Fetches character rankings for every provided encounterId in a single request
func (ffl *FFLogs) CheckCharacterClears(ctx context.Context, lodestoneId int64, encounterIds []int64) (map[int64]EncounterClear, error) {
	encounterIds = slices.Compact(slices.Sorted(slices.Values(encounterIds)))
	results := make(map[int64]EncounterClear, len(encounterIds))
	if len(encounterIds) == 0 {
		return results, nil
	}

	raw, err := ffl.client(ctx).ExecRaw(ctx, characterClearsQuery(encounterIds), map[string]interface{}{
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
	for _, encounterId := range encounterIds {
		results[encounterId] = parseEncounterClear(character[encounterAlias(encounterId)])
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
