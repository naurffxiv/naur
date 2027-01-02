package clearingway

import (
	"clearingway/internal/clearingway/config"
	"clearingway/internal/fflogs"
	"clearingway/internal/ffxiv"
	"clearingway/internal/lodestone"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

const clearsCommandTimeout = 2 * time.Minute

// messageSeparator - Divider between sections of a message, rendered as a horizontal line
const messageSeparator = "~~───────────────~~"

// difficultyOrder - Order in which difficulties are displayed, lower values first
var difficultyOrder = map[config.Difficulty]int{
	config.DifficultyUltimate: 0,
	config.DifficultySavage:   1,
	config.DifficultyExtreme:  2,
}

// PingCommand - Returns a ping command that responds with "Pong!".
func (cw *Clearingway) PingCommand() Command {
	return Command{
		ApplicationCommand: &discordgo.ApplicationCommand{
			Name:        "ping",
			Description: "Responds with Pong!",
		},
		Handler: func(session Session, inter *discordgo.InteractionCreate) error {
			err := session.InteractionRespond(inter.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Pong!",
				},
			})
			return err // nil if successful, error otherwise
		},
	}
}

// ClearsCommand - Returns a command that verifies a user owns a character and lists the configured content it has cleared.
func (cw *Clearingway) ClearsCommand() Command {
	return Command{
		ApplicationCommand: &discordgo.ApplicationCommand{
			Name:        "clears",
			Description: "Verify you own your character, list the content they have cleared, and update your roles.",
			Options:     characterCommandOptions(),
			// Roles can only be granted within a server
			Contexts: &[]discordgo.InteractionContextType{discordgo.InteractionContextGuild},
		},
		Handler: func(session Session, inter *discordgo.InteractionCreate) error {
			// Guard against stale registrations that still allow DMs
			if inter.GuildID == "" || inter.Member == nil || inter.Member.User == nil {
				return session.InteractionRespond(inter.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "This command can only be used in a server.",
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
			}

			// Extract and validate options, then defer since Lodestone/FFLogs requests can exceed Discord's 3 second response window
			char, responded, err := validateCharacterAndDefer(session, inter)
			if err != nil || responded {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), clearsCommandTimeout)
			defer cancel()

			content := cw.clearsLookup(ctx, session, inter.GuildID, inter.Member, char)
			_, err = session.InteractionResponseEdit(inter.Interaction, &discordgo.WebhookEdit{
				Content: &content,
			})
			return err
		},
	}
}

// clearsLookup - Finds the character on the Lodestone, verifies ownership, syncs the member's clear roles, and returns a
// message listing their clears and role changes
func (cw *Clearingway) clearsLookup(ctx context.Context, session Session, guildID string, member *discordgo.Member, char *ffxiv.Character) string {
	discordId := member.User.ID

	// Find the character on the Lodestone
	lodestoneId, err := cw.Lodestone.SearchCharacterLodestoneID(ctx, char.Name(), char.World)
	if err != nil {
		return lodestoneSearchErrorMessage(char, err)
	}
	char.LodestoneID = lodestoneId

	// Verify the user owns the character
	owned, err := cw.Lodestone.IsCharacterOwnedByDiscordUser(ctx, char.LodestoneID, discordId)
	if err != nil {
		log.Printf("Error checking Lodestone ownership of %d: %v", char.LodestoneID, err)
		return "Error verifying ownership. Please try again later."
	}
	if !owned {
		return fmt.Sprintf("I could not verify your ownership of `%s (%s)`! ", char.Name(), char.World) + cw.ownershipInstructions(discordId)
	}

	// Check FFLogs for clears of each configured encounter
	results := cw.checkEncounterClears(ctx, char.LodestoneID)
	if len(results) == 0 {
		return "No content is configured to check clears for."
	}

	message := clearsMessage(char, results)
	if rolesMessage := roleChangesMessage(syncClearRoles(session, guildID, member, results)); rolesMessage != "" {
		message += "\n\n" + messageSeparator + "\n\n" + rolesMessage
	}
	return message
}

type encounterClearResult struct {
	Encounter *config.EncounterConfig
	Cleared   bool
	Err       error
}

