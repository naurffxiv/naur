package clearingway

import (
	"bytes"
	"clearingway/internal/clearingway/config"
	"clearingway/internal/fflogs"
	"errors"
	"log"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// roleSession - A RecordingSession backed by an in-memory guild that records role operations
type roleSession struct {
	*RecordingSession
	Roles   []*discordgo.Role
	Created []*discordgo.RoleParams
	Added   []string // Role IDs
	Removed []string // Role IDs
}

func newRoleSession(roles ...*discordgo.Role) *roleSession {
	s := &roleSession{RecordingSession: NewRecordingSession(), Roles: roles}
	s.GuildRolesFunc = func(guildID string, options ...discordgo.RequestOption) ([]*discordgo.Role, error) {
		return s.Roles, nil
	}
	s.GuildRoleCreateFunc = func(guildID string, data *discordgo.RoleParams, options ...discordgo.RequestOption) (*discordgo.Role, error) {
		s.Created = append(s.Created, data)
		role := &discordgo.Role{ID: "new-" + data.Name, Name: data.Name}
		s.Roles = append(s.Roles, role)
		return role, nil
	}
	s.GuildMemberRoleAddFunc = func(guildID, userID, roleID string, options ...discordgo.RequestOption) error {
		s.Added = append(s.Added, roleID)
		return nil
	}
	s.GuildMemberRoleRemoveFunc = func(guildID, userID, roleID string, options ...discordgo.RequestOption) error {
		s.Removed = append(s.Removed, roleID)
		return nil
	}
	return s
}

func encounterWithRoles(name string, ids ...int) *config.EncounterConfig {
	return &config.EncounterConfig{
		IDs:        ids,
		Name:       name,
		Difficulty: config.DifficultySavage,
		Roles: []config.EncounterRole{
			{Name: name + " Cleared", Type: config.RoleTypeCleared, Color: "0xa3f8e3"},
			{Name: name + " Reclear", Type: config.RoleTypeRecleared},
			{Name: name + " Prog", Type: config.RoleTypeProg},
			{Name: name + " C4X", Type: config.RoleTypeC4X},
			{Name: name + " Color", Type: config.RoleTypeNameColor},
		},
	}
}

func member(roleIds ...string) *discordgo.Member {
	return &discordgo.Member{User: &discordgo.User{ID: "123456789"}, Roles: roleIds}
}

func TestSyncClearRoles_GrantsExistingClearedRoleAndRemovesProg(t *testing.T) {
	session := newRoleSession(
		&discordgo.Role{ID: "cleared", Name: "M5S Cleared"},
		&discordgo.Role{ID: "prog", Name: "M5S Prog"},
	)
	results := []encounterClearResult{{Encounter: encounterWithRoles("M5S"), Cleared: true}}

	changes := syncClearRoles(session, "guild", member("prog"), results)

	assert.Empty(t, session.Created)
	assert.Equal(t, []string{"cleared"}, session.Added)
	assert.Equal(t, []string{"prog"}, session.Removed)
	assert.Equal(t, roleChanges{Added: []string{"M5S Cleared"}, Removed: []string{"M5S Prog"}}, changes)
}

func TestSyncClearRoles_MatchesByNameNotColor(t *testing.T) {
	// Existing role has a different color than configured - it should still be used
	session := newRoleSession(&discordgo.Role{ID: "cleared", Name: "M5S Cleared", Color: 0x123456})
	results := []encounterClearResult{{Encounter: encounterWithRoles("M5S"), Cleared: true}}

	syncClearRoles(session, "guild", member(), results)

	assert.Empty(t, session.Created)
	assert.Equal(t, []string{"cleared"}, session.Added)
}

func TestSyncClearRoles_CreatesMissingClearedRoleWithColor(t *testing.T) {
	session := newRoleSession()
	results := []encounterClearResult{{Encounter: encounterWithRoles("M5S"), Cleared: true}}

	changes := syncClearRoles(session, "guild", member(), results)

	require.Len(t, session.Created, 1)
	assert.Equal(t, "M5S Cleared", session.Created[0].Name)
	require.NotNil(t, session.Created[0].Color)
	assert.Equal(t, 0xa3f8e3, *session.Created[0].Color)
	assert.Equal(t, []string{"new-M5S Cleared"}, session.Added)
	// Prog role doesn't exist, so there's nothing to remove or create
	assert.Empty(t, session.Removed)
	assert.Equal(t, []string{"M5S Cleared"}, changes.Added)
}

func TestSyncClearRoles_CreatesRoleWithoutColorIfInvalid(t *testing.T) {
	encounter := encounterWithRoles("M5S")
	encounter.Roles[0].Color = "not a color"
	session := newRoleSession()

	changes := syncClearRoles(session, "guild", member(), []encounterClearResult{{Encounter: encounter, Cleared: true}})

	require.Len(t, session.Created, 1)
	assert.Nil(t, session.Created[0].Color)
	assert.Equal(t, []string{"M5S Cleared"}, changes.Added)
}

func TestSyncClearRoles_AlreadyHasClearedRole(t *testing.T) {
	session := newRoleSession(
		&discordgo.Role{ID: "cleared", Name: "M5S Cleared"},
		&discordgo.Role{ID: "prog", Name: "M5S Prog"},
	)
	results := []encounterClearResult{{Encounter: encounterWithRoles("M5S"), Cleared: true}}

	changes := syncClearRoles(session, "guild", member("cleared"), results)

	assert.Empty(t, session.Added)
	assert.Empty(t, session.Removed)
	assert.Equal(t, roleChanges{}, changes)
}

func TestSyncClearRoles_RemovesClearedRoleWhenNotCleared(t *testing.T) {
	session := newRoleSession(
		&discordgo.Role{ID: "cleared", Name: "M5S Cleared"},
		&discordgo.Role{ID: "prog", Name: "M5S Prog"},
	)
	results := []encounterClearResult{{Encounter: encounterWithRoles("M5S"), Cleared: false}}

	changes := syncClearRoles(session, "guild", member("cleared", "prog"), results)

	assert.Empty(t, session.Created)
	assert.Empty(t, session.Added)
	// Prog role is left alone when not cleared
	assert.Equal(t, []string{"cleared"}, session.Removed)
	assert.Equal(t, roleChanges{Removed: []string{"M5S Cleared"}}, changes)
}

func TestSyncClearRoles_NotClearedAndNoRoleIsNoop(t *testing.T) {
	session := newRoleSession()
	results := []encounterClearResult{{Encounter: encounterWithRoles("M5S"), Cleared: false}}

	changes := syncClearRoles(session, "guild", member(), results)

	assert.Empty(t, session.Created)
	assert.Empty(t, session.Added)
	assert.Empty(t, session.Removed)
	assert.Equal(t, roleChanges{}, changes)
}

func TestSyncClearRoles_SkipsEncountersWithErrors(t *testing.T) {
	session := newRoleSession(&discordgo.Role{ID: "cleared", Name: "M5S Cleared"})
	results := []encounterClearResult{{Encounter: encounterWithRoles("M5S"), Err: errors.New("boom")}}

	changes := syncClearRoles(session, "guild", member("cleared"), results)

	assert.Empty(t, session.Removed)
	assert.Equal(t, roleChanges{}, changes)
}

func TestSyncClearRoles_EncounterWithoutRoles(t *testing.T) {
	session := newRoleSession()
	results := []encounterClearResult{{Encounter: &config.EncounterConfig{Name: "M5S"}, Cleared: true}}

	changes := syncClearRoles(session, "guild", member(), results)

	assert.Empty(t, session.Created)
	assert.Empty(t, session.Added)
	assert.Equal(t, roleChanges{}, changes)
}

func TestSyncClearRoles_GuildRolesError(t *testing.T) {
	session := newRoleSession()
	session.GuildRolesFunc = func(guildID string, options ...discordgo.RequestOption) ([]*discordgo.Role, error) {
		return nil, assert.AnError
	}
	results := []encounterClearResult{{Encounter: encounterWithRoles("M5S"), Cleared: true}}

	changes := syncClearRoles(session, "guild", member(), results)

	assert.ErrorIs(t, changes.Err, assert.AnError)
	assert.Empty(t, session.Added)
}

func TestSyncClearRoles_OperationFailures(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(s *roleSession)
		roles  []*discordgo.Role
		member *discordgo.Member
		result encounterClearResult
	}{
		{
			name: "create fails",
			setup: func(s *roleSession) {
				s.GuildRoleCreateFunc = func(string, *discordgo.RoleParams, ...discordgo.RequestOption) (*discordgo.Role, error) {
					return nil, assert.AnError
				}
			},
			member: member(),
			result: encounterClearResult{Encounter: encounterWithRoles("M5S"), Cleared: true},
		},
		{
			name: "create returns nil role",
			setup: func(s *roleSession) {
				s.GuildRoleCreateFunc = func(string, *discordgo.RoleParams, ...discordgo.RequestOption) (*discordgo.Role, error) {
					return nil, nil
				}
			},
			member: member(),
			result: encounterClearResult{Encounter: encounterWithRoles("M5S"), Cleared: true},
		},
		{
			name: "add fails",
			setup: func(s *roleSession) {
				s.GuildMemberRoleAddFunc = func(string, string, string, ...discordgo.RequestOption) error { return assert.AnError }
			},
			roles:  []*discordgo.Role{{ID: "cleared", Name: "M5S Cleared"}},
			member: member(),
			result: encounterClearResult{Encounter: encounterWithRoles("M5S"), Cleared: true},
		},
		{
			name: "remove fails",
			setup: func(s *roleSession) {
				s.GuildMemberRoleRemoveFunc = func(string, string, string, ...discordgo.RequestOption) error { return assert.AnError }
			},
			roles:  []*discordgo.Role{{ID: "cleared", Name: "M5S Cleared"}},
			member: member("cleared"),
			result: encounterClearResult{Encounter: encounterWithRoles("M5S"), Cleared: false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := newRoleSession(tt.roles...)
			tt.setup(session)

			changes := syncClearRoles(session, "guild", tt.member, []encounterClearResult{tt.result})

			assert.Equal(t, roleChanges{Failed: []string{"M5S Cleared"}}, changes)
		})
	}
}

