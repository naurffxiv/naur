package ffxiv

type Role int

const (
	DPS Role = iota
	Healer
	Tank
	Empty
)

type Roles struct {
	Roles []Role
}

// roleEmojis maps each combination of open roles to its emoji. Keys are
// order-independent: see key.
var roleEmojis = map[[3]bool]string{
	key(DPS):               "<:dps:1576489167662223420>",
	key(Healer):            "<:healer:1576489171512463430>",
	key(Tank):              "<:tank:1576489187719258183>",
	key(DPS, Healer):       "<:healerdps:1576489173408423936>",
	key(DPS, Tank):         "<:tankdps:1576489189594243135>",
	key(Healer, Tank):      "<:tankhealer:1576489191645388840>",
	key(DPS, Healer, Tank): "<:tankhealerdps:1576489193948061887>",
}

// key records which of DPS, Healer and Tank are present. Empty is ignored.
func key(roles ...Role) [3]bool {
	var k [3]bool
	for _, r := range roles {
		if r >= DPS && r <= Tank {
			k[r] = true
		}
	}
	return k
}

func (rs Roles) Emoji() string {
	if emoji, ok := roleEmojis[key(rs.Roles...)]; ok {
		return emoji
	}
	return "<:AnyRole:1576489113069031534>"
}
