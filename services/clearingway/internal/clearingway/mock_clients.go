package clearingway

import (
	"clearingway/internal/fflogs"
	"context"
	"fmt"
)

type MockFFLogs struct {
	CheckCharacterClearsFunc func(ctx context.Context, lodestoneId int64, encounters []fflogs.Encounter) (map[fflogs.Encounter]fflogs.EncounterClear, error)
}

func (m *MockFFLogs) CheckCharacterClears(ctx context.Context, lodestoneId int64, encounters []fflogs.Encounter) (map[fflogs.Encounter]fflogs.EncounterClear, error) {
	if m.CheckCharacterClearsFunc != nil {
		return m.CheckCharacterClearsFunc(ctx, lodestoneId, encounters)
	}
	return map[fflogs.Encounter]fflogs.EncounterClear{}, nil
}

type MockLodestone struct {
	SearchCharacterLodestoneIDFunc    func(ctx context.Context, name, world string) (int64, error)
	IsCharacterOwnedByDiscordUserFunc func(ctx context.Context, lodestoneId int64, discordId string) (bool, error)
}

func (m *MockLodestone) SearchCharacterLodestoneID(ctx context.Context, name, world string) (int64, error) {
	if m.SearchCharacterLodestoneIDFunc != nil {
		return m.SearchCharacterLodestoneIDFunc(ctx, name, world)
	}
	return 0, nil
}

func (m *MockLodestone) IsCharacterOwnedByDiscordUser(ctx context.Context, lodestoneId int64, discordId string) (bool, error) {
	if m.IsCharacterOwnedByDiscordUserFunc != nil {
		return m.IsCharacterOwnedByDiscordUserFunc(ctx, lodestoneId, discordId)
	}
	return false, nil
}

func (m *MockLodestone) CharacterURL(lodestoneId int64) string {
	return fmt.Sprintf("https://lodestone.test/character/%d/", lodestoneId)
}

func (m *MockLodestone) ProfileSettingsURL() string {
	return "https://lodestone.test/my/setting/profile/"
}

var _ FFLogsInterface = (*MockFFLogs)(nil)
var _ LodestoneInterface = (*MockLodestone)(nil)
