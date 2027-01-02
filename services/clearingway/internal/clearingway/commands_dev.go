package clearingway

import (
	"clearingway/internal/fflogs"
	"clearingway/internal/ffxiv"
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

const lodestoneCommandTimeout = 60 * time.Second

// GetClearsCommand - Returns a command that retrieves if a lodestone ID has cleared an encounter.
func (cw *Clearingway) GetClearsCommand() Command {
	return Command{
		ApplicationCommand: &discordgo.ApplicationCommand{
			Name:        "getclears",
			Description: "Retrieves the number of clears for a specified player.",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "lodestone_id",
					Description: "The Lodestone ID of the player to retrieve clears for.",
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "encounter_id",
					Description: "The encounter ID to check for",
					Required:    true,
				},
			},
		},
		Handler: func(session Session, inter *discordgo.InteractionCreate) error {
			// Extract options
			var lodestoneId int64
			var encounterId int64

			for _, option := range inter.ApplicationCommandData().Options {
				switch option.Name {
				case "lodestone_id":
					lodestoneId = option.IntValue()
				case "encounter_id":
					encounterId = option.IntValue()
				}
			}

			// Validate options
			if lodestoneId == 0 || encounterId == 0 {
				return session.InteractionRespond(inter.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Invalid options provided. Please ensure both lodestoneId and encounterId are provided and valid.",
					},
				})
			}

			// Retrieve clears from FFLogs
			ctx := context.TODO()
			query := fflogs.Encounter{ID: encounterId}
			clears, err := cw.FFLogs.CheckCharacterClears(ctx, lodestoneId, []fflogs.Encounter{query})
			if err == nil {
				err = clears[query].Err
			}
			if err != nil {
				log.Printf("Error checking character clears: %v", err)
				return session.InteractionRespond(inter.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Error retrieving player clears. Please try again later.",
					},
				})
			}

			// Respond with the number of clears
			responseContent := "Player has no clears for the specified encounter."
			if clears[query].Cleared {
				responseContent = "Player has at least 1 clear for the specified encounter!"
			}

			return session.InteractionRespond(inter.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: responseContent,
				},
			})
		},
	}
}

// LodestoneCommand - Returns a command that searches the Lodestone for a character and checks if the invoking user owns it.
func (cw *Clearingway) LodestoneCommand() Command {
	return Command{
		ApplicationCommand: &discordgo.ApplicationCommand{
			Name:        "lodestone",
			Description: "Searches the Lodestone for a character and checks if you own it.",
			Options:     characterCommandOptions(),
		},
		Handler: func(session Session, inter *discordgo.InteractionCreate) error {
			// Extract and validate options, then defer since Lodestone requests can exceed Discord's 3 second response window
			char, responded, err := validateCharacterAndDefer(session, inter)
			if err != nil || responded {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), lodestoneCommandTimeout)
			defer cancel()

			content := cw.lodestoneLookup(ctx, char, interactionUserID(inter))
			_, err = session.InteractionResponseEdit(inter.Interaction, &discordgo.WebhookEdit{
				Content: &content,
			})
			return err
		},
	}
}

// lodestoneLookup - Searches for the character and checks ownership and returns a message describing the result
func (cw *Clearingway) lodestoneLookup(ctx context.Context, char *ffxiv.Character, discordId string) string {
	lodestoneId, err := cw.Lodestone.SearchCharacterLodestoneID(ctx, char.Name(), char.World)
	if err != nil {
		return lodestoneSearchErrorMessage(char, err)
	}
	char.LodestoneID = lodestoneId

	var sb strings.Builder
	fmt.Fprintf(&sb, "Found `%s (%s)` on the Lodestone!\n", char.Name(), char.World)
	fmt.Fprintf(&sb, "Lodestone ID: `%d`\n%s\n\n", char.LodestoneID, cw.Lodestone.CharacterURL(char.LodestoneID))

	owned, err := cw.Lodestone.IsCharacterOwnedByDiscordUser(ctx, char.LodestoneID, discordId)
	switch {
	case err != nil:
		log.Printf("Error checking Lodestone ownership of %d: %v", char.LodestoneID, err)
		sb.WriteString("Error verifying ownership. Please try again later.")
	case owned:
		fmt.Fprintf(&sb, "Ownership verified for <@%s>.", discordId)
	default:
		sb.WriteString("Could not verify ownership. " + cw.ownershipInstructions(discordId))
	}

	return sb.String()
}