// checkEncounterClears - Checks every configured encounter for a clear using a single FFLogs request, returning results in display order
func (cw *Clearingway) checkEncounterClears(ctx context.Context, lodestoneId int64) []encounterClearResult {
	if cw.Config == nil {
		return nil
	}

	encounters := make([]*config.EncounterConfig, 0, len(cw.Config.GetEncounters()))
	var queries []fflogs.Encounter
	for _, encounter := range cw.Config.GetEncounters() {
		encounters = append(encounters, encounter)
		queries = append(queries, fflogsEncounters(encounter)...)
	}
	sortEncounters(encounters)

	clears, err := cw.FFLogs.CheckCharacterClears(ctx, lodestoneId, queries)
	if err != nil {
		log.Printf("Error checking FFLogs clears for %d: %v", lodestoneId, err)
	}

	results := make([]encounterClearResult, len(encounters))
	for i, encounter := range encounters {
		if err != nil {
			// The request as a whole failed, so no encounter could be checked
			results[i] = encounterClearResult{Encounter: encounter, Err: err}
			continue
		}
		results[i] = encounterClearFromIDs(encounter, clears)
	}
	return results
}

// fflogsDifficulty - Maps a configured difficulty to the FFLogs difficulty to query. Savage fights share encounter IDs
// with their Normal counterparts, so they must be queried at the Savage difficulty explicitly.
func fflogsDifficulty(difficulty config.Difficulty) fflogs.Difficulty {
	switch difficulty {
	case config.DifficultySavage:
		return fflogs.DifficultySavage
	default:
		return fflogs.DifficultyDefault
	}
}

// fflogsEncounters - Returns the FFLogs encounters to query for each of a configured encounter's IDs
func fflogsEncounters(encounter *config.EncounterConfig) []fflogs.Encounter {
	difficulty := fflogsDifficulty(encounter.Difficulty)
	queries := make([]fflogs.Encounter, 0, len(encounter.IDs))
	for _, encounterId := range encounter.IDs {
		queries = append(queries, fflogs.Encounter{ID: int64(encounterId), Difficulty: difficulty})
	}
	return queries
}

// encounterClearFromIDs - An encounter is cleared if any of its IDs is cleared. An error is only reported if no ID was cleared.
func encounterClearFromIDs(encounter *config.EncounterConfig, clears map[fflogs.Encounter]fflogs.EncounterClear) encounterClearResult {
	result := encounterClearResult{Encounter: encounter}
	var errs []error

	for _, query := range fflogsEncounters(encounter) {
		encounterClear := clears[query]
		if encounterClear.Cleared {
			result.Cleared = true
			return result
		}
		if encounterClear.Err != nil {
			log.Printf("FFLogs error for encounter %d (difficulty %d): %v", query.ID, query.Difficulty, encounterClear.Err)
			errs = append(errs, encounterClear.Err)
		}
	}

	result.Err = errors.Join(errs...)
	return result
}

// sortEncounters - Sorts encounters by difficulty (Ultimate, Savage, Extreme, then unknown), then by configured order, then by name
func sortEncounters(encounters []*config.EncounterConfig) {
	rank := func(d config.Difficulty) int {
		if order, ok := difficultyOrder[d]; ok {
			return order
		}
		return len(difficultyOrder)
	}
	slices.SortFunc(encounters, func(a, b *config.EncounterConfig) int {
		if diff := rank(a.Difficulty) - rank(b.Difficulty); diff != 0 {
			return diff
		}
		if diff := cmp.Compare(a.Order, b.Order); diff != 0 {
			return diff
		}
		return strings.Compare(a.Name, b.Name)
	})
}

