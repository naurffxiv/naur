package clearingway

import (
	"clearingway/internal/clearingway/config"
	"clearingway/internal/fflogs"
	"clearingway/internal/lodestone"
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPingCommand(t *testing.T) {
	cmd := (&Clearingway{}).PingCommand()

	assert.Equal(t, "ping", cmd.ApplicationCommand.Name)
	assert.Equal(t, "Responds with Pong!", cmd.ApplicationCommand.Description)
	assert.NotNil(t, cmd.Handler)

	t.Run("handler responds with Pong!", func(t *testing.T) {
		var capturedResponse *discordgo.InteractionResponse

		mockSession := &MockSession{
			InteractionRespondFunc: func(interaction *discordgo.Interaction, response *discordgo.InteractionResponse, options ...discordgo.RequestOption) error {
				capturedResponse = response
				return nil
			},
		}

		cmdData := &discordgo.ApplicationCommandInteractionData{
			Name: "ping",
		}

		interaction := &discordgo.InteractionCreate{
			Interaction: &discordgo.Interaction{
				ID:   "test-interaction-id",
				Type: discordgo.InteractionApplicationCommand,
				Data: cmdData,
			},
		}

		err := cmd.Handler(mockSession, interaction)
		assert.NoError(t, err)
		assert.NotNil(t, capturedResponse)
		assert.Equal(t, discordgo.InteractionResponseChannelMessageWithSource, capturedResponse.Type)
		assert.Equal(t, "Pong!", capturedResponse.Data.Content)
	})

	t.Run("handler returns error when session returns error", func(t *testing.T) {
		expectedError := assert.AnError
		mockSession := &MockSession{
			InteractionRespondFunc: func(interaction *discordgo.Interaction, response *discordgo.InteractionResponse, options ...discordgo.RequestOption) error {
				return expectedError
			},
		}

		cmdData := &discordgo.ApplicationCommandInteractionData{
			Name: "ping",
		}

		interaction := &discordgo.InteractionCreate{
			Interaction: &discordgo.Interaction{
				ID:   "test-interaction-id",
				Type: discordgo.InteractionApplicationCommand,
				Data: cmdData,
			},
		}

		err := cmd.Handler(mockSession, interaction)
		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
	})
}

// ============== ClearsCommand ==============

// characterInteraction - Builds a guild interaction with character options from user 123456789
func characterInteraction(command, firstName, lastName, world string) *discordgo.InteractionCreate {
	return &discordgo.InteractionCreate{
		Interaction: &discordgo.Interaction{
			ID:      "test-interaction-id",
			Type:    discordgo.InteractionApplicationCommand,
			GuildID: "test-guild-id",
			Member:  &discordgo.Member{User: &discordgo.User{ID: "123456789"}},
			Data: discordgo.ApplicationCommandInteractionData{
				Name: command,
				Options: []*discordgo.ApplicationCommandInteractionDataOption{
					{Name: "first_name", Type: discordgo.ApplicationCommandOptionString, Value: firstName},
					{Name: "last_name", Type: discordgo.ApplicationCommandOptionString, Value: lastName},
					{Name: "world", Type: discordgo.ApplicationCommandOptionString, Value: world},
				},
			},
		},
	}
}

// clearsTestConfig - Returns a config with an encounter of each difficulty, deliberately out of display order
func clearsTestConfig() *config.BotConfig {
	return &config.BotConfig{
		Encounters: map[string]*config.EncounterConfig{
			"M8S":                             {IDs: []int{100}, Name: "M8S", Difficulty: config.DifficultySavage},
			"M5S":                             {IDs: []int{97}, Name: "M5S", Difficulty: config.DifficultySavage},
			"The Windward Wilds (Extreme)":    {IDs: []int{1082}, Name: "The Windward Wilds (Extreme)", Difficulty: config.DifficultyExtreme},
			"The Omega Protocol (Ultimate)":   {IDs: []int{1068, 1077}, Name: "The Omega Protocol (Ultimate)", Difficulty: config.DifficultyUltimate},
			"Dragonsong's Reprise (Ultimate)": {IDs: []int{1065, 1076}, Name: "Dragonsong's Reprise (Ultimate)", Difficulty: config.DifficultyUltimate},
		},
	}
}

// ownedLodestone - Returns a MockLodestone that finds the character with ID 12345 owned by the user
func ownedLodestone() *MockLodestone {
	return &MockLodestone{
		SearchCharacterLodestoneIDFunc: func(ctx context.Context, name, world string) (int64, error) {
			return 12345, nil
		},
		IsCharacterOwnedByDiscordUserFunc: func(ctx context.Context, lodestoneId int64, discordId string) (bool, error) {
			return true, nil
		},
	}
}

// fflogsReturning - Returns a MockFFLogs that responds to CheckCharacterClears with the provided results, keyed by
// encounter ID regardless of the difficulty queried
func fflogsReturning(results map[int64]fflogs.EncounterClear) *MockFFLogs {
	return &MockFFLogs{
		CheckCharacterClearsFunc: func(ctx context.Context, lodestoneId int64, encounters []fflogs.Encounter) (map[fflogs.Encounter]fflogs.EncounterClear, error) {
			clears := make(map[fflogs.Encounter]fflogs.EncounterClear, len(encounters))
			for _, encounter := range encounters {
				clears[encounter] = results[encounter.ID]
			}
			return clears, nil
		},
	}
}

// clearedFFLogs - Returns a MockFFLogs reporting clears for the provided encounter IDs only
func clearedFFLogs(clearedIds ...int64) *MockFFLogs {
	results := map[int64]fflogs.EncounterClear{}
	for _, id := range clearedIds {
		results[id] = fflogs.EncounterClear{Cleared: true}
	}
	return fflogsReturning(results)
}

func TestClearsCommand_CommandMetadata(t *testing.T) {
	cmd := (&Clearingway{}).ClearsCommand()

	assert.Equal(t, "clears", cmd.ApplicationCommand.Name)
	require.NotNil(t, cmd.ApplicationCommand.Contexts)
	assert.Equal(t, []discordgo.InteractionContextType{discordgo.InteractionContextGuild}, *cmd.ApplicationCommand.Contexts)
	require.Len(t, cmd.ApplicationCommand.Options, 3)
	for i, name := range []string{"first_name", "last_name", "world"} {
		assert.Equal(t, name, cmd.ApplicationCommand.Options[i].Name)
		assert.True(t, cmd.ApplicationCommand.Options[i].Required)
		assert.Equal(t, discordgo.ApplicationCommandOptionString, cmd.ApplicationCommand.Options[i].Type)
	}
}

func TestClearsCommand_Handler_ListsClearsGroupedByDifficulty(t *testing.T) {
	var calls int
	var capturedLodestoneId int64
	var capturedEncounters []fflogs.Encounter
	ffl := clearedFFLogs(1077, 97, 100, 1082)
	check := ffl.CheckCharacterClearsFunc
	ffl.CheckCharacterClearsFunc = func(ctx context.Context, lodestoneId int64, encounters []fflogs.Encounter) (map[fflogs.Encounter]fflogs.EncounterClear, error) {
		calls++
		capturedLodestoneId = lodestoneId
		capturedEncounters = encounters
		return check(ctx, lodestoneId, encounters)
	}

	cw := &Clearingway{Config: clearsTestConfig(), Lodestone: ownedLodestone(), FFLogs: ffl}
	session := NewRecordingSession()

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "alicja", "tester", "gilgamesh"))

	assert.NoError(t, err)
	assert.Equal(t, []discordgo.InteractionResponseType{discordgo.InteractionResponseDeferredChannelMessageWithSource}, session.ResponseTypes)
	assert.Equal(t, []discordgo.MessageFlags{discordgo.MessageFlagsEphemeral}, session.ResponseFlags)
	assert.True(t, session.Edited)
	assert.Equal(t, "Clears for `Alicja Tester (Gilgamesh)`:\n"+
		"\n__**Ultimate**__\n"+
		"⮕ The Omega Protocol (Ultimate)\n"+
		"\n__**Savage**__\n"+
		"⮕ M5S\n"+
		"⮕ M8S\n"+
		"\n__**Extreme**__\n"+
		"⮕ The Windward Wilds (Extreme)", session.Content)
	// All configured encounter IDs are checked in a single request
	assert.Equal(t, 1, calls)
	assert.Equal(t, int64(12345), capturedLodestoneId)
	// Savage encounters are queried at the Savage difficulty, as they share IDs with their Normal counterparts
	assert.ElementsMatch(t, []fflogs.Encounter{
		{ID: 100, Difficulty: fflogs.DifficultySavage},
		{ID: 97, Difficulty: fflogs.DifficultySavage},
		{ID: 1082, Difficulty: fflogs.DifficultyDefault},
		{ID: 1068, Difficulty: fflogs.DifficultyDefault},
		{ID: 1077, Difficulty: fflogs.DifficultyDefault},
		{ID: 1065, Difficulty: fflogs.DifficultyDefault},
		{ID: 1076, Difficulty: fflogs.DifficultyDefault},
	}, capturedEncounters)
}

