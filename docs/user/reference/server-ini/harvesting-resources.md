# Harvesting & resources

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`BloodforgeReinforceResourceCostMultiplier`](#bloodforgereinforceresourcecostmultiplier) | float = 3 | ↑ reinforcing cost |
| [`ClampResourceHarvestDamage`](#clampresourceharvestdamage) | bool = False | On: clamp resource harvest damage |
| [`HarvestAmountMultiplier`](#harvestamountmultiplier) | float = 1 | ↑ resources per hit |
| [`HarvestHealthMultiplier`](#harvesthealthmultiplier) | float = 1 | ↑ resource node HP |
| [`ResourcesRespawnPeriodMultiplier`](#resourcesrespawnperiodmultiplier) | float = 1 | ↑ respawn time |
| [`StructurePreventResourceRadiusMultiplier`](#structurepreventresourceradiusmultiplier) | float = 1 | ↑ no-respawn radius |
| [`UseOptimizedHarvestingHealth`](#useoptimizedharvestinghealth) | bool = False | Use optimized harvesting health |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`BloodforgeReinforceResourceCostMultiplier`](#bloodforgereinforceresourcecostmultiplier-gameini) (also GUS) | float = 3 | ↑ reinforcing cost |
| [`CropGrowthSpeedMultiplier`](#cropgrowthspeedmultiplier) | float = 1 | ↑ crop growth speed |
| [`DinoHarvestingDamageMultiplier`](#dinoharvestingdamagemultiplier) | float = 3.2 | ↑ damage dealt |
| [`FishingLootQualityMultiplier`](#fishinglootqualitymultiplier) | float = 1 | ↑ fishing loot quality |
| [`HarvestResourceItemAmountClassMultipliers`](#harvestresourceitemamountclassmultipliers) | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |
| [`MaxActiveResourceCaches`](#maxactiveresourcecaches) | int = 8 | ↑ max active resource caches |
| [`MaxActiveResourceCachesSP`](#maxactiveresourcecachessp) | int = 8 | ↑ max active resource caches SP |
| [`PlayerHarvestingDamageMultiplier`](#playerharvestingdamagemultiplier) | float = 1 | ↑ damage dealt |
| [`ResourceNoReplenishRadiusPlayers`](#resourcenoreplenishradiusplayers) | float = 1 | ↑ resource no replenish radius players |
| [`ResourceNoReplenishRadiusStructures`](#resourcenoreplenishradiusstructures) | float = 1 | ↑ resource no replenish radius structures |

## Key details

### `BloodforgeReinforceResourceCostMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 3 (written by ARK)
- Confirmed: ✗
- Raising changes: ↑ reinforcing cost
- Raised: Reinforcing costs more
- Lowered: Costs less

### `ClampResourceHarvestDamage`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: clamp resource harvest damage
- False: Off
- Note: When on, damage dealt to a resource node is clamped to the node's remaining health.

### `HarvestAmountMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ resources per hit
- Raised: More resources per hit
- Lowered: Fewer resources per hit
- Note: Resources per hit = count x this (a per-character modifier can override).

### `HarvestHealthMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ resource node HP
- Raised: Nodes take more hits (more total yield per node)
- Lowered: Nodes break sooner
- Note: Damage dealt to a resource node is divided by this after PlayerHarvestingDamageMultiplier or DinoHarvestingDamageMultiplier (Game.ini) is applied, so equal values cancel out.

### `ResourcesRespawnPeriodMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ respawn time
- Raised: Resources respawn slower
- Lowered: Resources respawn faster
- Note: Node min/max respawn time x this.

### `StructurePreventResourceRadiusMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ no-respawn radius
- Raised: Structures block resource respawn over a wider area
- Lowered: Smaller blocked area
- Note: Multiplies with ResourceNoReplenishRadiusStructures (Game.ini): both at 2 gives 4× the radius.

### `UseOptimizedHarvestingHealth`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Use optimized harvesting health
- False: Don't use optimized harvesting health
- Note: When on, harvest yield comes from accumulated damage: every (per-item health ÷ HarvestHealthMultiplier) of damage gives one batch, remainder carried over.

### `BloodforgeReinforceResourceCostMultiplier` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 3
- Confirmed: ✗
- Raising changes: ↑ reinforcing cost
- Raised: Reinforcing costs more
- Lowered: Costs less

### `CropGrowthSpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✗
- Raising changes: ↑ crop growth speed
- Raised: Crops grow faster
- Lowered: Crops grow slower

### `DinoHarvestingDamageMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 3.2
- Confirmed: ✔
- Raising changes: ↑ damage dealt
- Raised: More damage
- Lowered: Less damage
- Note: Dinos' damage to resource nodes × this, then ÷ HarvestHealthMultiplier (GameUserSettings.ini); equal values cancel out.

### `FishingLootQualityMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ fishing loot quality
- Raised: More / higher
- Lowered: Less / lower
- Note: Fishing rod / net: loot quality × this; 0 is special-cased.

### `HarvestResourceItemAmountClassMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty)

### `MaxActiveResourceCaches`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 8
- Confirmed: ✔
- Raising changes: ↑ max active resource caches
- Raised: Higher limit
- Lowered: Lower limit
- Note: Lost Colony resource caches: maximum active at once = this.

### `MaxActiveResourceCachesSP`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 8
- Confirmed: ✔
- Raising changes: ↑ max active resource caches SP
- Raised: Higher limit
- Lowered: Lower limit
- Note: Lost Colony resource caches (single player): maximum active at once = this.

### `PlayerHarvestingDamageMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ damage dealt
- Raised: More damage
- Lowered: Less damage
- Note: Players' damage to resource nodes × this, then ÷ HarvestHealthMultiplier (GameUserSettings.ini); equal values cancel out.

### `ResourceNoReplenishRadiusPlayers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ resource no replenish radius players
- Raised: Larger area
- Lowered: Smaller area
- Note: Resources don't respawn while a player is within each resource's own radius, scaled by this. StructurePreventResourceRadiusMultiplier doesn't apply to it.

### `ResourceNoReplenishRadiusStructures`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ resource no replenish radius structures
- Raised: Larger area
- Lowered: Smaller area
- Note: Resources don't respawn within each resource's own radius of a structure, scaled by this and by StructurePreventResourceRadiusMultiplier (GameUserSettings.ini). The two multiply: both at 2 gives 4× the radius.
