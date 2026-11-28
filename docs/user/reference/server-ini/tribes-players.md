# Tribes & players

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`AutoCreateTribes`](#autocreatetribes) | bool = False | On: auto create tribes |
| [`EnableAFKKickPlayerCountPercent`](#enableafkkickplayercountpercent) | float = 0 | ↑ player-count threshold for AFK kicks |
| [`EnableDeathTeamSpectator`](#enabledeathteamspectator) | bool = False | Death team spectator on |
| [`bFilterCharacterNames`](#bfiltercharacternames) | bool = False | On: filter character names |
| [`bFilterTribeNames`](#bfiltertribenames) | bool = False | On: filter tribe names |
| [`ImplantSuicideCD`](#implantsuicidecd) | float = 28800 | ↑ implant suicide cooldown |
| [`KickIdlePlayersPeriod`](#kickidleplayersperiod) | float = 3600 | ↑ idle time before kick |
| [`PreventTribeAlliances`](#preventtribealliances) | bool = False | Tribe alliances blocked |
| [`TribeNameChangeCooldown`](#tribenamechangecooldown) | float = 15 | ↑ tribe name change cooldown |
| [`UseExclusiveList`](#useexclusivelist) | bool = False | Use exclusive list |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bAllowDisablingSpectator`](#ballowdisablingspectator) | bool = True | Disabling spectator allowed |
| [`bDisableNonTribePinAccess`](#bdisablenontribepinaccess) | bool = False | Non tribe pin access off |
| [`bFreezeTribes`](#bfreezetribes) | bool = False | On: freeze tribes |
| [`MaxAlliancesPerTribe`](#maxalliancespertribe) | int = 0 | ↑ max alliances per tribe |
| [`MaxNumberOfPlayersInTribe`](#maxnumberofplayersintribe) | int = 0 | ↑ max number of players in tribe |
| [`MaxTribeLogs`](#maxtribelogs) | int = 400 | ↑ max tribe logs |
| [`MaxTribesPerAlliance`](#maxtribesperalliance) | int = 0 | ↑ max tribes per alliance |
| [`bSaveFormerTribeOwnerLog`](#bsaveformertribeownerlog) | bool = True | On: save former tribe owner log |
| [`TimePeriodToHideDisconnectedPlayers`](#timeperiodtohidedisconnectedplayers) | float = 0 | ↑ time before hiding |
| [`TribeSlotReuseCooldown`](#tribeslotreusecooldown) | float = 0 | ↑ tribe slot reuse cooldown |
| [`TribeTowerBonusMultiplier`](#tribetowerbonusmultiplier) | float = 1 | ↑ tribe tower bonus |

## Key details

### `AutoCreateTribes`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: auto create tribes
- False: Off
- Note: When on, players are put into an automatically created tribe.

### `EnableAFKKickPlayerCountPercent`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✗
- Raising changes: ↑ player-count threshold for AFK kicks
- Raised: AFK kicks start only when the server is fuller
- Lowered: AFK kicks start at lower population

### `EnableDeathTeamSpectator`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Death team spectator on
- False: Death team spectator off
- Note: When on, dead players can spectate their team.

### `bFilterCharacterNames`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: filter character names
- False: Off
- Note: When on, survivor names are filtered for bad words.

### `bFilterTribeNames`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: filter tribe names
- False: Off
- Note: When on, tribe names are filtered for bad words.

### `ImplantSuicideCD`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 28800 (written by ARK)
- Confirmed: ✔ lim
- Raising changes: ↑ implant suicide cooldown
- Raised: Longer
- Lowered: Shorter

### `KickIdlePlayersPeriod`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 3600 (written by ARK)
- Confirmed: ✔ lim
- Raising changes: ↑ idle time before kick
- Raised: Idle players kicked later
- Lowered: Kicked sooner

### `PreventTribeAlliances`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Tribe alliances blocked
- False: Tribe alliances allowed

### `TribeNameChangeCooldown`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 15 (written by ARK)
- Confirmed: ✔ lim
- Raising changes: ↑ tribe name change cooldown
- Raised: Longer
- Lowered: Shorter

### `UseExclusiveList`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Use exclusive list
- False: Don't use exclusive list
- Note: When on, only players on the exclusive list may join.

### `bAllowDisablingSpectator`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Disabling spectator allowed
- False: Disabling spectator not allowed
- Note: When on, players may disable spectator mode.

### `bDisableNonTribePinAccess`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Non tribe pin access off
- False: Non tribe pin access on
- Note: When on, PIN codes can't be used by players outside the tribe.

### `bFreezeTribes`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: freeze tribes
- False: Off

### `MaxAlliancesPerTribe`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✔ lim
- Raising changes: ↑ max alliances per tribe
- Raised: Higher limit
- Lowered: Lower limit

### `MaxNumberOfPlayersInTribe`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✔
- Raising changes: ↑ max number of players in tribe
- Raised: Higher limit
- Lowered: Lower limit
- Note: Compared against tribe member count.

### `MaxTribeLogs`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 400
- Confirmed: ✔ lim
- Raising changes: ↑ max tribe logs
- Raised: Higher limit
- Lowered: Lower limit

### `MaxTribesPerAlliance`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✔ lim
- Raising changes: ↑ max tribes per alliance
- Raised: Higher limit
- Lowered: Lower limit

### `bSaveFormerTribeOwnerLog`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: On: save former tribe owner log
- False: Off
- Note: When on, the former tribe's log is kept for the new owner.

### `TimePeriodToHideDisconnectedPlayers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ time before hiding
- Raised: Logged-out bodies stay visible longer
- Lowered: Hidden sooner; 0 = never hidden
- Note: If > 0, a disconnected player's body is hidden after this many seconds.

### `TribeSlotReuseCooldown`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔ lim
- Raising changes: ↑ tribe slot reuse cooldown
- Raised: Longer
- Lowered: Shorter

### `TribeTowerBonusMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ tribe tower bonus
- Raised: More / higher
- Lowered: Less / lower
- Note: Tribe tower bonus × this.
