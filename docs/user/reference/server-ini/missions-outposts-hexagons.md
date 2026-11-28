# Missions, outposts & hexagons

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `EnforceMilestoneTaskOrder` | ✗ | bool = False |  | switch | On: enforce milestone task order | Off |
| `MaxHexagonsPerCharacter` † | ✔ | int = 2000000000 |  | ↑ max hexagons per character | Higher limit | Lower limit |
| `MaxHexagonsToAward` † | ✔ | int = -1 |  | ↑ max hexagons to award | Higher limit | Lower limit |
| `OfficialDisableGenesisMissions` | ✗ | bool = False |  | switch | On: official disable genesis missions | Off |
| `OutpostSigilRewardMultiplier` † | ✔ | float = 1 | yes | ↑ outpost sigil reward | More / higher | Less / lower |
| `OverrideSecondsUntilBuriedTreasureAutoReveals` † | ✔ | int = 1209600 | yes | ↑ override seconds until buried treasure auto reveals | Longer | Shorter |

Notes:

- `MaxHexagonsPerCharacter`: Negative = no cap; otherwise hexagon balance is clamped to this.
- `MaxHexagonsToAward`: Negative = no cap; otherwise hexagons awarded are capped at this × HexagonRewardMultiplier.
- `OutpostSigilRewardMultiplier`: Lost Colony outposts: sigils distributed × this.
- `OverrideSecondsUntilBuriedTreasureAutoReveals`: If > 0, seconds until a buried treasure reveals itself.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `BaseHexagonRewardMultiplier` † | ✔ | float = 1 | ↑ base hexagon reward | More / higher | Less / lower |
| `bDisableGenesisMissions` † | ✔ | bool = False | switch | Genesis missions off | Genesis missions on |
| `bDisableHexagonStore` † | ✔ | bool = False | switch | Hexagon store off | Hexagon store on |
| `bDontEnforceMilestoneTaskOrder` | ✗ | bool = False | switch | Don't enforce milestone task order | Enforce milestone task order |
| `HexagonCostMultiplier` † | ✔ | float = 1 | ↑ cost | More expensive | Cheaper |
| `HexagonRewardMultiplier` † | ✔ | float = 1 | ↑ hexagon reward | More / higher | Less / lower |
| `bHexStoreAllowOnlyEngramTradeOption` † | ✔ | bool = False | switch | On: hex store allow only engram trade option | Off |
| `MaxActiveCityOutposts` † | ✔ | int = 8 | ↑ max active city outposts | Higher limit | Lower limit |
| `MaxActiveCityOutpostsSP` † | ✔ | int = 8 | ↑ max active city outposts SP | Higher limit | Lower limit |
| `MaxActiveGenesisLandOutposts` † | ✔ | int = 25 | ↑ max active genesis land outposts | Higher limit | Lower limit |
| `MaxActiveOutposts` † | ✔ | int = 14 | ↑ max active outposts | Higher limit | Lower limit |
| `MaxActiveOutpostsSP` † | ✔ | int = 14 | ↑ max active outposts SP | Higher limit | Lower limit |
| `MaxHexagonsPerCharacter` (also GUS) † | ✔ | int = 2000000000 | ↑ max hexagons per character | Higher limit | Lower limit |
| `MaxHexagonsToAward` (also GUS) † | ✔ | int = -1 | ↑ max hexagons to award | Higher limit | Lower limit |
| `bOutpostsNoInitialDinosSP` † | ✔ | bool = False | switch | On: outposts no initial dinos SP | Off |

Notes:

- `BaseHexagonRewardMultiplier`: Hexagon reward × this × HexagonRewardMultiplier.
- `bDisableGenesisMissions`: When on, Genesis missions are skipped.
- `bDisableHexagonStore`: HLNA companion: when on, the Hexagon store entries are disabled.
- `HexagonCostMultiplier`: Hexagon store cost x this.
- `HexagonRewardMultiplier`: Hexagon reward × this × BaseHexagonRewardMultiplier. Also scales the MaxHexagonsToAward cap.
- `bHexStoreAllowOnlyEngramTradeOption`: When on, the Hexagon store only offers items flagged as engram trades.
- `MaxActiveCityOutposts`: Lost Colony city outposts: maximum active at once = this.
- `MaxActiveCityOutpostsSP`: Lost Colony city outposts (single player): maximum active at once = this.
- `MaxActiveGenesisLandOutposts`: Genesis land outposts: maximum active at once = this.
- `MaxActiveOutposts`: Genesis water and Lost Colony outposts: maximum active at once = this.
- `MaxActiveOutpostsSP`: Outposts (single player): maximum active at once = this.
- `MaxHexagonsPerCharacter`: Negative = no cap; otherwise hexagon balance is clamped to this.
- `MaxHexagonsToAward`: Negative = no cap; otherwise hexagons awarded are capped at this × HexagonRewardMultiplier.
- `bOutpostsNoInitialDinosSP`: Lost Colony outposts (single player): when on, no initial creatures spawn.
