# Items, crafting & loot

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `BloodforgeReinforceExtraDurability` [†](#note-gus-bloodforgereinforceextradurability) | ✔ | float = 0.3 | yes | ↑ durability from reinforcing | Reinforced items gain more durability | Less durability gain |
| `BloodforgeReinforceSpeedMultiplier` [†](#note-gus-bloodforgereinforcespeedmultiplier) | ✔ | float = 0.1 | yes | ↑ reinforcing speed | Reinforcing is faster | Slower |
| `ClampItemSpoilingTimes` [†](#note-gus-clampitemspoilingtimes) | ✔ | bool = False |  | switch | On: clamp item spoiling times | Off |
| `ClampItemStats` [†](#note-gus-clampitemstats) | ✔ | bool = False |  | switch | On: clamp item stats | Off |
| `CosmoWeaponAmmoReloadAmount` [†](#note-gus-cosmoweaponammoreloadamount) | ✔ | float = 0 |  | ↑ ammo per reload | More ammo restored per reload | Less |
| `DinoStackingCheckRadius` [†](#note-gus-dinostackingcheckradius) | ✔ | float = 50 |  | ↑ dino stacking check radius | Larger area | Smaller area |
| `DinoStackingChecksPerFrame` | ✗ | int = 5 |  | ↑ stacking checks per frame | Stacking detection catches up faster (more CPU) | Fewer checks per frame |
| `DinoStackingMaxOverlap` | ✗ | int = 50 |  | ↑ allowed creature overlap | More stacked creatures tolerated | Fewer tolerated |
| `DisableDinoItemBlacklist` | ✗ | bool = False |  | switch | Dino item blacklist off | Dino item blacklist on |
| `EnableDinoStackingDetection` | ✗ | bool = False |  | switch | Dino stacking detection on | Dino stacking detection off |
| `ItemStackSizeMultiplier` [†](#note-gus-itemstacksizemultiplier) | ✔ | float = 1 | yes | ↑ max stack size | Bigger stacks | Smaller stacks (never below 1) |
| `MaxBlueprintDinoLevel` | ✗ | int = 0 |  | ↑ max blueprint dino level | Higher limit | Lower limit |
| `MaxBlueprintDinoQuality` | ✗ | int = 0 |  | ↑ max blueprint dino quality | Higher limit | Lower limit |
| `MaxBlueprintItemQuality` | ✗ | int = 0 |  | ↑ max blueprint item quality | Higher limit | Lower limit |
| `MaxBlueprintScoutQuality` | ✗ | int = 0 |  | ↑ max blueprint scout quality | Higher limit | Lower limit |
| `MaxCosmoWeaponAmmo` [†](#note-gus-maxcosmoweaponammo) | ✔ | float = 0 |  | ↑ max ammo | Higher ammo cap | Lower cap |
| `MaxTributeItems` [†](#note-gus-maxtributeitems) | ✔ | int = 50 |  | ↑ max tribute items | Higher limit | Lower limit |
| `OnLoadItemQualityRatingClamp` [†](#note-gus-onloaditemqualityratingclamp) | ✔ | float = 0 |  | ↑ on load item quality rating clamp | Higher limit | Lower limit |
| `PreventDownloadItems` [†](#note-gus-preventdownloaditems) | ✔ | bool = False |  | switch | Download items blocked | Download items allowed |
| `PreventDroppedItemPhysics` [†](#note-gus-preventdroppeditemphysics) | ✔ | bool = True |  | switch | Dropped item physics blocked | Dropped item physics allowed |
| `PreventItemTraitEffects` [†](#note-gus-preventitemtraiteffects) | ✔ | bool = False |  | switch | Item trait effects blocked | Item trait effects allowed |
| `PreventNonClusterCharacterUploadsWithItems` [†](#note-gus-preventnonclustercharacteruploadswithitems) | ✔ | bool = False |  | switch | Non cluster character uploads with items blocked | Non cluster character uploads with items allowed |
| `PreventUploadItems` [†](#note-gus-preventuploaditems) | ✔ | bool = False |  | switch | Upload items blocked | Upload items allowed |
| `RandomSupplyCratePoints` [†](#note-gus-randomsupplycratepoints) | ✔ | bool = False |  | switch | On: random supply crate points | Off |
| `TributeItemExpirationSeconds` [†](#note-gus-tributeitemexpirationseconds) | ✔ | int = 86400 |  | ↑ tribute item expiration seconds | Longer | Shorter |
| `UseOnLoadClampItemQualityRating` [†](#note-gus-useonloadclampitemqualityrating) | ✔ | bool = False |  | switch | Use on load clamp item quality rating | Don't use on load clamp item quality rating |

Notes:

- <a id="note-gus-bloodforgereinforceextradurability"></a>`BloodforgeReinforceExtraDurability`: Reinforced items get (1 + this) × durability.
- <a id="note-gus-bloodforgereinforcespeedmultiplier"></a>`BloodforgeReinforceSpeedMultiplier`: Repair-speed multiplier while reinforcing at the Bloodforge.
- <a id="note-gus-clampitemspoilingtimes"></a>`ClampItemSpoilingTimes`: Switches on clamping item spoil times.
- <a id="note-gus-clampitemstats"></a>`ClampItemStats`: Switches on clamping item stats to ItemStatClamps.
- <a id="note-gus-cosmoweaponammoreloadamount"></a>`CosmoWeaponAmmoReloadAmount`: Cosmo: if > 0, web ammo per reload = min(this, clip size).
- <a id="note-gus-dinostackingcheckradius"></a>`DinoStackingCheckRadius`: Radius of the creature-stacking check.
- <a id="note-gus-itemstacksizemultiplier"></a>`ItemStackSizeMultiplier`: Max stack = max(1, round(item max x this)) for items without a stack override and a max stack above 1.
- <a id="note-gus-maxcosmoweaponammo"></a>`MaxCosmoWeaponAmmo`: Cosmo: if > 0, max web ammo = min(this, clip size).
- <a id="note-gus-maxtributeitems"></a>`MaxTributeItems`: Passed to the upload-limit check for items.
- <a id="note-gus-onloaditemqualityratingclamp"></a>`OnLoadItemQualityRatingClamp`: If non-zero (with UseOnLoadClampItemQualityRating), items above this quality are clamped on load.
- <a id="note-gus-preventdownloaditems"></a>`PreventDownloadItems`: When on, item downloads are refused.
- <a id="note-gus-preventdroppeditemphysics"></a>`PreventDroppedItemPhysics`: When on, dropped items don't simulate physics.
- <a id="note-gus-preventitemtraiteffects"></a>`PreventItemTraitEffects`: When on, item traits have no effect.
- <a id="note-gus-preventnonclustercharacteruploadswithitems"></a>`PreventNonClusterCharacterUploadsWithItems`: When on, survivors carrying items can't be uploaded outside a cluster.
- <a id="note-gus-preventuploaditems"></a>`PreventUploadItems`: When on, item uploads are refused.
- <a id="note-gus-randomsupplycratepoints"></a>`RandomSupplyCratePoints`: When on, supply crates use random spawn points; off = their fixed points.
- <a id="note-gus-tributeitemexpirationseconds"></a>`TributeItemExpirationSeconds`: If > 0, uploaded items expire after this many seconds.
- <a id="note-gus-useonloadclampitemqualityrating"></a>`UseOnLoadClampItemQualityRating`: When on, item quality is clamped on load (to OnLoadItemQualityRatingClamp).

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowCustomRecipes` [†](#note-game-ballowcustomrecipes) | ✔ | bool = True | switch | Custom recipes allowed | Custom recipes not allowed |
| `BloodforgeReinforceExtraDurability` (also GUS) [†](#note-game-bloodforgereinforceextradurability) | ✔ | float = 0.3 | ↑ durability from reinforcing | Reinforced items gain more durability | Less durability gain |
| `BloodforgeReinforceSpeedMultiplier` (also GUS) [†](#note-game-bloodforgereinforcespeedmultiplier) | ✔ | float = 0.1 | ↑ reinforcing speed | Reinforcing is faster | Slower |
| `ConfigOverrideItemCraftingCosts` |  | list of [`ConfigItemCraftingCostOverride`](list-settings.md#configoverrideitemcraftingcosts) = (empty) |  |  |  |
| `ConfigOverrideItemMaxQuantity` |  | list of [`ConfigMaxItemQuantityOverride`](list-settings.md#configoverrideitemmaxquantity) = (empty) |  |  |  |
| `ConfigOverrideSupplyCrateItems` |  | list of [`ConfigSupplyCrateItemsOverride`](list-settings.md#configoverridesupplycrateitems) = (empty) |  |  |  |
| `ConfigSettingsModifiedTraitEffectiveness` |  | map = (empty) |  |  |  |
| `ConfigSettingsModifiedTraitEffectiveness_Key` |  | name = — |  |  |  |
| `CosmoWeaponAmmoReloadAmount` (also GUS) [†](#note-game-cosmoweaponammoreloadamount) | ✔ | int = 0 | ↑ ammo per reload | More ammo restored per reload | Less |
| `CraftingSkillBonusMultiplier` [†](#note-game-craftingskillbonusmultiplier) | ✔ | float = 1 | ↑ crafting skill bonus | More / higher | Less / lower |
| `CustomRecipeEffectivenessMultiplier` | ✗ | float = 1 | ↑ custom recipe effectiveness | More / higher | Less / lower |
| `CustomRecipeSkillMultiplier` | ✗ | float = 1 | ↑ custom recipe skill | More / stronger | Less / weaker |
| `bDisableDefaultMapItemSets` [†](#note-game-bdisabledefaultmapitemsets) | ✔ | bool = False | switch | Default map item sets off | Default map item sets on |
| `bDisableDinoItemBlacklist` (also GUS) | ✗ | bool = False | switch | Dino item blacklist off | Dino item blacklist on |
| `bDisableLootCrates` [†](#note-game-bdisablelootcrates) | ✔ | bool = False | switch | Loot crates off | Loot crates on |
| `bDisableWirelessCrafting` [†](#note-game-bdisablewirelesscrafting) | ✔ | bool = False | switch | Wireless crafting off | Wireless crafting on |
| `bDisableWirelessCraftingForDinos` [†](#note-game-bdisablewirelesscraftingfordinos) | ✔ | bool = False | switch | Wireless crafting for dinos off | Wireless crafting for dinos on |
| `bDisableWirelessCraftingForPlayers` [†](#note-game-bdisablewirelesscraftingforplayers) | ✔ | bool = False | switch | Wireless crafting for players off | Wireless crafting for players on |
| `ExcludeItemIndices` |  | list of numbers = (empty): One item index per line, for example `ExcludeItemIndices=1234`: that item is left out of supply crates. |  |  |  |
| `bForceAllowAscensionItemDownloads` [†](#note-game-bforceallowascensionitemdownloads) | ✔ | bool = True | switch | Allow ascension item downloads forced | Not forced |
| `bForceUseInventoryAppends` [†](#note-game-bforceuseinventoryappends) | ◐ | bool = False | switch | Use inventory appends forced | Not forced |
| `FuelConsumptionIntervalMultiplier` | ✔ × | float = 1 | ↑ fuel duration | Fuel lasts longer | Fuel burns faster |
| `GlobalCorpseDecompositionTimeMultiplier` [†](#note-game-globalcorpsedecompositiontimemultiplier) | ✔ | float = 0 | ↑ corpse lifetime | Corpses last longer | Corpses vanish sooner |
| `GlobalItemDecompositionTimeMultiplier` [†](#note-game-globalitemdecompositiontimemultiplier) | ✔ | float = 0 | ↑ dropped-item lifetime | Dropped items last longer | Dropped items vanish sooner |
| `GlobalPoweredBatteryDurabilityDecreasePerSecond` | ✔ × | float = 3 | ↑ battery drain | Batteries drain faster | Drain slower |
| `GlobalSpoilingTimeMultiplier` [†](#note-game-globalspoilingtimemultiplier) | ✔ | float = 0 | ↑ spoil time | Items spoil slower | Items spoil faster |
| `ItemStackSizeMultiplier` (also GUS) [†](#note-game-itemstacksizemultiplier) | ✔ | float = 1 | ↑ max stack size | Bigger stacks | Smaller stacks (never below 1) |
| `ItemStatClamps` [†](#note-game-itemstatclamps) | ✔ | int[8] = all 0 | ↑ item stat clamps | Higher limit | Lower limit |
| `LimitNonPlayerDroppedItemsCount` [†](#note-game-limitnonplayerdroppeditemscount) | ✔ | int = 0 | ↑ limit non player dropped items count | Higher limit | Lower limit |
| `LimitNonPlayerDroppedItemsRange` [†](#note-game-limitnonplayerdroppeditemsrange) | ✔ | float = 0 | ↑ limit non player dropped items range | Larger area | Smaller area |
| `MaxCosmoWeaponAmmo` (also GUS) [†](#note-game-maxcosmoweaponammo) | ✔ | int = 0 | ↑ max ammo | Higher ammo cap | Lower cap |
| `MinimumTimebetweeninventoryRetrieval` | ✗ | float = 3600 | ↑ minimum timebetweeninventory retrieval | Higher limit | Lower limit |
| `OnLoadItemQualityRatingClamp` (also GUS) [†](#note-game-onloaditemqualityratingclamp) | ✔ | float = 0 | ↑ on load item quality rating clamp | Higher limit | Lower limit |
| `bPreventItemTraitEffects` (also GUS) [†](#note-game-bpreventitemtraiteffects) | ✔ | bool = False | switch | Item trait effects blocked | Item trait effects allowed |
| `SingleplayerSettingsCorpseLifespanMultiplier` | ✗ | float = 6 | ↑ lifetime | Lasts longer | Disappears sooner |
| `SupplyCrateLootQualityMultiplier` [†](#note-game-supplycratelootqualitymultiplier) | ✔ | float = 1 | ↑ supply crate loot quality | More / higher | Less / lower |
| `UseCorpseLifeSpanMultiplier` [†](#note-game-usecorpselifespanmultiplier) | ✔ | float = 1 | ↑ corpse lifetime | Corpses last longer | Corpses vanish sooner |
| `bUseOnLoadClampItemQualityRating` (also GUS) [†](#note-game-buseonloadclampitemqualityrating) | ✔ | bool = False | switch | Use on load clamp item quality rating | Don't use on load clamp item quality rating |
| `WirelessCraftingRangeOverride` | ✔ lim | float = 0 | ↑ wireless crafting range override | Larger area | Smaller area |

Notes:

- <a id="note-game-ballowcustomrecipes"></a>`bAllowCustomRecipes`: Custom-recipe items are only processed (recipe effects applied) when this is on.
- <a id="note-game-bloodforgereinforceextradurability"></a>`BloodforgeReinforceExtraDurability`: Reinforced items get (1 + this) × durability.
- <a id="note-game-bloodforgereinforcespeedmultiplier"></a>`BloodforgeReinforceSpeedMultiplier`: Repair-speed multiplier while reinforcing at the Bloodforge.
- <a id="note-game-cosmoweaponammoreloadamount"></a>`CosmoWeaponAmmoReloadAmount`: Cosmo: if > 0, web ammo per reload = min(this, clip size).
- <a id="note-game-craftingskillbonusmultiplier"></a>`CraftingSkillBonusMultiplier`: Multiplies the crafting-skill stat bonus.
- <a id="note-game-bdisabledefaultmapitemsets"></a>`bDisableDefaultMapItemSets`: When on, the map's default item sets are not used.
- <a id="note-game-bdisablelootcrates"></a>`bDisableLootCrates`: When on, crates are not spawned.
- <a id="note-game-bdisablewirelesscrafting"></a>`bDisableWirelessCrafting`: When on, wireless crafting (pulling resources from nearby storage) is off.
- <a id="note-game-bdisablewirelesscraftingfordinos"></a>`bDisableWirelessCraftingForDinos`: When on, creatures can't craft wirelessly.
- <a id="note-game-bdisablewirelesscraftingforplayers"></a>`bDisableWirelessCraftingForPlayers`: When on, players can't craft wirelessly.
- <a id="note-game-bforceallowascensionitemdownloads"></a>`bForceAllowAscensionItemDownloads`: When on, ascension items are processed in downloads (allowed).
- <a id="note-game-bforceuseinventoryappends"></a>`bForceUseInventoryAppends`: When on, configured inventory additions are applied.
- <a id="note-game-globalcorpsedecompositiontimemultiplier"></a>`GlobalCorpseDecompositionTimeMultiplier`: Used only if > 0 (otherwise default); scales corpse lifetime.
- <a id="note-game-globalitemdecompositiontimemultiplier"></a>`GlobalItemDecompositionTimeMultiplier`: Used only if > 0 (otherwise default); scales dropped-item lifetime.
- <a id="note-game-globalspoilingtimemultiplier"></a>`GlobalSpoilingTimeMultiplier`: Spoil time = item spoil time x this; used only if > 0.
- <a id="note-game-itemstacksizemultiplier"></a>`ItemStackSizeMultiplier`: Max stack = max(1, round(item max x this)) for items without a stack override and a max stack above 1.
- <a id="note-game-itemstatclamps"></a>`ItemStatClamps`: Per-stat item stat cap; 0 = no clamp.
- <a id="note-game-limitnonplayerdroppeditemscount"></a>`LimitNonPlayerDroppedItemsCount`: Max non-player dropped items within the range.
- <a id="note-game-limitnonplayerdroppeditemsrange"></a>`LimitNonPlayerDroppedItemsRange`: Radius for counting non-player dropped items; 0 = off.
- <a id="note-game-maxcosmoweaponammo"></a>`MaxCosmoWeaponAmmo`: Cosmo: if > 0, max web ammo = min(this, clip size).
- <a id="note-game-onloaditemqualityratingclamp"></a>`OnLoadItemQualityRatingClamp`: If non-zero (with UseOnLoadClampItemQualityRating), items above this quality are clamped on load.
- <a id="note-game-bpreventitemtraiteffects"></a>`bPreventItemTraitEffects`: When on, item traits have no effect.
- <a id="note-game-supplycratelootqualitymultiplier"></a>`SupplyCrateLootQualityMultiplier`: Supply crate quality = the crate's own range × this. Active world buffs that apply to the crate raise it: with bEnableWorldBuffScaling on, × (1 + buff × WorldBuffScalingEfficacy); off, the buff value is added unscaled.
- <a id="note-game-usecorpselifespanmultiplier"></a>`UseCorpseLifeSpanMultiplier`: Corpse lifetime = species lifetime x this.
- <a id="note-game-buseonloadclampitemqualityrating"></a>`bUseOnLoadClampItemQualityRating`: When on, item quality is clamped on load (to OnLoadItemQualityRatingClamp).