func TestClearsCommand_Handler_NoClears(t *testing.T) {
	cw := &Clearingway{Config: clearsTestConfig(), Lodestone: ownedLodestone(), FFLogs: clearedFFLogs()}
	session := NewRecordingSession()

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

	assert.NoError(t, err)
	assert.Equal(t, "`Alicja Tester (Gilgamesh)` has not cleared any tracked content.", session.Content)
}

func TestClearsCommand_Handler_AnyClearedIDCounts(t *testing.T) {
	cw := &Clearingway{
		Config: &config.BotConfig{Encounters: map[string]*config.EncounterConfig{
			"UCoB": {IDs: []int{1060, 1047, 1039, 1073}, Name: "UCoB", Difficulty: config.DifficultyUltimate},
		}},
		Lodestone: ownedLodestone(),
		FFLogs:    clearedFFLogs(1039),
	}
	session := NewRecordingSession()

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

	assert.NoError(t, err)
	assert.Contains(t, session.Content, "⮕ UCoB")
}

func TestClearsCommand_Handler_NormalClearDoesNotCountForSavage(t *testing.T) {
	cw := &Clearingway{
		Config: &config.BotConfig{Encounters: map[string]*config.EncounterConfig{
			"M5S": {IDs: []int{97}, Name: "M5S", Difficulty: config.DifficultySavage},
		}},
		Lodestone: ownedLodestone(),
		FFLogs: &MockFFLogs{
			CheckCharacterClearsFunc: func(ctx context.Context, lodestoneId int64, encounters []fflogs.Encounter) (map[fflogs.Encounter]fflogs.EncounterClear, error) {
				// Only the Normal version of the fight has been cleared
				return map[fflogs.Encounter]fflogs.EncounterClear{
					{ID: 97, Difficulty: fflogs.DifficultyNormal}:  {Cleared: true},
					{ID: 97, Difficulty: fflogs.DifficultySavage}:  {},
					{ID: 97, Difficulty: fflogs.DifficultyDefault}: {Cleared: true},
				}, nil
			},
		},
	}
	session := NewRecordingSession()

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

	assert.NoError(t, err)
	assert.Equal(t, "`Alicja Tester (Gilgamesh)` has not cleared any tracked content.", session.Content)
}