func TestRoleChangesMessage(t *testing.T) {
	assert.Empty(t, roleChangesMessage(roleChanges{}))
	assert.Equal(t, "Could not update your roles. Please try again later.", roleChangesMessage(roleChanges{Err: assert.AnError}))
	assert.Equal(t, "__**Roles Added**__\n"+
		"⮕ A\n"+
		"⮕ B\n"+
		"\n__**Roles Removed**__\n"+
		"⮕ C\n"+
		"\n__**Could Not Update Roles**__\n"+
		"⮕ D\n"+
		"Please contact a moderator.",
		roleChangesMessage(roleChanges{Added: []string{"A", "B"}, Removed: []string{"C"}, Failed: []string{"D"}}))
	assert.Equal(t, "__**Roles Removed**__\n⮕ C", roleChangesMessage(roleChanges{Removed: []string{"C"}}))
}

func TestClearsCommand_Handler_SyncsRoles(t *testing.T) {
	cw := &Clearingway{
		Config: &config.BotConfig{Encounters: map[string]*config.EncounterConfig{
			"M5S": encounterWithRoles("M5S", 97),
			"M6S": encounterWithRoles("M6S", 98),
			"M7S": encounterWithRoles("M7S", 99),
		}},
		Lodestone: ownedLodestone(),
		FFLogs: fflogsReturning(map[int64]fflogs.EncounterClear{
			97: {Cleared: true},
			98: {Cleared: false},
			99: {Err: errors.New("boom")},
		}),
	}
	session := newRoleSession(
		&discordgo.Role{ID: "m5s-prog", Name: "M5S Prog"},
		&discordgo.Role{ID: "m6s-cleared", Name: "M6S Cleared"},
		&discordgo.Role{ID: "m7s-cleared", Name: "M7S Cleared"},
	)
	inter := characterInteraction("clears", "Alicja", "Tester", "Gilgamesh")
	inter.Member.Roles = []string{"m5s-prog", "m6s-cleared", "m7s-cleared"}

	err := cw.ClearsCommand().Handler(session, inter)

	assert.NoError(t, err)
	assert.Equal(t, []string{"new-M5S Cleared"}, session.Added)
	// M7S could not be checked, so its Cleared role is kept
	assert.ElementsMatch(t, []string{"m5s-prog", "m6s-cleared"}, session.Removed)
	assert.Equal(t, "Clears for `Alicja Tester (Gilgamesh)`:\n"+
		"\n__**Savage**__\n"+
		"⮕ M5S\n"+
		"\nCould not check: M7S. Please try again later.\n"+
		"\n"+messageSeparator+"\n\n"+
		"__**Roles Added**__\n"+
		"⮕ M5S Cleared\n"+
		"\n__**Roles Removed**__\n"+
		"⮕ M5S Prog\n"+
		"⮕ M6S Cleared", session.Content)
}

