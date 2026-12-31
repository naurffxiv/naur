package clearingway

import (
	"github.com/bwmarrin/discordgo"
)

type MockSession struct {
	InteractionRespondFunc              func(interaction *discordgo.Interaction, response *discordgo.InteractionResponse, options ...discordgo.RequestOption) error
	InteractionResponseEditFunc         func(interaction *discordgo.Interaction, edit *discordgo.WebhookEdit, options ...discordgo.RequestOption) (*discordgo.Message, error)
	ApplicationCommandBulkOverwriteFunc func(appID string, guildID string, commands []*discordgo.ApplicationCommand, options ...discordgo.RequestOption) ([]*discordgo.ApplicationCommand, error)
	UserFunc                            func(userID string, options ...discordgo.RequestOption) (*discordgo.User, error)
	GuildRolesFunc                      func(guildID string, options ...discordgo.RequestOption) ([]*discordgo.Role, error)
	GuildRoleCreateFunc                 func(guildID string, data *discordgo.RoleParams, options ...discordgo.RequestOption) (*discordgo.Role, error)
	GuildMemberRoleAddFunc              func(guildID, userID, roleID string, options ...discordgo.RequestOption) error
	GuildMemberRoleRemoveFunc           func(guildID, userID, roleID string, options ...discordgo.RequestOption) error
}

func (m *MockSession) InteractionRespond(interaction *discordgo.Interaction, response *discordgo.InteractionResponse, options ...discordgo.RequestOption) error {
	if m.InteractionRespondFunc != nil {
		return m.InteractionRespondFunc(interaction, response, options...)
	}
	return nil
}

func (m *MockSession) InteractionResponseEdit(interaction *discordgo.Interaction, edit *discordgo.WebhookEdit, options ...discordgo.RequestOption) (*discordgo.Message, error) {
	if m.InteractionResponseEditFunc != nil {
		return m.InteractionResponseEditFunc(interaction, edit, options...)
	}
	return nil, nil
}

func (m *MockSession) ApplicationCommandBulkOverwrite(appID string, guildID string, commands []*discordgo.ApplicationCommand, options ...discordgo.RequestOption) ([]*discordgo.ApplicationCommand, error) {
	if m.ApplicationCommandBulkOverwriteFunc != nil {
		return m.ApplicationCommandBulkOverwriteFunc(appID, guildID, commands, options...)
	}
	return nil, nil
}

func (m *MockSession) User(userID string, options ...discordgo.RequestOption) (*discordgo.User, error) {
	if m.UserFunc != nil {
		return m.UserFunc(userID, options...)
	}
	return nil, nil
}

func (m *MockSession) GuildRoles(guildID string, options ...discordgo.RequestOption) ([]*discordgo.Role, error) {
	if m.GuildRolesFunc != nil {
		return m.GuildRolesFunc(guildID, options...)
	}
	return nil, nil
}

func (m *MockSession) GuildRoleCreate(guildID string, data *discordgo.RoleParams, options ...discordgo.RequestOption) (*discordgo.Role, error) {
	if m.GuildRoleCreateFunc != nil {
		return m.GuildRoleCreateFunc(guildID, data, options...)
	}
	return &discordgo.Role{ID: "created-" + data.Name, Name: data.Name}, nil
}

func (m *MockSession) GuildMemberRoleAdd(guildID, userID, roleID string, options ...discordgo.RequestOption) error {
	if m.GuildMemberRoleAddFunc != nil {
		return m.GuildMemberRoleAddFunc(guildID, userID, roleID, options...)
	}
	return nil
}

func (m *MockSession) GuildMemberRoleRemove(guildID, userID, roleID string, options ...discordgo.RequestOption) error {
	if m.GuildMemberRoleRemoveFunc != nil {
		return m.GuildMemberRoleRemoveFunc(guildID, userID, roleID, options...)
	}
	return nil
}

var _ Session = (*MockSession)(nil)

// RecordingSession - A MockSession that records response types and the latest content, including edits to deferred responses
type RecordingSession struct {
	MockSession
	ResponseTypes []discordgo.InteractionResponseType
	// ResponseFlags - Flags of each InteractionRespond call, in order
	ResponseFlags []discordgo.MessageFlags
	Content       string
	Edited        bool
}

func NewRecordingSession() *RecordingSession {
	s := &RecordingSession{}
	s.InteractionRespondFunc = func(interaction *discordgo.Interaction, response *discordgo.InteractionResponse, options ...discordgo.RequestOption) error {
		s.ResponseTypes = append(s.ResponseTypes, response.Type)
		var flags discordgo.MessageFlags
		if response.Data != nil {
			s.Content = response.Data.Content
			flags = response.Data.Flags
		}
		s.ResponseFlags = append(s.ResponseFlags, flags)
		return nil
	}
	s.InteractionResponseEditFunc = func(interaction *discordgo.Interaction, edit *discordgo.WebhookEdit, options ...discordgo.RequestOption) (*discordgo.Message, error) {
		s.Edited = true
		s.Content = *edit.Content
		return nil, nil
	}
	return s
}
