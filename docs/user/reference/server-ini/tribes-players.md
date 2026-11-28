# Tribes & players

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AutoCreateTribes` † | ✔ | bool = False |  | switch | On: auto create tribes | Off |
| `EnableAFKKickPlayerCountPercent` | ✗ | float = 0 |  | ↑ player-count threshold for AFK kicks | AFK kicks start only when the server is fuller | AFK kicks start at lower population |
| `EnableDeathTeamSpectator` † | ✔ | bool = False |  | switch | Death team spectator on | Death team spectator off |
| `bFilterCharacterNames` † | ✔ | bool = False |  | switch | On: filter character names | Off |
| `bFilterTribeNames` † | ✔ | bool = False |  | switch | On: filter tribe names | Off |
| `ImplantSuicideCD` | ✔ lim | float = 28800 | yes | ↑ implant suicide cooldown | Longer | Shorter |
| `KickIdlePlayersPeriod` | ✔ lim | float = 3600 | yes | ↑ idle time before kick | Idle players kicked later | Kicked sooner |
| `PreventTribeAlliances` | ✗ | bool = False |  | switch | Tribe alliances blocked | Tribe alliances allowed |
| `TribeNameChangeCooldown` | ✔ lim | float = 15 | yes | ↑ tribe name change cooldown | Longer | Shorter |
| `UseExclusiveList` † | ✔ | bool = False |  | switch | Use exclusive list | Don't use exclusive list |

Notes:

- `AutoCreateTribes`: When on, players are put into an automatically created tribe.
- `EnableDeathTeamSpectator`: When on, dead players can spectate their team.
- `bFilterCharacterNames`: When on, survivor names are filtered for bad words.
- `bFilterTribeNames`: When on, tribe names are filtered for bad words.
- `UseExclusiveList`: When on, only players on the exclusive list may join.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowDisablingSpectator` † | ✔ | bool = True | switch | Disabling spectator allowed | Disabling spectator not allowed |
| `bDisableNonTribePinAccess` † | ✔ | bool = False | switch | Non tribe pin access off | Non tribe pin access on |
| `bFreezeTribes` | ✗ | bool = False | switch | On: freeze tribes | Off |
| `MaxAlliancesPerTribe` | ✔ lim | int = 0 | ↑ max alliances per tribe | Higher limit | Lower limit |
| `MaxNumberOfPlayersInTribe` † | ✔ | int = 0 | ↑ max number of players in tribe | Higher limit | Lower limit |
| `MaxTribeLogs` | ✔ lim | int = 400 | ↑ max tribe logs | Higher limit | Lower limit |
| `MaxTribesPerAlliance` | ✔ lim | int = 0 | ↑ max tribes per alliance | Higher limit | Lower limit |
| `bSaveFormerTribeOwnerLog` † | ✔ | bool = True | switch | On: save former tribe owner log | Off |
| `TimePeriodToHideDisconnectedPlayers` † | ✔ | float = 0 | ↑ time before hiding | Logged-out bodies stay visible longer | Hidden sooner; 0 = never hidden |
| `TribeSlotReuseCooldown` | ✔ lim | float = 0 | ↑ tribe slot reuse cooldown | Longer | Shorter |
| `TribeTowerBonusMultiplier` † | ✔ | float = 1 | ↑ tribe tower bonus | More / higher | Less / lower |

Notes:

- `bAllowDisablingSpectator`: When on, players may disable spectator mode.
- `bDisableNonTribePinAccess`: When on, PIN codes can't be used by players outside the tribe.
- `MaxNumberOfPlayersInTribe`: Compared against tribe member count.
- `bSaveFormerTribeOwnerLog`: When on, the former tribe's log is kept for the new owner.
- `TimePeriodToHideDisconnectedPlayers`: If > 0, a disconnected player's body is hidden after this many seconds.
- `TribeTowerBonusMultiplier`: Tribe tower bonus × this.
