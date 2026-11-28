# Missions, outposts & hexagons

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `EnforceMilestoneTaskOrder` | ✗ | bool = False |  | switch | On: enforce milestone task order | Off |
| `MaxHexagonsPerCharacter` [†](#note-gus-maxhexagonspercharacter) | ✔ | int = 2000000000 |  | ↑ max hexagons per character | Higher limit | Lower limit |
| `MaxHexagonsToAward` [†](#note-gus-maxhexagonstoaward) | ✔ | int = -1 |  | ↑ max hexagons to award | Higher limit | Lower limit |
| `OfficialDisableGenesisMissions` | ✗ | bool = False |  | switch | On: official disable genesis missions | Off |
| `OutpostSigilRewardMultiplier` [†](#note-gus-outpostsigilrewardmultiplier) | ✔ | float = 1 | yes | ↑ outpost sigil reward | More / higher | Less / lower |
| `OverrideSecondsUntilBuriedTreasureAutoReveals` [†](#note-gus-overridesecondsuntilburiedtreasureautoreveals) | ✔ | int = 1209600 | yes | ↑ override seconds until buried treasure auto reveals | Longer | Shorter |

Notes:

- <a id="note-gus-maxhexagonspercharacter"></a>`MaxHexagonsPerCharacter`: Negative = no cap; otherwise hexagon balance is clamped to this.
- <a id="note-gus-maxhexagonstoaward"></a>`MaxHexagonsToAward`: Negative = no cap; otherwise hexagons awarded are capped at this × HexagonRewardMultiplier.
- <a id="note-gus-outpostsigilrewardmultiplier"></a>`OutpostSigilRewardMultiplier`: Lost Colony outposts: sigils distributed × this.
- <a id="note-gus-overridesecondsuntilburiedtreasureautoreveals"></a>`OverrideSecondsUntilBuriedTreasureAutoReveals`: If > 0, seconds until a buried treasure reveals itself.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `BaseHexagonRewardMultiplier` [†](#note-game-basehexagonrewardmultiplier) | ✔ | float = 1 | ↑ base hexagon reward | More / higher | Less / lower |
| `bDisableGenesisMissions` [†](#note-game-bdisablegenesismissions) | ✔ | bool = False | switch | Genesis missions off | Genesis missions on |
| `bDisableHexagonStore` [†](#note-game-bdisablehexagonstore) | ✔ | bool = False | switch | Hexagon store off | Hexagon store on |
| `bDontEnforceMilestoneTaskOrder` | ✗ | bool = False | switch | Don't enforce milestone task order | Enforce milestone task order |
| `HexagonCostMultiplier` [†](#note-game-hexagoncostmultiplier) | ✔ | float = 1 | ↑ cost | More expensive | Cheaper |
| `HexagonRewardMultiplier` [†](#note-game-hexagonrewardmultiplier) | ✔ | float = 1 | ↑ hexagon reward | More / higher | Less / lower |
| `bHexStoreAllowOnlyEngramTradeOption` [†](#note-game-bhexstoreallowonlyengramtradeoption) | ✔ | bool = False | switch | On: hex store allow only engram trade option | Off |
| `MaxActiveCityOutposts` [†](#note-game-maxactivecityoutposts) | ✔ | int = 8 | ↑ max active city outposts | Higher limit | Lower limit |
| `MaxActiveCityOutpostsSP` [†](#note-game-maxactivecityoutpostssp) | ✔ | int = 8 | ↑ max active city outposts SP | Higher limit | Lower limit |
| `MaxActiveGenesisLandOutposts` [†](#note-game-maxactivegenesislandoutposts) | ✔ | int = 25 | ↑ max active genesis land outposts | Higher limit | Lower limit |
| `MaxActiveOutposts` [†](#note-game-maxactiveoutposts) | ✔ | int = 14 | ↑ max active outposts | Higher limit | Lower limit |
| `MaxActiveOutpostsSP` [†](#note-game-maxactiveoutpostssp) | ✔ | int = 14 | ↑ max active outposts SP | Higher limit | Lower limit |
| `MaxHexagonsPerCharacter` (also GUS) [†](#note-game-maxhexagonspercharacter) | ✔ | int = 2000000000 | ↑ max hexagons per character | Higher limit | Lower limit |
| `MaxHexagonsToAward` (also GUS) [†](#note-game-maxhexagonstoaward) | ✔ | int = -1 | ↑ max hexagons to award | Higher limit | Lower limit |
| `bOutpostsNoInitialDinosSP` [†](#note-game-boutpostsnoinitialdinossp) | ✔ | bool = False | switch | On: outposts no initial dinos SP | Off |

Notes:

- <a id="note-game-basehexagonrewardmultiplier"></a>`BaseHexagonRewardMultiplier`: Hexagon reward × this × HexagonRewardMultiplier.
- <a id="note-game-bdisablegenesismissions"></a>`bDisableGenesisMissions`: When on, Genesis missions are skipped.
- <a id="note-game-bdisablehexagonstore"></a>`bDisableHexagonStore`: HLNA companion: when on, the Hexagon store entries are disabled.
- <a id="note-game-hexagoncostmultiplier"></a>`HexagonCostMultiplier`: Hexagon store cost x this.
- <a id="note-game-hexagonrewardmultiplier"></a>`HexagonRewardMultiplier`: Hexagon reward × this × BaseHexagonRewardMultiplier. Also scales the MaxHexagonsToAward cap.
- <a id="note-game-bhexstoreallowonlyengramtradeoption"></a>`bHexStoreAllowOnlyEngramTradeOption`: When on, the Hexagon store only offers items flagged as engram trades.
- <a id="note-game-maxactivecityoutposts"></a>`MaxActiveCityOutposts`: Lost Colony city outposts: maximum active at once = this.
- <a id="note-game-maxactivecityoutpostssp"></a>`MaxActiveCityOutpostsSP`: Lost Colony city outposts (single player): maximum active at once = this.
- <a id="note-game-maxactivegenesislandoutposts"></a>`MaxActiveGenesisLandOutposts`: Genesis land outposts: maximum active at once = this.
- <a id="note-game-maxactiveoutposts"></a>`MaxActiveOutposts`: Genesis water and Lost Colony outposts: maximum active at once = this.
- <a id="note-game-maxactiveoutpostssp"></a>`MaxActiveOutpostsSP`: Outposts (single player): maximum active at once = this.
- <a id="note-game-maxhexagonspercharacter"></a>`MaxHexagonsPerCharacter`: Negative = no cap; otherwise hexagon balance is clamped to this.
- <a id="note-game-maxhexagonstoaward"></a>`MaxHexagonsToAward`: Negative = no cap; otherwise hexagons awarded are capped at this × HexagonRewardMultiplier.
- <a id="note-game-boutpostsnoinitialdinossp"></a>`bOutpostsNoInitialDinosSP`: Lost Colony outposts (single player): when on, no initial creatures spawn.