// clearsMessage - Builds a message listing cleared encounters grouped by difficulty, plus any that could not be checked
func clearsMessage(char *ffxiv.Character, results []encounterClearResult) string {
	var sb strings.Builder
	var failed []string
	var currentDifficulty config.Difficulty
	anyCleared := false

	for _, result := range results {
		if result.Err != nil {
			failed = append(failed, result.Encounter.Name)
			continue
		}
		if !result.Cleared {
			continue
		}

		// Write a header for the first clear, and a difficulty heading whenever the difficulty changes
		if !anyCleared || result.Encounter.Difficulty != currentDifficulty {
			if !anyCleared {
				fmt.Fprintf(&sb, "Clears for `%s (%s)`:\n", char.Name(), char.World)
				anyCleared = true
			}
			currentDifficulty = result.Encounter.Difficulty
			fmt.Fprintf(&sb, "\n__**%s**__\n", currentDifficulty)
		}
		fmt.Fprintf(&sb, "⮕ %s\n", result.Encounter.Name)
	}

	if !anyCleared {
		fmt.Fprintf(&sb, "`%s (%s)` has not cleared any tracked content.\n", char.Name(), char.World)
	}
	if len(failed) > 0 {
		fmt.Fprintf(&sb, "\nCould not check: %s. Please try again later.", strings.Join(failed, ", "))
	}

	return strings.TrimRight(sb.String(), "\n")
}

// ============== SHARED CHARACTER HELPERS ==============

// characterCommandOptions - Returns the options used by commands that look up a character
func characterCommandOptions() []*discordgo.ApplicationCommandOption {
	return []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "first_name",
			Description: "The character's first name",
			Required:    true,
		},
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "last_name",
			Description: "The character's last name",
			Required:    true,
		},
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "world",
			Description: "The character's world",
			Required:    true,
		},
	}
}

// validateCharacterAndDefer - Extracts and validates the character options. If invalid, responds with an error message and
// returns responded = true. Otherwise, defers the response so it can be edited once slow requests complete.
// All responses are ephemeral so only the invoking user can see them.
func validateCharacterAndDefer(session Session, inter *discordgo.InteractionCreate) (char *ffxiv.Character, responded bool, err error) {
	var firstName, lastName, world string
	for _, option := range inter.ApplicationCommandData().Options {
		switch option.Name {
		case "first_name":
			firstName = option.StringValue()
		case "last_name":
			lastName = option.StringValue()
		case "world":
			world = option.StringValue()
		}
	}

	// Validate options - respond immediately as no external calls are needed
	char, err = ffxiv.NewCharacter(firstName, lastName, world)
	if err != nil {
		return nil, true, session.InteractionRespond(inter.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: invalidCharacterMessage(err, world),
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	if err := session.InteractionRespond(inter.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		// Edits to the deferred response inherit its ephemeral flag
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return nil, false, err
	}
	return char, false, nil
}

// invalidCharacterMessage - Returns a user-facing message for character validation errors
func invalidCharacterMessage(err error, world string) string {
	if errors.Is(err, ffxiv.ErrInvalidWorld) {
		return fmt.Sprintf("`%s` is not a valid world! Make sure you spelled your world name properly.", world)
	}
	return fmt.Sprintf("Invalid character name! First and last names must each be at least %d characters.", ffxiv.MinNameLength)
}

// lodestoneSearchErrorMessage - Returns a user-facing message for Lodestone search errors
func lodestoneSearchErrorMessage(char *ffxiv.Character, err error) string {
	switch {
	case errors.Is(err, lodestone.ErrCharacterNotFound):
		return fmt.Sprintf("No character found on the Lodestone for `%s (%s)`. If you recently renamed or transferred, it can take up to a day for the Lodestone to update.", char.Name(), char.World)
	case errors.Is(err, lodestone.ErrMultipleCharactersFound):
		return fmt.Sprintf("Multiple characters named `%s` were found on %s. Please make sure the name is exact.", char.Name(), char.World)
	default:
		log.Printf("Error searching Lodestone for %s (%s): %v", char.Name(), char.World, err)
		return "Error searching the Lodestone. Please try again later."
	}
}

// ownershipInstructions - Returns instructions for adding the ownership code to a Lodestone bio
func (cw *Clearingway) ownershipInstructions(discordId string) string {
	return fmt.Sprintf("Add the following code to your Lodestone bio and try again:\n**%s**\nYou can edit your bio at %s",
		lodestone.OwnershipCode(discordId), cw.Lodestone.ProfileSettingsURL())
}

// interactionUserID - Returns the ID of the user who triggered the interaction
func interactionUserID(inter *discordgo.InteractionCreate) string {
	if inter.Member != nil && inter.Member.User != nil {
		return inter.Member.User.ID
	}
	if inter.User != nil {
		return inter.User.ID
	}
	return ""
}