func TestClearsCommand_Handler_PartialFFLogsErrors(t *testing.T) {
	cw := &Clearingway{
		Config:    clearsTestConfig(),
		Lodestone: ownedLodestone(),
		FFLogs: fflogsReturning(map[int64]fflogs.EncounterClear{
			97: {Cleared: true},
			// An error on one ID is ignored if another ID of the same encounter is cleared
			1065: {Err: errors.New("boom")},
			1076: {Cleared: true},
			100:  {Err: errors.New("boom")},
			1082: {Err: errors.New("boom")},
		}),
	}
	session := NewRecordingSession()

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

	assert.NoError(t, err)
	assert.Equal(t, "Clears for `Alicja Tester (Gilgamesh)`:\n"+
		"\n__**Ultimate**__\n"+
		"⮕ Dragonsong's Reprise (Ultimate)\n"+
		"\n__**Savage**__\n"+
		"⮕ M5S\n"+
		"\nCould not check: M8S, The Windward Wilds (Extreme). Please try again later.", session.Content)
}

func TestClearsCommand_Handler_FFLogsRequestError(t *testing.T) {
	cw := &Clearingway{
		Config: &config.BotConfig{Encounters: map[string]*config.EncounterConfig{
			"M5S": {IDs: []int{97}, Name: "M5S", Difficulty: config.DifficultySavage},
			"M6S": {IDs: []int{98}, Name: "M6S", Difficulty: config.DifficultySavage},
		}},
		Lodestone: ownedLodestone(),
		FFLogs: &MockFFLogs{
			CheckCharacterClearsFunc: func(ctx context.Context, lodestoneId int64, encounters []fflogs.Encounter) (map[fflogs.Encounter]fflogs.EncounterClear, error) {
				return nil, errors.New("boom")
			},
		},
	}
	session := NewRecordingSession()

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

	assert.NoError(t, err)
	assert.Equal(t, "`Alicja Tester (Gilgamesh)` has not cleared any tracked content.\n\nCould not check: M5S, M6S. Please try again later.", session.Content)
}