func TestClearsCommand_Handler_NotOwnedDoesNotTouchRoles(t *testing.T) {
	lodestoneMock := ownedLodestone()
	lodestoneMock.IsCharacterOwnedByDiscordUserFunc = nil // Defaults to not owned
	cw := &Clearingway{
		Config:    &config.BotConfig{Encounters: map[string]*config.EncounterConfig{"M5S": encounterWithRoles("M5S", 97)}},
		Lodestone: lodestoneMock,
		FFLogs:    clearedFFLogs(),
	}
	session := newRoleSession(&discordgo.Role{ID: "cleared", Name: "M5S Cleared"})
	inter := characterInteraction("clears", "Alicja", "Tester", "Gilgamesh")
	inter.Member.Roles = []string{"cleared"}

	err := cw.ClearsCommand().Handler(session, inter)

	assert.NoError(t, err)
	assert.Empty(t, session.Removed)
	assert.Empty(t, session.Added)
}

func TestClearsCommand_Handler_GuildOnly(t *testing.T) {
	tests := map[string]func(inter *discordgo.InteractionCreate){
		"no guild": func(inter *discordgo.InteractionCreate) { inter.GuildID = "" },
		"no member": func(inter *discordgo.InteractionCreate) {
			inter.Member = nil
			inter.User = &discordgo.User{ID: "123456789"}
		},
	}

	for name, modify := range tests {
		t.Run(name, func(t *testing.T) {
			cw := &Clearingway{Config: clearsTestConfig(), Lodestone: &MockLodestone{}, FFLogs: &MockFFLogs{}}
			session := NewRecordingSession()
			inter := characterInteraction("clears", "Alicja", "Tester", "Gilgamesh")
			modify(inter)

			err := cw.ClearsCommand().Handler(session, inter)

			assert.NoError(t, err)
			assert.Equal(t, []discordgo.InteractionResponseType{discordgo.InteractionResponseChannelMessageWithSource}, session.ResponseTypes)
			assert.Equal(t, []discordgo.MessageFlags{discordgo.MessageFlagsEphemeral}, session.ResponseFlags)
			assert.Equal(t, "This command can only be used in a server.", session.Content)
		})
	}
}

