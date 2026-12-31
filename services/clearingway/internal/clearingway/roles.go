package clearingway

import (
	"clearingway/internal/clearingway/config"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
	mapset "github.com/deckarep/golang-set/v2"
)

// roleChanges - Summary of the role updates applied to a member
type roleChanges struct {
	Added   []string
	Removed []string
	Failed  []string
	// Err is set if roles could not be synced at all (e.g. the guild's roles could not be fetched)
	Err error
}

// roleSyncer - Applies role updates for a single guild member, tracking the guild's roles and the member's current roles
type roleSyncer struct {
	session     Session
	guildID     string
	userID      string
	guildRoles  map[string]*discordgo.Role // Keyed by role name
	memberRoles mapset.Set[string]         // Role IDs
	changes     roleChanges
}

// syncClearRoles - Grants the Cleared role (and removes the Prog role) for each cleared encounter, and removes the Cleared
// role for each encounter FFLogs reports as not cleared. Encounters that could not be checked are left untouched.
func syncClearRoles(session Session, guildID string, member *discordgo.Member, results []encounterClearResult) roleChanges {
	guildRoles, err := session.GuildRoles(guildID)
	if err != nil {
		log.Printf("Error fetching roles for guild %s: %v", guildID, err)
		return roleChanges{Err: err}
	}

	syncer := &roleSyncer{
		session:     session,
		guildID:     guildID,
		userID:      member.User.ID,
		guildRoles:  make(map[string]*discordgo.Role, len(guildRoles)),
		memberRoles: mapset.NewThreadUnsafeSet(member.Roles...),
	}
	for _, role := range guildRoles {
		// Role names are not unique in Discord; use the first match
		if _, exists := syncer.guildRoles[role.Name]; !exists {
			syncer.guildRoles[role.Name] = role
		}
	}

	for _, result := range results {
		if result.Err != nil {
			continue
		}
		clearedRole := result.Encounter.RoleByType(config.RoleTypeCleared)
		if result.Cleared {
			syncer.add(clearedRole)
			syncer.remove(result.Encounter.RoleByType(config.RoleTypeProg))
		} else {
			// The clear may have been invalidated on FFLogs
			syncer.remove(clearedRole)
		}
	}

	return syncer.changes
}

// add - Gives the member the role, creating it in the guild if it does not exist
func (rs *roleSyncer) add(role *config.EncounterRole) {
	if role == nil {
		return
	}

	guildRole, ok := rs.guildRoles[role.Name]
	if ok && rs.memberRoles.Contains(guildRole.ID) {
		return
	}
	if !ok {
		// Fallback for roles deleted since startup
		var err error
		guildRole, err = createGuildRole(rs.session, rs.guildID, role)
		if err != nil {
			log.Printf("Error creating role %q in guild %s: %v", role.Name, rs.guildID, err)
			rs.changes.Failed = append(rs.changes.Failed, role.Name)
			return
		}
		log.Printf("Role %q recreated in guild %s (ID %s)", role.Name, rs.guildID, guildRole.ID)
		rs.guildRoles[role.Name] = guildRole
	}

	if err := rs.session.GuildMemberRoleAdd(rs.guildID, rs.userID, guildRole.ID); err != nil {
		log.Printf("Error adding role %q to user %s: %v", role.Name, rs.userID, err)
		rs.changes.Failed = append(rs.changes.Failed, role.Name)
		return
	}
	rs.memberRoles.Add(guildRole.ID)
	rs.changes.Added = append(rs.changes.Added, role.Name)
}

// remove - Removes the role from the member if they have it
func (rs *roleSyncer) remove(role *config.EncounterRole) {
	if role == nil {
		return
	}

	guildRole, ok := rs.guildRoles[role.Name]
	if !ok || !rs.memberRoles.Contains(guildRole.ID) {
		return
	}

	if err := rs.session.GuildMemberRoleRemove(rs.guildID, rs.userID, guildRole.ID); err != nil {
		log.Printf("Error removing role %q from user %s: %v", role.Name, rs.userID, err)
		rs.changes.Failed = append(rs.changes.Failed, role.Name)
		return
	}
	rs.memberRoles.Remove(guildRole.ID)
	rs.changes.Removed = append(rs.changes.Removed, role.Name)
}