func TestClearsCommand_Handler_NoEncountersConfigured(t *testing.T) {
	for name, cfg := range map[string]*config.BotConfig{"nil config": nil, "empty config": {}} {
		t.Run(name, func(t *testing.T) {
			cw := &Clearingway{Config: cfg, Lodestone: ownedLodestone(), FFLogs: clearedFFLogs()}
			session := NewRecordingSession()

			err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

			assert.NoError(t, err)
			assert.Equal(t, "No content is configured to check clears for.", session.Content)
		})
	}
}

func TestClearsCommand_Handler_NotOwned(t *testing.T) {
	fflogsCalled := false
	cw := &Clearingway{
		Config: clearsTestConfig(),
		Lodestone: &MockLodestone{
			SearchCharacterLodestoneIDFunc: func(ctx context.Context, name, world string) (int64, error) {
				return 12345, nil
			},
			IsCharacterOwnedByDiscordUserFunc: func(ctx context.Context, lodestoneId int64, discordId string) (bool, error) {
				assert.Equal(t, int64(12345), lodestoneId)
				assert.Equal(t, "123456789", discordId)
				return false, nil
			},
		},
		FFLogs: &MockFFLogs{
			CheckCharacterClearsFunc: func(ctx context.Context, lodestoneId int64, encounters []fflogs.Encounter) (map[fflogs.Encounter]fflogs.EncounterClear, error) {
				fflogsCalled = true
				return nil, nil
			},
		},
	}
	session := NewRecordingSession()

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

	assert.NoError(t, err)
	assert.False(t, fflogsCalled)
	assert.Contains(t, session.Content, "I could not verify your ownership of `Alicja Tester (Gilgamesh)`!")
	assert.Contains(t, session.Content, lodestone.OwnershipCode("123456789"))
	assert.Contains(t, session.Content, "https://lodestone.test/my/setting/profile/")
}

func TestClearsCommand_Handler_OwnershipError(t *testing.T) {
	lodestoneMock := ownedLodestone()
	lodestoneMock.IsCharacterOwnedByDiscordUserFunc = func(ctx context.Context, lodestoneId int64, discordId string) (bool, error) {
		return false, errors.New("boom")
	}
	cw := &Clearingway{Config: clearsTestConfig(), Lodestone: lodestoneMock, FFLogs: clearedFFLogs(97)}
	session := NewRecordingSession()

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

	assert.NoError(t, err)
	assert.Equal(t, "Error verifying ownership. Please try again later.", session.Content)
}

func TestClearsCommand_Handler_SearchErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{"not found", fmt.Errorf("%w: x", lodestone.ErrCharacterNotFound), "No character found on the Lodestone for `Alicja Tester (Gilgamesh)`"},
		{"multiple", fmt.Errorf("%w: x", lodestone.ErrMultipleCharactersFound), "Multiple characters named `Alicja Tester` were found on Gilgamesh"},
		{"other", errors.New("boom"), "Error searching the Lodestone"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cw := &Clearingway{
				Config: clearsTestConfig(),
				Lodestone: &MockLodestone{
					SearchCharacterLodestoneIDFunc: func(ctx context.Context, name, world string) (int64, error) {
						return 0, tt.err
					},
				},
				FFLogs: clearedFFLogs(97),
			}
			session := NewRecordingSession()

			err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

			assert.NoError(t, err)
			assert.Contains(t, session.Content, tt.expected)
		})
	}
}