func TestEnsureGuildRoles_CreatesOnlyMissingRoles(t *testing.T) {
	cfg := &config.BotConfig{Encounters: map[string]*config.EncounterConfig{
		"M10S": encounterWithRoles("M10S"),
		"M9S":  encounterWithRoles("M9S"),
	}}
	// Existing roles are matched by name regardless of color
	session := newRoleSession(
		&discordgo.Role{ID: "1", Name: "M9S Cleared", Color: 0x123456},
		&discordgo.Role{ID: "2", Name: "M10S Prog"},
	)

	created, err := ensureGuildRoles(session, "guild", cfg)

	assert.NoError(t, err)
	assert.Equal(t, []string{
		"M10S Cleared", "M10S Reclear", "M10S C4X", "M10S Color",
		"M9S Reclear", "M9S Prog", "M9S C4X", "M9S Color",
	}, created)
	require.Len(t, session.Created, 8)
	require.NotNil(t, session.Created[0].Color)
	assert.Equal(t, 0xa3f8e3, *session.Created[0].Color)
	assert.Empty(t, session.Added)
}

func TestEnsureGuildRoles_AllRolesExist(t *testing.T) {
	cfg := &config.BotConfig{Encounters: map[string]*config.EncounterConfig{"M9S": encounterWithRoles("M9S")}}
	var roles []*discordgo.Role
	for _, role := range cfg.Encounters["M9S"].Roles {
		roles = append(roles, &discordgo.Role{ID: role.Name, Name: role.Name})
	}
	session := newRoleSession(roles...)

	created, err := ensureGuildRoles(session, "guild", cfg)

	assert.NoError(t, err)
	assert.Empty(t, created)
	assert.Empty(t, session.Created)
}

func TestEnsureGuildRoles_SharedRoleCreatedOnce(t *testing.T) {
	shared := config.EncounterRole{Name: "Shared Color", Type: config.RoleTypeNameColor}
	cfg := &config.BotConfig{Encounters: map[string]*config.EncounterConfig{
		"A": {Name: "A", Roles: []config.EncounterRole{shared}},
		"B": {Name: "B", Roles: []config.EncounterRole{shared}},
	}}
	session := newRoleSession()

	created, err := ensureGuildRoles(session, "guild", cfg)

	assert.NoError(t, err)
	assert.Equal(t, []string{"Shared Color"}, created)
}

func TestEnsureGuildRoles_NilConfig(t *testing.T) {
	session := newRoleSession()
	session.GuildRolesFunc = func(string, ...discordgo.RequestOption) ([]*discordgo.Role, error) {
		t.Fatal("guild roles should not be fetched without a config")
		return nil, nil
	}

	created, err := ensureGuildRoles(session, "guild", nil)

	assert.NoError(t, err)
	assert.Empty(t, created)
}

