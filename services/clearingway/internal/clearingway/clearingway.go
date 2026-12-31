package clearingway

import (
	"clearingway/internal/clearingway/config"
	"clearingway/internal/discord"
	"clearingway/internal/env"
	"clearingway/internal/fflogs"
	"clearingway/internal/lodestone"
	"context"
	"log"

	"github.com/bwmarrin/discordgo"
)

type FFLogsInterface interface {
	CheckCharacterClears(ctx context.Context, lodestoneId int64, encounters []fflogs.Encounter) (map[fflogs.Encounter]fflogs.EncounterClear, error)
}

type LodestoneInterface interface {
	SearchCharacterLodestoneID(ctx context.Context, name, world string) (int64, error)
	IsCharacterOwnedByDiscordUser(ctx context.Context, lodestoneId int64, discordId string) (bool, error)
	CharacterURL(lodestoneId int64) string
	ProfileSettingsURL() string
}

type Clearingway struct {
	Config         *config.BotConfig
	Discord        *discord.Discord
	FFLogs         FFLogsInterface
	Lodestone      LodestoneInterface
	CommandHandler *CommandHandler
}

// NewBotInstance - Initializes a new Clearingway bot instance
func NewBotInstance(loadedEnv *env.Env) (*Clearingway, error) {
	ctx := context.Background()

	// ============== LOAD CONFIG ==============
	loadedConfig, err := config.InitBotConfig(loadedEnv.CONFIG_PATH)
	if err != nil {
		return nil, err
	}

	// ============== INITIALIZE DISCORD ==============
	discordClient, err := discord.NewSession(loadedEnv.DISCORD_TOKEN)
	if err != nil {
		return nil, err
	}

	// ============== INITIALIZE CLEARINGWAY ==============
	cw := &Clearingway{
		Config:    loadedConfig,
		Discord:   discordClient,
		FFLogs:    fflogs.Init(ctx, loadedEnv),
		Lodestone: lodestone.Init(),
	}

	// ============== INITIALIZE COMMAND HANDLER ==============
	cw.CommandHandler = cw.initCommandHandler(discordClient.Session, loadedEnv)

	return cw, nil
}

// initCommandHandler - Sets up the command handler and registers commands
func (cw *Clearingway) initCommandHandler(session *discordgo.Session, loadedEnv *env.Env) *CommandHandler {
	handler := NewCommandHandler()

	handler.Register(cw.PingCommand())
	handler.Register(cw.ClearsCommand())

	if loadedEnv.ENV == env.Development {
		log.Printf("Development environment set - registering non-production commands")
		handler.Register(cw.GetClearsCommand())
		handler.Register(cw.LodestoneCommand())
	}

	session.AddHandler(func(session *discordgo.Session, ready *discordgo.Ready) {
		cw.onReady(session, ready, handler, loadedEnv)
	})

	session.AddHandler(func(session *discordgo.Session, inter *discordgo.InteractionCreate) {
		err := handler.HandleInteraction(session, inter)
		if err != nil {
			log.Printf("Error handling interaction: %v", err)
		}
	})

	return handler
}

// onReady - Registers commands and ensures configured roles exist in each guild the bot is in
func (cw *Clearingway) onReady(session Session, ready *discordgo.Ready, handler *CommandHandler, loadedEnv *env.Env) {
	// If env is development, register commands to test guild only
	// If this is a blank string, commands are registered globally
	testingGuildId := ""
	if loadedEnv.ENV == env.Development {
		testingGuildId = loadedEnv.DISCORD_TESTING_GUILD_ID
		if testingGuildId == "" {
			log.Printf("DISCORD_TESTING_GUILD_ID not set - registering development commands globally")
		}
	}

	if err := handler.RegisterAll(session, testingGuildId); err != nil {
		log.Printf("Error registering commands: %v", err)
	}

	// The bot is only expected to be in one guild, but handle every guild it is in
	for _, guild := range ready.Guilds {
		// Each role is logged by ensureGuildRoles; only failures need logging here
		if _, err := ensureGuildRoles(session, guild.ID, cw.Config); err != nil {
			log.Printf("Error ensuring roles in guild %s: %v", guild.ID, err)
		}
	}
}

// Start - Opens the Discord session
func (cw *Clearingway) Start() error {
	return cw.Discord.Session.Open()
}

// Stop - Closes the Discord session
func (cw *Clearingway) Stop() error {
	return cw.Discord.Session.Close()
}

// GetConfig - Returns the bot configuration
func (cw *Clearingway) GetConfig() *config.BotConfig {
	return cw.Config
}

// GetDiscord - Returns the Discord client
func (cw *Clearingway) GetDiscord() *discord.Discord {
	return cw.Discord
}
