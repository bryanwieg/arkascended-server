# Missions, outposts & hexagons

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`EnforceMilestoneTaskOrder`](#enforcemilestonetaskorder) | bool = False | On: enforce milestone task order |
| [`MaxHexagonsPerCharacter`](#maxhexagonspercharacter) | int = 2000000000 | ↑ max hexagons per character |
| [`MaxHexagonsToAward`](#maxhexagonstoaward) | int = -1 | ↑ max hexagons to award |
| [`OfficialDisableGenesisMissions`](#officialdisablegenesismissions) | bool = False | On: official disable genesis missions |
| [`OutpostSigilRewardMultiplier`](#outpostsigilrewardmultiplier) | float = 1 | ↑ outpost sigil reward |
| [`OverrideSecondsUntilBuriedTreasureAutoReveals`](#overridesecondsuntilburiedtreasureautoreveals) | int = 1209600 | ↑ override seconds until buried treasure auto reveals |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`BaseHexagonRewardMultiplier`](#basehexagonrewardmultiplier) | float = 1 | ↑ base hexagon reward |
| [`bDisableGenesisMissions`](#bdisablegenesismissions) | bool = False | Genesis missions off |
| [`bDisableHexagonStore`](#bdisablehexagonstore) | bool = False | Hexagon store off |
| [`bDontEnforceMilestoneTaskOrder`](#bdontenforcemilestonetaskorder) | bool = False | Don't enforce milestone task order |
| [`HexagonCostMultiplier`](#hexagoncostmultiplier) | float = 1 | ↑ cost |
| [`HexagonRewardMultiplier`](#hexagonrewardmultiplier) | float = 1 | ↑ hexagon reward |
| [`bHexStoreAllowOnlyEngramTradeOption`](#bhexstoreallowonlyengramtradeoption) | bool = False | On: hex store allow only engram trade option |
| [`MaxActiveCityOutposts`](#maxactivecityoutposts) | int = 8 | ↑ max active city outposts |
| [`MaxActiveCityOutpostsSP`](#maxactivecityoutpostssp) | int = 8 | ↑ max active city outposts SP |
| [`MaxActiveGenesisLandOutposts`](#maxactivegenesislandoutposts) | int = 25 | ↑ max active genesis land outposts |
| [`MaxActiveOutposts`](#maxactiveoutposts) | int = 14 | ↑ max active outposts |
| [`MaxActiveOutpostsSP`](#maxactiveoutpostssp) | int = 14 | ↑ max active outposts SP |
| [`MaxHexagonsPerCharacter`](#maxhexagonspercharacter-gameini) (also GUS) | int = 2000000000 | ↑ max hexagons per character |
| [`MaxHexagonsToAward`](#maxhexagonstoaward-gameini) (also GUS) | int = -1 | ↑ max hexagons to award |
| [`bOutpostsNoInitialDinosSP`](#boutpostsnoinitialdinossp) | bool = False | On: outposts no initial dinos SP |

## Key details

### `EnforceMilestoneTaskOrder`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: enforce milestone task order
- False: Off

### `MaxHexagonsPerCharacter`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 2000000000
- Confirmed: ✔
- Raising changes: ↑ max hexagons per character
- Raised: Higher limit
- Lowered: Lower limit
- Note: Negative = no cap; otherwise hexagon balance is clamped to this.

### `MaxHexagonsToAward`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = -1
- Confirmed: ✔
- Raising changes: ↑ max hexagons to award
- Raised: Higher limit
- Lowered: Lower limit
- Note: Negative = no cap; otherwise hexagons awarded are capped at this × HexagonRewardMultiplier.

### `OfficialDisableGenesisMissions`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: official disable genesis missions
- False: Off

### `OutpostSigilRewardMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ outpost sigil reward
- Raised: More / higher
- Lowered: Less / lower
- Note: Lost Colony outposts: sigils distributed × this.

### `OverrideSecondsUntilBuriedTreasureAutoReveals`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 1209600 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ override seconds until buried treasure auto reveals
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, seconds until a buried treasure reveals itself.

### `BaseHexagonRewardMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ base hexagon reward
- Raised: More / higher
- Lowered: Less / lower
- Note: Hexagon reward × this × HexagonRewardMultiplier.

### `bDisableGenesisMissions`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Genesis missions off
- False: Genesis missions on
- Note: When on, Genesis missions are skipped.

### `bDisableHexagonStore`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Hexagon store off
- False: Hexagon store on
- Note: HLNA companion: when on, the Hexagon store entries are disabled.

### `bDontEnforceMilestoneTaskOrder`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Don't enforce milestone task order
- False: Enforce milestone task order

### `HexagonCostMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ cost
- Raised: More expensive
- Lowered: Cheaper
- Note: Hexagon store cost x this.

### `HexagonRewardMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ hexagon reward
- Raised: More / higher
- Lowered: Less / lower
- Note: Hexagon reward × this × BaseHexagonRewardMultiplier. Also scales the MaxHexagonsToAward cap.

### `bHexStoreAllowOnlyEngramTradeOption`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: hex store allow only engram trade option
- False: Off
- Note: When on, the Hexagon store only offers items flagged as engram trades.

### `MaxActiveCityOutposts`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 8
- Confirmed: ✔
- Raising changes: ↑ max active city outposts
- Raised: Higher limit
- Lowered: Lower limit
- Note: Lost Colony city outposts: maximum active at once = this.

### `MaxActiveCityOutpostsSP`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 8
- Confirmed: ✔
- Raising changes: ↑ max active city outposts SP
- Raised: Higher limit
- Lowered: Lower limit
- Note: Lost Colony city outposts (single player): maximum active at once = this.

### `MaxActiveGenesisLandOutposts`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 25
- Confirmed: ✔
- Raising changes: ↑ max active genesis land outposts
- Raised: Higher limit
- Lowered: Lower limit
- Note: Genesis land outposts: maximum active at once = this.

### `MaxActiveOutposts`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 14
- Confirmed: ✔
- Raising changes: ↑ max active outposts
- Raised: Higher limit
- Lowered: Lower limit
- Note: Genesis water and Lost Colony outposts: maximum active at once = this.

### `MaxActiveOutpostsSP`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 14
- Confirmed: ✔
- Raising changes: ↑ max active outposts SP
- Raised: Higher limit
- Lowered: Lower limit
- Note: Outposts (single player): maximum active at once = this.

### `MaxHexagonsPerCharacter` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: int = 2000000000
- Confirmed: ✔
- Raising changes: ↑ max hexagons per character
- Raised: Higher limit
- Lowered: Lower limit
- Note: Negative = no cap; otherwise hexagon balance is clamped to this.

### `MaxHexagonsToAward` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: int = -1
- Confirmed: ✔
- Raising changes: ↑ max hexagons to award
- Raised: Higher limit
- Lowered: Lower limit
- Note: Negative = no cap; otherwise hexagons awarded are capped at this × HexagonRewardMultiplier.

### `bOutpostsNoInitialDinosSP`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: outposts no initial dinos SP
- False: Off
- Note: Lost Colony outposts (single player): when on, no initial creatures spawn.