// createGuildRole - Creates the role in the guild using the configured color, if valid
func createGuildRole(session Session, guildID string, role *config.EncounterRole) (*discordgo.Role, error) {
	params := &discordgo.RoleParams{Name: role.Name}
	if role.Color != "" {
		color, err := role.ColorValue()
		if err != nil {
			log.Printf("Creating role without color: %v", err)
		} else {
			params.Color = &color
		}
	}

	created, err := session.GuildRoleCreate(guildID, params)
	if err != nil {
		return nil, err
	}
	if created == nil {
		return nil, fmt.Errorf("discord returned no role")
	}
	return created, nil
}

// ensureGuildRoles - Creates every configured encounter role that does not already exist in the guild, matching by name.
// Logs each role as it is checked, along with its ID. Returns the names of the roles created and an error joining any failures.
func ensureGuildRoles(session Session, guildID string, cfg *config.BotConfig) ([]string, error) {
	if cfg == nil {
		return nil, nil
	}

	guildRoles, err := session.GuildRoles(guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch roles for guild %s: %w", guildID, err)
	}
	// Role IDs keyed by name. Role names are not unique in Discord; use the first match.
	existing := make(map[string]string, len(guildRoles))
	for _, role := range guildRoles {
		if _, ok := existing[role.Name]; !ok {
			existing[role.Name] = role.ID
		}
	}

	// Sort so roles are checked and created in a consistent order
	encounters := make([]*config.EncounterConfig, 0, len(cfg.GetEncounters()))
	for _, encounter := range cfg.GetEncounters() {
		encounters = append(encounters, encounter)
	}
	sortEncounters(encounters)

	log.Printf("Checking configured roles in guild %s", guildID)
	// Track checked names so roles shared between encounters are only checked/created once
	checked := mapset.NewThreadUnsafeSet[string]()
	var created []string
	var errs []error
	existingCount := 0
	for _, encounter := range encounters {
		for i := range encounter.Roles {
			role := &encounter.Roles[i]
			if !checked.Add(role.Name) {
				continue
			}
			if id, ok := existing[role.Name]; ok {
				log.Printf("Role %q exists in guild %s (ID %s)", role.Name, guildID, id)
				existingCount++
				continue
			}
			guildRole, err := createGuildRole(session, guildID, role)
			if err != nil {
				errs = append(errs, fmt.Errorf("failed to create role %q in guild %s: %w", role.Name, guildID, err))
				continue
			}
			log.Printf("Role %q created in guild %s (ID %s)", role.Name, guildID, guildRole.ID)
			created = append(created, role.Name)
		}
	}

	log.Printf("Finished checking roles in guild %s: %d existing, %d created, %d failed", guildID, existingCount, len(created), len(errs))
	return created, errors.Join(errs...)
}

// roleChangesMessage - Builds a message listing role changes under headings, formatted like the clears list,
// or an empty string if there were none
func roleChangesMessage(changes roleChanges) string {
	if changes.Err != nil {
		return "Could not update your roles. Please try again later."
	}

	var sections []string
	addSection := func(heading string, roles []string, footer string) {
		if len(roles) == 0 {
			return
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "__**%s**__\n", heading)
		for _, role := range roles {
			fmt.Fprintf(&sb, "⮕ %s\n", role)
		}
		sb.WriteString(footer)
		sections = append(sections, strings.TrimRight(sb.String(), "\n"))
	}
	addSection("Roles Added", changes.Added, "")
	addSection("Roles Removed", changes.Removed, "")
	addSection("Could Not Update Roles", changes.Failed, "Please contact a moderator.")

	return strings.Join(sections, "\n\n")
}
