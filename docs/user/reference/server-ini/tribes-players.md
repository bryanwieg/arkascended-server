# Tribes & players

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AutoCreateTribes` [†](#note-gus-autocreatetribes) | ✔ | bool = False |  | switch | On: auto create tribes | Off |
| `EnableAFKKickPlayerCountPercent` | ✗ | float = 0 |  | ↑ player-count threshold for AFK kicks | AFK kicks start only when the server is fuller | AFK kicks start at lower population |
| `EnableDeathTeamSpectator` [†](#note-gus-enabledeathteamspectator) | ✔ | bool = False |  | switch | Death team spectator on | Death team spectator off |
| `bFilterCharacterNames` [†](#note-gus-bfiltercharacternames) | ✔ | bool = False |  | switch | On: filter character names | Off |
| `bFilterTribeNames` [†](#note-gus-bfiltertribenames) | ✔ | bool = False |  | switch | On: filter tribe names | Off |
| `ImplantSuicideCD` | ✔ lim | float = 28800 | yes | ↑ implant suicide cooldown | Longer | Shorter |
| `KickIdlePlayersPeriod` | ✔ lim | float = 3600 | yes | ↑ idle time before kick | Idle players kicked later | Kicked sooner |
| `PreventTribeAlliances` | ✗ | bool = False |  | switch | Tribe alliances blocked | Tribe alliances allowed |
| `TribeNameChangeCooldown` | ✔ lim | float = 15 | yes | ↑ tribe name change cooldown | Longer | Shorter |
| `UseExclusiveList` [†](#note-gus-useexclusivelist) | ✔ | bool = False |  | switch | Use exclusive list | Don't use exclusive list |

Notes:

- <a id="note-gus-autocreatetribes"></a>`AutoCreateTribes`: When on, players are put into an automatically created tribe.
- <a id="note-gus-enabledeathteamspectator"></a>`EnableDeathTeamSpectator`: When on, dead players can spectate their team.
- <a id="note-gus-bfiltercharacternames"></a>`bFilterCharacterNames`: When on, survivor names are filtered for bad words.
- <a id="note-gus-bfiltertribenames"></a>`bFilterTribeNames`: When on, tribe names are filtered for bad words.
- <a id="note-gus-useexclusivelist"></a>`UseExclusiveList`: When on, only players on the exclusive list may join.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowDisablingSpectator` [†](#note-game-ballowdisablingspectator) | ✔ | bool = True | switch | Disabling spectator allowed | Disabling spectator not allowed |
| `bDisableNonTribePinAccess` [†](#note-game-bdisablenontribepinaccess) | ✔ | bool = False | switch | Non tribe pin access off | Non tribe pin access on |
| `bFreezeTribes` | ✗ | bool = False | switch | On: freeze tribes | Off |
| `MaxAlliancesPerTribe` | ✔ lim | int = 0 | ↑ max alliances per tribe | Higher limit | Lower limit |
| `MaxNumberOfPlayersInTribe` [†](#note-game-maxnumberofplayersintribe) | ✔ | int = 0 | ↑ max number of players in tribe | Higher limit | Lower limit |
| `MaxTribeLogs` | ✔ lim | int = 400 | ↑ max tribe logs | Higher limit | Lower limit |
| `MaxTribesPerAlliance` | ✔ lim | int = 0 | ↑ max tribes per alliance | Higher limit | Lower limit |
| `bSaveFormerTribeOwnerLog` [†](#note-game-bsaveformertribeownerlog) | ✔ | bool = True | switch | On: save former tribe owner log | Off |
| `TimePeriodToHideDisconnectedPlayers` [†](#note-game-timeperiodtohidedisconnectedplayers) | ✔ | float = 0 | ↑ time before hiding | Logged-out bodies stay visible longer | Hidden sooner; 0 = never hidden |
| `TribeSlotReuseCooldown` | ✔ lim | float = 0 | ↑ tribe slot reuse cooldown | Longer | Shorter |
| `TribeTowerBonusMultiplier` [†](#note-game-tribetowerbonusmultiplier) | ✔ | float = 1 | ↑ tribe tower bonus | More / higher | Less / lower |

Notes:

- <a id="note-game-ballowdisablingspectator"></a>`bAllowDisablingSpectator`: When on, players may disable spectator mode.
- <a id="note-game-bdisablenontribepinaccess"></a>`bDisableNonTribePinAccess`: When on, PIN codes can't be used by players outside the tribe.
- <a id="note-game-maxnumberofplayersintribe"></a>`MaxNumberOfPlayersInTribe`: Compared against tribe member count.
- <a id="note-game-bsaveformertribeownerlog"></a>`bSaveFormerTribeOwnerLog`: When on, the former tribe's log is kept for the new owner.
- <a id="note-game-timeperiodtohidedisconnectedplayers"></a>`TimePeriodToHideDisconnectedPlayers`: If > 0, a disconnected player's body is hidden after this many seconds.
- <a id="note-game-tribetowerbonusmultiplier"></a>`TribeTowerBonusMultiplier`: Tribe tower bonus × this.