func TestEnsureGuildRoles_GuildRolesError(t *testing.T) {
	session := newRoleSession()
	session.GuildRolesFunc = func(string, ...discordgo.RequestOption) ([]*discordgo.Role, error) {
		return nil, assert.AnError
	}

	_, err := ensureGuildRoles(session, "guild", &config.BotConfig{Encounters: map[string]*config.EncounterConfig{"M9S": encounterWithRoles("M9S")}})

	assert.ErrorIs(t, err, assert.AnError)
	assert.Empty(t, session.Created)
}

func TestEnsureGuildRoles_ContinuesAfterCreateError(t *testing.T) {
	cfg := &config.BotConfig{Encounters: map[string]*config.EncounterConfig{"M9S": encounterWithRoles("M9S")}}
	session := newRoleSession()
	create := session.GuildRoleCreateFunc
	session.GuildRoleCreateFunc = func(guildID string, data *discordgo.RoleParams, options ...discordgo.RequestOption) (*discordgo.Role, error) {
		if data.Name == "M9S Prog" {
			return nil, assert.AnError
		}
		return create(guildID, data, options...)
	}

	created, err := ensureGuildRoles(session, "guild", cfg)

	assert.ErrorIs(t, err, assert.AnError)
	assert.ErrorContains(t, err, "M9S Prog")
	assert.Equal(t, []string{"M9S Cleared", "M9S Reclear", "M9S C4X", "M9S Color"}, created)
}

// captureLogs - Redirects the standard logger to a buffer for the duration of the test
func captureLogs(t *testing.T) *bytes.Buffer {
	var buf bytes.Buffer
	flags, output := log.Flags(), log.Writer()
	log.SetFlags(0)
	log.SetOutput(&buf)
	t.Cleanup(func() {
		log.SetFlags(flags)
		log.SetOutput(output)
	})
	return &buf
}

func TestEnsureGuildRoles_LogsExistingCreatedAndIDs(t *testing.T) {
	shared := config.EncounterRole{Name: "Shared Color", Type: config.RoleTypeNameColor}
	cfg := &config.BotConfig{Encounters: map[string]*config.EncounterConfig{
		"A": {Name: "A", Roles: []config.EncounterRole{
			{Name: "A Cleared", Type: config.RoleTypeCleared},
			{Name: "A Prog", Type: config.RoleTypeProg},
			shared,
		}},
		"B": {Name: "B", Roles: []config.EncounterRole{shared}},
	}}
	session := newRoleSession(
		&discordgo.Role{ID: "111", Name: "A Cleared"},
		&discordgo.Role{ID: "222", Name: "A Cleared"}, // Duplicate name - first match is used
		&discordgo.Role{ID: "333", Name: "Shared Color"},
	)
	create := session.GuildRoleCreateFunc
	session.GuildRoleCreateFunc = func(guildID string, data *discordgo.RoleParams, options ...discordgo.RequestOption) (*discordgo.Role, error) {
		role, err := create(guildID, data, options...)
		role.ID = "444"
		return role, err
	}
	logs := captureLogs(t)

	_, err := ensureGuildRoles(session, "guild", cfg)

	assert.NoError(t, err)
	assert.Equal(t, "Checking configured roles in guild guild\n"+
		"Role \"A Cleared\" exists in guild guild (ID 111)\n"+
		"Role \"A Prog\" created in guild guild (ID 444)\n"+
		"Role \"Shared Color\" exists in guild guild (ID 333)\n"+
		"Finished checking roles in guild guild: 2 existing, 1 created, 0 failed\n", logs.String())
}

func TestEnsureGuildRoles_LogsFailureCount(t *testing.T) {
	cfg := &config.BotConfig{Encounters: map[string]*config.EncounterConfig{"M9S": encounterWithRoles("M9S")}}
	session := newRoleSession()
	session.GuildRoleCreateFunc = func(string, *discordgo.RoleParams, ...discordgo.RequestOption) (*discordgo.Role, error) {
		return nil, assert.AnError
	}
	logs := captureLogs(t)

	_, err := ensureGuildRoles(session, "guild", cfg)

	assert.Error(t, err)
	assert.Contains(t, logs.String(), "Finished checking roles in guild guild: 0 existing, 0 created, 5 failed\n")
}

func TestSyncClearRoles_LogsRecreatedRoleID(t *testing.T) {
	session := newRoleSession()
	logs := captureLogs(t)

	syncClearRoles(session, "guild", member(), []encounterClearResult{{Encounter: encounterWithRoles("M9S"), Cleared: true}})

	assert.Contains(t, logs.String(), "Role \"M9S Cleared\" recreated in guild guild (ID new-M9S Cleared)\n")
}
