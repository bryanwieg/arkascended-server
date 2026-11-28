# Items, crafting & loot

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `BloodforgeReinforceExtraDurability` † | ✔ | float = 0.3 | yes | ↑ durability from reinforcing | Reinforced items gain more durability | Less durability gain |
| `BloodforgeReinforceSpeedMultiplier` † | ✔ | float = 0.1 | yes | ↑ reinforcing speed | Reinforcing is faster | Slower |
| `ClampItemSpoilingTimes` † | ✔ | bool = False |  | switch | On: clamp item spoiling times | Off |
| `ClampItemStats` † | ✔ | bool = False |  | switch | On: clamp item stats | Off |
| `CosmoWeaponAmmoReloadAmount` † | ✔ | float = 0 |  | ↑ ammo per reload | More ammo restored per reload | Less |
| `DinoStackingCheckRadius` † | ✔ | float = 50 |  | ↑ dino stacking check radius | Larger area | Smaller area |
| `DinoStackingChecksPerFrame` | ✗ | int = 5 |  | ↑ stacking checks per frame | Stacking detection catches up faster (more CPU) | Fewer checks per frame |
| `DinoStackingMaxOverlap` | ✗ | int = 50 |  | ↑ allowed creature overlap | More stacked creatures tolerated | Fewer tolerated |
| `DisableDinoItemBlacklist` | ✗ | bool = False |  | switch | Dino item blacklist off | Dino item blacklist on |
| `EnableDinoStackingDetection` | ✗ | bool = False |  | switch | Dino stacking detection on | Dino stacking detection off |
| `ItemStackSizeMultiplier` † | ✔ | float = 1 | yes | ↑ max stack size | Bigger stacks | Smaller stacks (never below 1) |
| `MaxBlueprintDinoLevel` | ✗ | int = 0 |  | ↑ max blueprint dino level | Higher limit | Lower limit |
| `MaxBlueprintDinoQuality` | ✗ | int = 0 |  | ↑ max blueprint dino quality | Higher limit | Lower limit |
| `MaxBlueprintItemQuality` | ✗ | int = 0 |  | ↑ max blueprint item quality | Higher limit | Lower limit |
| `MaxBlueprintScoutQuality` | ✗ | int = 0 |  | ↑ max blueprint scout quality | Higher limit | Lower limit |
| `MaxCosmoWeaponAmmo` † | ✔ | float = 0 |  | ↑ max ammo | Higher ammo cap | Lower cap |
| `MaxTributeItems` † | ✔ | int = 50 |  | ↑ max tribute items | Higher limit | Lower limit |
| `OnLoadItemQualityRatingClamp` † | ✔ | float = 0 |  | ↑ on load item quality rating clamp | Higher limit | Lower limit |
| `PreventDownloadItems` † | ✔ | bool = False |  | switch | Download items blocked | Download items allowed |
| `PreventDroppedItemPhysics` † | ✔ | bool = True |  | switch | Dropped item physics blocked | Dropped item physics allowed |
| `PreventItemTraitEffects` † | ✔ | bool = False |  | switch | Item trait effects blocked | Item trait effects allowed |
| `PreventNonClusterCharacterUploadsWithItems` † | ✔ | bool = False |  | switch | Non cluster character uploads with items blocked | Non cluster character uploads with items allowed |
| `PreventUploadItems` † | ✔ | bool = False |  | switch | Upload items blocked | Upload items allowed |
| `RandomSupplyCratePoints` † | ✔ | bool = False |  | switch | On: random supply crate points | Off |
| `TributeItemExpirationSeconds` † | ✔ | int = 86400 |  | ↑ tribute item expiration seconds | Longer | Shorter |
| `UseOnLoadClampItemQualityRating` † | ✔ | bool = False |  | switch | Use on load clamp item quality rating | Don't use on load clamp item quality rating |

Notes:

- `BloodforgeReinforceExtraDurability`: Reinforced items get (1 + this) × durability.
- `BloodforgeReinforceSpeedMultiplier`: Repair-speed multiplier while reinforcing at the Bloodforge.
- `ClampItemSpoilingTimes`: Switches on clamping item spoil times.
- `ClampItemStats`: Switches on clamping item stats to ItemStatClamps.
- `CosmoWeaponAmmoReloadAmount`: Cosmo: if > 0, web ammo per reload = min(this, clip size).
- `DinoStackingCheckRadius`: Radius of the creature-stacking check.
- `ItemStackSizeMultiplier`: Max stack = max(1, round(item max x this)) for items without a stack override and a max stack above 1.
- `MaxCosmoWeaponAmmo`: Cosmo: if > 0, max web ammo = min(this, clip size).
- `MaxTributeItems`: Passed to the upload-limit check for items.
- `OnLoadItemQualityRatingClamp`: If non-zero (with UseOnLoadClampItemQualityRating), items above this quality are clamped on load.
- `PreventDownloadItems`: When on, item downloads are refused.
- `PreventDroppedItemPhysics`: When on, dropped items don't simulate physics.
- `PreventItemTraitEffects`: When on, item traits have no effect.
- `PreventNonClusterCharacterUploadsWithItems`: When on, survivors carrying items can't be uploaded outside a cluster.
- `PreventUploadItems`: When on, item uploads are refused.
- `RandomSupplyCratePoints`: When on, supply crates use random spawn points; off = their fixed points.
- `TributeItemExpirationSeconds`: If > 0, uploaded items expire after this many seconds.
- `UseOnLoadClampItemQualityRating`: When on, item quality is clamped on load (to OnLoadItemQualityRatingClamp).

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowCustomRecipes` † | ✔ | bool = True | switch | Custom recipes allowed | Custom recipes not allowed |
| `BloodforgeReinforceExtraDurability` (also GUS) † | ✔ | float = 0.3 | ↑ durability from reinforcing | Reinforced items gain more durability | Less durability gain |
| `BloodforgeReinforceSpeedMultiplier` (also GUS) † | ✔ | float = 0.1 | ↑ reinforcing speed | Reinforcing is faster | Slower |
| `ConfigOverrideItemCraftingCosts` |  | list of [`ConfigItemCraftingCostOverride`](list-settings.md#configoverrideitemcraftingcosts) = (empty) |  |  |  |
| `ConfigOverrideItemMaxQuantity` |  | list of [`ConfigMaxItemQuantityOverride`](list-settings.md#configoverrideitemmaxquantity) = (empty) |  |  |  |
| `ConfigOverrideSupplyCrateItems` |  | list of [`ConfigSupplyCrateItemsOverride`](list-settings.md#configoverridesupplycrateitems) = (empty) |  |  |  |
| `ConfigSettingsModifiedTraitEffectiveness` |  | map = (empty) |  |  |  |
| `ConfigSettingsModifiedTraitEffectiveness_Key` |  | name = — |  |  |  |
| `CosmoWeaponAmmoReloadAmount` (also GUS) † | ✔ | int = 0 | ↑ ammo per reload | More ammo restored per reload | Less |
| `CraftingSkillBonusMultiplier` † | ✔ | float = 1 | ↑ crafting skill bonus | More / higher | Less / lower |
| `CustomRecipeEffectivenessMultiplier` | ✗ | float = 1 | ↑ custom recipe effectiveness | More / higher | Less / lower |
| `CustomRecipeSkillMultiplier` | ✗ | float = 1 | ↑ custom recipe skill | More / stronger | Less / weaker |
| `bDisableDefaultMapItemSets` † | ✔ | bool = False | switch | Default map item sets off | Default map item sets on |
| `bDisableDinoItemBlacklist` (also GUS) | ✗ | bool = False | switch | Dino item blacklist off | Dino item blacklist on |
| `bDisableLootCrates` † | ✔ | bool = False | switch | Loot crates off | Loot crates on |
| `bDisableWirelessCrafting` † | ✔ | bool = False | switch | Wireless crafting off | Wireless crafting on |
| `bDisableWirelessCraftingForDinos` † | ✔ | bool = False | switch | Wireless crafting for dinos off | Wireless crafting for dinos on |
| `bDisableWirelessCraftingForPlayers` † | ✔ | bool = False | switch | Wireless crafting for players off | Wireless crafting for players on |
| `ExcludeItemIndices` |  | list of numbers = (empty): One item index per line, for example `ExcludeItemIndices=1234`: that item is left out of supply crates. |  |  |  |
| `bForceAllowAscensionItemDownloads` † | ✔ | bool = True | switch | Allow ascension item downloads forced | Not forced |
| `bForceUseInventoryAppends` † | ◐ | bool = False | switch | Use inventory appends forced | Not forced |
| `FuelConsumptionIntervalMultiplier` | ✔ × | float = 1 | ↑ fuel duration | Fuel lasts longer | Fuel burns faster |
| `GlobalCorpseDecompositionTimeMultiplier` † | ✔ | float = 0 | ↑ corpse lifetime | Corpses last longer | Corpses vanish sooner |
| `GlobalItemDecompositionTimeMultiplier` † | ✔ | float = 0 | ↑ dropped-item lifetime | Dropped items last longer | Dropped items vanish sooner |
| `GlobalPoweredBatteryDurabilityDecreasePerSecond` | ✔ × | float = 3 | ↑ battery drain | Batteries drain faster | Drain slower |
| `GlobalSpoilingTimeMultiplier` † | ✔ | float = 0 | ↑ spoil time | Items spoil slower | Items spoil faster |
| `ItemStackSizeMultiplier` (also GUS) † | ✔ | float = 1 | ↑ max stack size | Bigger stacks | Smaller stacks (never below 1) |
| `ItemStatClamps` † | ✔ | int[8] = all 0 | ↑ item stat clamps | Higher limit | Lower limit |
| `LimitNonPlayerDroppedItemsCount` † | ✔ | int = 0 | ↑ limit non player dropped items count | Higher limit | Lower limit |
| `LimitNonPlayerDroppedItemsRange` † | ✔ | float = 0 | ↑ limit non player dropped items range | Larger area | Smaller area |
| `MaxCosmoWeaponAmmo` (also GUS) † | ✔ | int = 0 | ↑ max ammo | Higher ammo cap | Lower cap |
| `MinimumTimebetweeninventoryRetrieval` | ✗ | float = 3600 | ↑ minimum timebetweeninventory retrieval | Higher limit | Lower limit |
| `OnLoadItemQualityRatingClamp` (also GUS) † | ✔ | float = 0 | ↑ on load item quality rating clamp | Higher limit | Lower limit |
| `bPreventItemTraitEffects` (also GUS) † | ✔ | bool = False | switch | Item trait effects blocked | Item trait effects allowed |
| `SingleplayerSettingsCorpseLifespanMultiplier` | ✗ | float = 6 | ↑ lifetime | Lasts longer | Disappears sooner |
| `SupplyCrateLootQualityMultiplier` † | ✔ | float = 1 | ↑ supply crate loot quality | More / higher | Less / lower |
| `UseCorpseLifeSpanMultiplier` † | ✔ | float = 1 | ↑ corpse lifetime | Corpses last longer | Corpses vanish sooner |
| `bUseOnLoadClampItemQualityRating` (also GUS) † | ✔ | bool = False | switch | Use on load clamp item quality rating | Don't use on load clamp item quality rating |
| `WirelessCraftingRangeOverride` | ✔ lim | float = 0 | ↑ wireless crafting range override | Larger area | Smaller area |

Notes:

- `bAllowCustomRecipes`: Custom-recipe items are only processed (recipe effects applied) when this is on.
- `BloodforgeReinforceExtraDurability`: Reinforced items get (1 + this) × durability.
- `BloodforgeReinforceSpeedMultiplier`: Repair-speed multiplier while reinforcing at the Bloodforge.
- `CosmoWeaponAmmoReloadAmount`: Cosmo: if > 0, web ammo per reload = min(this, clip size).
- `CraftingSkillBonusMultiplier`: Multiplies the crafting-skill stat bonus.
- `bDisableDefaultMapItemSets`: When on, the map's default item sets are not used.
- `bDisableLootCrates`: When on, crates are not spawned.
- `bDisableWirelessCrafting`: When on, wireless crafting (pulling resources from nearby storage) is off.
- `bDisableWirelessCraftingForDinos`: When on, creatures can't craft wirelessly.
- `bDisableWirelessCraftingForPlayers`: When on, players can't craft wirelessly.
- `bForceAllowAscensionItemDownloads`: When on, ascension items are processed in downloads (allowed).
- `bForceUseInventoryAppends`: When on, configured inventory additions are applied.
- `GlobalCorpseDecompositionTimeMultiplier`: Used only if > 0 (otherwise default); scales corpse lifetime.
- `GlobalItemDecompositionTimeMultiplier`: Used only if > 0 (otherwise default); scales dropped-item lifetime.
- `GlobalSpoilingTimeMultiplier`: Spoil time = item spoil time x this; used only if > 0.
- `ItemStackSizeMultiplier`: Max stack = max(1, round(item max x this)) for items without a stack override and a max stack above 1.
- `ItemStatClamps`: Per-stat item stat cap; 0 = no clamp.
- `LimitNonPlayerDroppedItemsCount`: Max non-player dropped items within the range.
- `LimitNonPlayerDroppedItemsRange`: Radius for counting non-player dropped items; 0 = off.
- `MaxCosmoWeaponAmmo`: Cosmo: if > 0, max web ammo = min(this, clip size).
- `OnLoadItemQualityRatingClamp`: If non-zero (with UseOnLoadClampItemQualityRating), items above this quality are clamped on load.
- `bPreventItemTraitEffects`: When on, item traits have no effect.
- `SupplyCrateLootQualityMultiplier`: Supply crate quality = the crate's own range × this. Active world buffs that apply to the crate raise it: with bEnableWorldBuffScaling on, × (1 + buff × WorldBuffScalingEfficacy); off, the buff value is added unscaled.
- `UseCorpseLifeSpanMultiplier`: Corpse lifetime = species lifetime x this.
- `bUseOnLoadClampItemQualityRating`: When on, item quality is clamped on load (to OnLoadItemQualityRatingClamp).