func TestClearsCommand_Handler_InvalidCharacter(t *testing.T) {
	tests := []struct {
		name                       string
		firstName, lastName, world string
		expected                   string
	}{
		{"invalid world", "Alicja", "Tester", "Narnia", "`Narnia` is not a valid world! Make sure you spelled your world name properly."},
		{"invalid name", "A", "Tester", "Gilgamesh", "Invalid character name! First and last names must each be at least 2 characters."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cw := &Clearingway{Config: clearsTestConfig(), Lodestone: &MockLodestone{}, FFLogs: &MockFFLogs{}}
			session := NewRecordingSession()

			err := cw.ClearsCommand().Handler(session, characterInteraction("clears", tt.firstName, tt.lastName, tt.world))

			assert.NoError(t, err)
			assert.Equal(t, []discordgo.InteractionResponseType{discordgo.InteractionResponseChannelMessageWithSource}, session.ResponseTypes)
			assert.Equal(t, []discordgo.MessageFlags{discordgo.MessageFlagsEphemeral}, session.ResponseFlags)
			assert.False(t, session.Edited)
			assert.Equal(t, tt.expected, session.Content)
		})
	}
}

func TestClearsCommand_Handler_DeferError(t *testing.T) {
	cw := &Clearingway{Config: clearsTestConfig(), Lodestone: ownedLodestone(), FFLogs: clearedFFLogs()}
	session := &MockSession{
		InteractionRespondFunc: func(interaction *discordgo.Interaction, response *discordgo.InteractionResponse, options ...discordgo.RequestOption) error {
			return assert.AnError
		},
	}

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

	assert.ErrorIs(t, err, assert.AnError)
}

func TestClearsCommand_Handler_EditError(t *testing.T) {
	cw := &Clearingway{Config: clearsTestConfig(), Lodestone: ownedLodestone(), FFLogs: clearedFFLogs()}
	session := NewRecordingSession()
	session.InteractionResponseEditFunc = func(interaction *discordgo.Interaction, edit *discordgo.WebhookEdit, options ...discordgo.RequestOption) (*discordgo.Message, error) {
		return nil, assert.AnError
	}

	err := cw.ClearsCommand().Handler(session, characterInteraction("clears", "Alicja", "Tester", "Gilgamesh"))

	assert.ErrorIs(t, err, assert.AnError)
}

func TestSortEncounters(t *testing.T) {
	encounters := []*config.EncounterConfig{
		{Name: "B Extreme", Difficulty: config.DifficultyExtreme},
		{Name: "Unknown", Difficulty: "Normal"},
		{Name: "B Savage", Difficulty: config.DifficultySavage},
		{Name: "A Extreme", Difficulty: config.DifficultyExtreme},
		{Name: "Z Ultimate", Difficulty: config.DifficultyUltimate},
		{Name: "A Savage", Difficulty: config.DifficultySavage},
	}

	sortEncounters(encounters)

	var names []string
	for _, e := range encounters {
		names = append(names, e.Name)
	}
	assert.Equal(t, []string{"Z Ultimate", "A Savage", "B Savage", "A Extreme", "B Extreme", "Unknown"}, names)
}

func TestSortEncounters_Order(t *testing.T) {
	encounters := []*config.EncounterConfig{
		{Name: "A Savage", Difficulty: config.DifficultySavage, Order: 2},
		{Name: "B Extreme", Difficulty: config.DifficultyExtreme, Order: 0},
		{Name: "C Savage", Difficulty: config.DifficultySavage, Order: 1},
		{Name: "B Savage", Difficulty: config.DifficultySavage, Order: 1},
		// Order applies within a difficulty, so a low order does not move an Extreme above Savages
		{Name: "A Extreme", Difficulty: config.DifficultyExtreme, Order: -5},
		{Name: "Z Ultimate", Difficulty: config.DifficultyUltimate, Order: 10},
	}

	sortEncounters(encounters)

	var names []string
	for _, e := range encounters {
		names = append(names, e.Name)
	}
	// Same order falls back to name
	assert.Equal(t, []string{"Z Ultimate", "B Savage", "C Savage", "A Savage", "A Extreme", "B Extreme"}, names)
}

func TestInteractionUserID(t *testing.T) {
	guild := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{Member: &discordgo.Member{User: &discordgo.User{ID: "guild-user"}}}}
	dm := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{User: &discordgo.User{ID: "dm-user"}}}
	none := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{}}

	assert.Equal(t, "guild-user", interactionUserID(guild))
	assert.Equal(t, "dm-user", interactionUserID(dm))
	assert.Empty(t, interactionUserID(none))
}
