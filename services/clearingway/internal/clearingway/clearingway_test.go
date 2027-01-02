package clearingway

import (
	"clearingway/internal/clearingway/config"
	"clearingway/internal/env"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
)

func TestOnReady_RegistersCommandsAndEnsuresRoles(t *testing.T) {
	cw := &Clearingway{Config: &config.BotConfig{Encounters: map[string]*config.EncounterConfig{
		"M9S": encounterWithRoles("M9S"),
	}}}
	handler := NewCommandHandler()
	handler.Register(cw.PingCommand())

	session := newRoleSession()
	var registeredGuild string
	session.UserFunc = func(string, ...discordgo.RequestOption) (*discordgo.User, error) {
		return &discordgo.User{ID: "app"}, nil
	}
	session.ApplicationCommandBulkOverwriteFunc = func(appID, guildID string, commands []*discordgo.ApplicationCommand, options ...discordgo.RequestOption) ([]*discordgo.ApplicationCommand, error) {
		registeredGuild = guildID
		return nil, nil
	}
	var rolesFetchedFor []string
	session.GuildRolesFunc = func(guildID string, options ...discordgo.RequestOption) ([]*discordgo.Role, error) {
		rolesFetchedFor = append(rolesFetchedFor, guildID)
		return nil, nil
	}

	cw.onReady(session, &discordgo.Ready{Guilds: []*discordgo.Guild{{ID: "guild-1"}}}, handler,
		&env.Env{ENV: env.Development, DISCORD_TESTING_GUILD_ID: "test-guild"})

	assert.Equal(t, "test-guild", registeredGuild)
	assert.Equal(t, []string{"guild-1"}, rolesFetchedFor)
	assert.Len(t, session.Created, 5)
}

func TestOnReady_ContinuesAfterErrors(t *testing.T) {
	cw := &Clearingway{Config: &config.BotConfig{Encounters: map[string]*config.EncounterConfig{
		"M9S": encounterWithRoles("M9S"),
	}}}
	session := newRoleSession()
	session.UserFunc = func(string, ...discordgo.RequestOption) (*discordgo.User, error) {
		return nil, assert.AnError
	}
	var rolesFetchedFor []string
	session.GuildRolesFunc = func(guildID string, options ...discordgo.RequestOption) ([]*discordgo.Role, error) {
		rolesFetchedFor = append(rolesFetchedFor, guildID)
		return nil, assert.AnError
	}

	// Command registration and role errors are logged, not fatal
	cw.onReady(session, &discordgo.Ready{Guilds: []*discordgo.Guild{{ID: "guild-1"}, {ID: "guild-2"}}}, NewCommandHandler(),
		&env.Env{ENV: env.Production})

	assert.Equal(t, []string{"guild-1", "guild-2"}, rolesFetchedFor)
	assert.Empty(t, session.Created)
}
