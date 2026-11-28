# Harvesting & resources

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `BloodforgeReinforceResourceCostMultiplier` | ✗ | float = 3 | yes | ↑ reinforcing cost | Reinforcing costs more | Costs less |
| `ClampResourceHarvestDamage` [†](#note-gus-clampresourceharvestdamage) | ✔ | bool = False |  | switch | On: clamp resource harvest damage | Off |
| `HarvestAmountMultiplier` [†](#note-gus-harvestamountmultiplier) | ✔ | float = 1 |  | ↑ resources per hit | More resources per hit | Fewer resources per hit |
| `HarvestHealthMultiplier` [†](#note-gus-harvesthealthmultiplier) | ✔ | float = 1 |  | ↑ resource node HP | Nodes take more hits (more total yield per node) | Nodes break sooner |
| `ResourcesRespawnPeriodMultiplier` [†](#note-gus-resourcesrespawnperiodmultiplier) | ✔ | float = 1 |  | ↑ respawn time | Resources respawn slower | Resources respawn faster |
| `StructurePreventResourceRadiusMultiplier` [†](#note-gus-structurepreventresourceradiusmultiplier) | ✔ | float = 1 | yes | ↑ no-respawn radius | Structures block resource respawn over a wider area | Smaller blocked area |
| `UseOptimizedHarvestingHealth` [†](#note-gus-useoptimizedharvestinghealth) | ✔ | bool = False |  | switch | Use optimized harvesting health | Don't use optimized harvesting health |

Notes:

- <a id="note-gus-clampresourceharvestdamage"></a>`ClampResourceHarvestDamage`: When on, damage dealt to a resource node is clamped to the node's remaining health.
- <a id="note-gus-harvestamountmultiplier"></a>`HarvestAmountMultiplier`: Resources per hit = count x this (a per-character modifier can override).
- <a id="note-gus-harvesthealthmultiplier"></a>`HarvestHealthMultiplier`: Damage dealt to a resource node is divided by this after PlayerHarvestingDamageMultiplier or DinoHarvestingDamageMultiplier (Game.ini) is applied, so equal values cancel out.
- <a id="note-gus-resourcesrespawnperiodmultiplier"></a>`ResourcesRespawnPeriodMultiplier`: Node min/max respawn time x this.
- <a id="note-gus-structurepreventresourceradiusmultiplier"></a>`StructurePreventResourceRadiusMultiplier`: Multiplies with ResourceNoReplenishRadiusStructures (Game.ini): both at 2 gives 4× the radius.
- <a id="note-gus-useoptimizedharvestinghealth"></a>`UseOptimizedHarvestingHealth`: When on, harvest yield comes from accumulated damage: every (per-item health ÷ HarvestHealthMultiplier) of damage gives one batch, remainder carried over.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `BloodforgeReinforceResourceCostMultiplier` (also GUS) | ✗ | float = 3 | ↑ reinforcing cost | Reinforcing costs more | Costs less |
| `CropGrowthSpeedMultiplier` | ✗ | float = 1 | ↑ crop growth speed | Crops grow faster | Crops grow slower |
| `DinoHarvestingDamageMultiplier` [†](#note-game-dinoharvestingdamagemultiplier) | ✔ | float = 3.2 | ↑ damage dealt | More damage | Less damage |
| `FishingLootQualityMultiplier` [†](#note-game-fishinglootqualitymultiplier) | ✔ | float = 1 | ↑ fishing loot quality | More / higher | Less / lower |
| `HarvestResourceItemAmountClassMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `MaxActiveResourceCaches` [†](#note-game-maxactiveresourcecaches) | ✔ | int = 8 | ↑ max active resource caches | Higher limit | Lower limit |
| `MaxActiveResourceCachesSP` [†](#note-game-maxactiveresourcecachessp) | ✔ | int = 8 | ↑ max active resource caches SP | Higher limit | Lower limit |
| `PlayerHarvestingDamageMultiplier` [†](#note-game-playerharvestingdamagemultiplier) | ✔ | float = 1 | ↑ damage dealt | More damage | Less damage |
| `ResourceNoReplenishRadiusPlayers` [†](#note-game-resourcenoreplenishradiusplayers) | ✔ | float = 1 | ↑ resource no replenish radius players | Larger area | Smaller area |
| `ResourceNoReplenishRadiusStructures` [†](#note-game-resourcenoreplenishradiusstructures) | ✔ | float = 1 | ↑ resource no replenish radius structures | Larger area | Smaller area |

Notes:

- <a id="note-game-dinoharvestingdamagemultiplier"></a>`DinoHarvestingDamageMultiplier`: Dinos' damage to resource nodes × this, then ÷ HarvestHealthMultiplier (GameUserSettings.ini); equal values cancel out.
- <a id="note-game-fishinglootqualitymultiplier"></a>`FishingLootQualityMultiplier`: Fishing rod / net: loot quality × this; 0 is special-cased.
- <a id="note-game-maxactiveresourcecaches"></a>`MaxActiveResourceCaches`: Lost Colony resource caches: maximum active at once = this.
- <a id="note-game-maxactiveresourcecachessp"></a>`MaxActiveResourceCachesSP`: Lost Colony resource caches (single player): maximum active at once = this.
- <a id="note-game-playerharvestingdamagemultiplier"></a>`PlayerHarvestingDamageMultiplier`: Players' damage to resource nodes × this, then ÷ HarvestHealthMultiplier (GameUserSettings.ini); equal values cancel out.
- <a id="note-game-resourcenoreplenishradiusplayers"></a>`ResourceNoReplenishRadiusPlayers`: Resources don't respawn while a player is within each resource's own radius, scaled by this. StructurePreventResourceRadiusMultiplier doesn't apply to it.
- <a id="note-game-resourcenoreplenishradiusstructures"></a>`ResourceNoReplenishRadiusStructures`: Resources don't respawn within each resource's own radius of a structure, scaled by this and by StructurePreventResourceRadiusMultiplier (GameUserSettings.ini). The two multiply: both at 2 gives 4× the radius.
