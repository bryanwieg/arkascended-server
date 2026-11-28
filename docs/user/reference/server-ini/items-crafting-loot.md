# Items, crafting & loot

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`BloodforgeReinforceExtraDurability`](#bloodforgereinforceextradurability) | float = 0.3 | ↑ durability from reinforcing |
| [`BloodforgeReinforceSpeedMultiplier`](#bloodforgereinforcespeedmultiplier) | float = 0.1 | ↑ reinforcing speed |
| [`ClampItemSpoilingTimes`](#clampitemspoilingtimes) | bool = False | On: clamp item spoiling times |
| [`ClampItemStats`](#clampitemstats) | bool = False | On: clamp item stats |
| [`CosmoWeaponAmmoReloadAmount`](#cosmoweaponammoreloadamount) | float = 0 | ↑ ammo per reload |
| [`DinoStackingCheckRadius`](#dinostackingcheckradius) | float = 50 | ↑ dino stacking check radius |
| [`DinoStackingChecksPerFrame`](#dinostackingchecksperframe) | int = 5 | ↑ stacking checks per frame |
| [`DinoStackingMaxOverlap`](#dinostackingmaxoverlap) | int = 50 | ↑ allowed creature overlap |
| [`DisableDinoItemBlacklist`](#disabledinoitemblacklist) | bool = False | Dino item blacklist off |
| [`EnableDinoStackingDetection`](#enabledinostackingdetection) | bool = False | Dino stacking detection on |
| [`ItemStackSizeMultiplier`](#itemstacksizemultiplier) | float = 1 | ↑ max stack size |
| [`MaxBlueprintDinoLevel`](#maxblueprintdinolevel) | int = 0 | ↑ max blueprint dino level |
| [`MaxBlueprintDinoQuality`](#maxblueprintdinoquality) | int = 0 | ↑ max blueprint dino quality |
| [`MaxBlueprintItemQuality`](#maxblueprintitemquality) | int = 0 | ↑ max blueprint item quality |
| [`MaxBlueprintScoutQuality`](#maxblueprintscoutquality) | int = 0 | ↑ max blueprint scout quality |
| [`MaxCosmoWeaponAmmo`](#maxcosmoweaponammo) | float = 0 | ↑ max ammo |
| [`MaxTributeItems`](#maxtributeitems) | int = 50 | ↑ max tribute items |
| [`OnLoadItemQualityRatingClamp`](#onloaditemqualityratingclamp) | float = 0 | ↑ on load item quality rating clamp |
| [`PreventDownloadItems`](#preventdownloaditems) | bool = False | Download items blocked |
| [`PreventDroppedItemPhysics`](#preventdroppeditemphysics) | bool = True | Dropped item physics blocked |
| [`PreventItemTraitEffects`](#preventitemtraiteffects) | bool = False | Item trait effects blocked |
| [`PreventNonClusterCharacterUploadsWithItems`](#preventnonclustercharacteruploadswithitems) | bool = False | Non cluster character uploads with items blocked |
| [`PreventUploadItems`](#preventuploaditems) | bool = False | Upload items blocked |
| [`RandomSupplyCratePoints`](#randomsupplycratepoints) | bool = False | On: random supply crate points |
| [`TributeItemExpirationSeconds`](#tributeitemexpirationseconds) | int = 86400 | ↑ tribute item expiration seconds |
| [`UseOnLoadClampItemQualityRating`](#useonloadclampitemqualityrating) | bool = False | Use on load clamp item quality rating |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bAllowCustomRecipes`](#ballowcustomrecipes) | bool = True | Custom recipes allowed |
| [`BloodforgeReinforceExtraDurability`](#bloodforgereinforceextradurability-gameini) (also GUS) | float = 0.3 | ↑ durability from reinforcing |
| [`BloodforgeReinforceSpeedMultiplier`](#bloodforgereinforcespeedmultiplier-gameini) (also GUS) | float = 0.1 | ↑ reinforcing speed |
| [`ConfigOverrideItemCraftingCosts`](#configoverrideitemcraftingcosts) | list of [`ConfigItemCraftingCostOverride`](list-settings.md#configoverrideitemcraftingcosts) = (empty) |  |
| [`ConfigOverrideItemMaxQuantity`](#configoverrideitemmaxquantity) | list of [`ConfigMaxItemQuantityOverride`](list-settings.md#configoverrideitemmaxquantity) = (empty) |  |
| [`ConfigOverrideSupplyCrateItems`](#configoverridesupplycrateitems) | list of [`ConfigSupplyCrateItemsOverride`](list-settings.md#configoverridesupplycrateitems) = (empty) |  |
| [`ConfigSettingsModifiedTraitEffectiveness`](#configsettingsmodifiedtraiteffectiveness) | map = (empty) |  |
| [`ConfigSettingsModifiedTraitEffectiveness_Key`](#configsettingsmodifiedtraiteffectiveness_key) | name = — |  |
| [`CosmoWeaponAmmoReloadAmount`](#cosmoweaponammoreloadamount-gameini) (also GUS) | int = 0 | ↑ ammo per reload |
| [`CraftingSkillBonusMultiplier`](#craftingskillbonusmultiplier) | float = 1 | ↑ crafting skill bonus |
| [`CustomRecipeEffectivenessMultiplier`](#customrecipeeffectivenessmultiplier) | float = 1 | ↑ custom recipe effectiveness |
| [`CustomRecipeSkillMultiplier`](#customrecipeskillmultiplier) | float = 1 | ↑ custom recipe skill |
| [`bDisableDefaultMapItemSets`](#bdisabledefaultmapitemsets) | bool = False | Default map item sets off |
| [`bDisableDinoItemBlacklist`](#bdisabledinoitemblacklist) (also GUS) | bool = False | Dino item blacklist off |
| [`bDisableLootCrates`](#bdisablelootcrates) | bool = False | Loot crates off |
| [`bDisableWirelessCrafting`](#bdisablewirelesscrafting) | bool = False | Wireless crafting off |
| [`bDisableWirelessCraftingForDinos`](#bdisablewirelesscraftingfordinos) | bool = False | Wireless crafting for dinos off |
| [`bDisableWirelessCraftingForPlayers`](#bdisablewirelesscraftingforplayers) | bool = False | Wireless crafting for players off |
| [`ExcludeItemIndices`](#excludeitemindices) | list of numbers = (empty): One item index per line, for example `ExcludeItemIndices=1234`: that item is left out of supply crates. |  |
| [`bForceAllowAscensionItemDownloads`](#bforceallowascensionitemdownloads) | bool = True | Allow ascension item downloads forced |
| [`bForceUseInventoryAppends`](#bforceuseinventoryappends) | bool = False | Use inventory appends forced |
| [`FuelConsumptionIntervalMultiplier`](#fuelconsumptionintervalmultiplier) | float = 1 | ↑ fuel duration |
| [`GlobalCorpseDecompositionTimeMultiplier`](#globalcorpsedecompositiontimemultiplier) | float = 0 | ↑ corpse lifetime |
| [`GlobalItemDecompositionTimeMultiplier`](#globalitemdecompositiontimemultiplier) | float = 0 | ↑ dropped-item lifetime |
| [`GlobalPoweredBatteryDurabilityDecreasePerSecond`](#globalpoweredbatterydurabilitydecreasepersecond) | float = 3 | ↑ battery drain |
| [`GlobalSpoilingTimeMultiplier`](#globalspoilingtimemultiplier) | float = 0 | ↑ spoil time |
| [`ItemStackSizeMultiplier`](#itemstacksizemultiplier-gameini) (also GUS) | float = 1 | ↑ max stack size |
| [`ItemStatClamps`](#itemstatclamps) | int[8] = all 0 | ↑ item stat clamps |
| [`LimitNonPlayerDroppedItemsCount`](#limitnonplayerdroppeditemscount) | int = 0 | ↑ limit non player dropped items count |
| [`LimitNonPlayerDroppedItemsRange`](#limitnonplayerdroppeditemsrange) | float = 0 | ↑ limit non player dropped items range |
| [`MaxCosmoWeaponAmmo`](#maxcosmoweaponammo-gameini) (also GUS) | int = 0 | ↑ max ammo |
| [`MinimumTimebetweeninventoryRetrieval`](#minimumtimebetweeninventoryretrieval) | float = 3600 | ↑ minimum timebetweeninventory retrieval |
| [`OnLoadItemQualityRatingClamp`](#onloaditemqualityratingclamp-gameini) (also GUS) | float = 0 | ↑ on load item quality rating clamp |
| [`bPreventItemTraitEffects`](#bpreventitemtraiteffects) (also GUS) | bool = False | Item trait effects blocked |
| [`SingleplayerSettingsCorpseLifespanMultiplier`](#singleplayersettingscorpselifespanmultiplier) | float = 6 | ↑ lifetime |
| [`SupplyCrateLootQualityMultiplier`](#supplycratelootqualitymultiplier) | float = 1 | ↑ supply crate loot quality |
| [`UseCorpseLifeSpanMultiplier`](#usecorpselifespanmultiplier) | float = 1 | ↑ corpse lifetime |
| [`bUseOnLoadClampItemQualityRating`](#buseonloadclampitemqualityrating) (also GUS) | bool = False | Use on load clamp item quality rating |
| [`WirelessCraftingRangeOverride`](#wirelesscraftingrangeoverride) | float = 0 | ↑ wireless crafting range override |

## Key details

### `BloodforgeReinforceExtraDurability`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0.3 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ durability from reinforcing
- Raised: Reinforced items gain more durability
- Lowered: Less durability gain
- Note: Reinforced items get (1 + this) × durability.

### `BloodforgeReinforceSpeedMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0.1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ reinforcing speed
- Raised: Reinforcing is faster
- Lowered: Slower
- Note: Repair-speed multiplier while reinforcing at the Bloodforge.

### `ClampItemSpoilingTimes`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: clamp item spoiling times
- False: Off
- Note: Switches on clamping item spoil times.

### `ClampItemStats`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: clamp item stats
- False: Off
- Note: Switches on clamping item stats to ItemStatClamps.

### `CosmoWeaponAmmoReloadAmount`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ ammo per reload
- Raised: More ammo restored per reload
- Lowered: Less
- Note: Cosmo: if > 0, web ammo per reload = min(this, clip size).

### `DinoStackingCheckRadius`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 50
- Confirmed: ✔
- Raising changes: ↑ dino stacking check radius
- Raised: Larger area
- Lowered: Smaller area
- Note: Radius of the creature-stacking check.

### `DinoStackingChecksPerFrame`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 5
- Confirmed: ✗
- Raising changes: ↑ stacking checks per frame
- Raised: Stacking detection catches up faster (more CPU)
- Lowered: Fewer checks per frame

### `DinoStackingMaxOverlap`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 50
- Confirmed: ✗
- Raising changes: ↑ allowed creature overlap
- Raised: More stacked creatures tolerated
- Lowered: Fewer tolerated

### `DisableDinoItemBlacklist`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Dino item blacklist off
- False: Dino item blacklist on

### `EnableDinoStackingDetection`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Dino stacking detection on
- False: Dino stacking detection off

### `ItemStackSizeMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ max stack size
- Raised: Bigger stacks
- Lowered: Smaller stacks (never below 1)
- Note: Max stack = max(1, round(item max x this)) for items without a stack override and a max stack above 1.

### `MaxBlueprintDinoLevel`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 0
- Confirmed: ✗
- Raising changes: ↑ max blueprint dino level
- Raised: Higher limit
- Lowered: Lower limit

### `MaxBlueprintDinoQuality`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 0
- Confirmed: ✗
- Raising changes: ↑ max blueprint dino quality
- Raised: Higher limit
- Lowered: Lower limit

### `MaxBlueprintItemQuality`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 0
- Confirmed: ✗
- Raising changes: ↑ max blueprint item quality
- Raised: Higher limit
- Lowered: Lower limit

### `MaxBlueprintScoutQuality`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 0
- Confirmed: ✗
- Raising changes: ↑ max blueprint scout quality
- Raised: Higher limit
- Lowered: Lower limit

### `MaxCosmoWeaponAmmo`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ max ammo
- Raised: Higher ammo cap
- Lowered: Lower cap
- Note: Cosmo: if > 0, max web ammo = min(this, clip size).

### `MaxTributeItems`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 50
- Confirmed: ✔
- Raising changes: ↑ max tribute items
- Raised: Higher limit
- Lowered: Lower limit
- Note: Passed to the upload-limit check for items.

### `OnLoadItemQualityRatingClamp`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ on load item quality rating clamp
- Raised: Higher limit
- Lowered: Lower limit
- Note: If non-zero (with UseOnLoadClampItemQualityRating), items above this quality are clamped on load.

### `PreventDownloadItems`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Download items blocked
- False: Download items allowed
- Note: When on, item downloads are refused.

### `PreventDroppedItemPhysics`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Dropped item physics blocked
- False: Dropped item physics allowed
- Note: When on, dropped items don't simulate physics.

### `PreventItemTraitEffects`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Item trait effects blocked
- False: Item trait effects allowed
- Note: When on, item traits have no effect.

### `PreventNonClusterCharacterUploadsWithItems`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Non cluster character uploads with items blocked
- False: Non cluster character uploads with items allowed
- Note: When on, survivors carrying items can't be uploaded outside a cluster.

### `PreventUploadItems`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Upload items blocked
- False: Upload items allowed
- Note: When on, item uploads are refused.

### `RandomSupplyCratePoints`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: random supply crate points
- False: Off
- Note: When on, supply crates use random spawn points; off = their fixed points.

### `TributeItemExpirationSeconds`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 86400
- Confirmed: ✔
- Raising changes: ↑ tribute item expiration seconds
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, uploaded items expire after this many seconds.

### `UseOnLoadClampItemQualityRating`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Use on load clamp item quality rating
- False: Don't use on load clamp item quality rating
- Note: When on, item quality is clamped on load (to OnLoadItemQualityRatingClamp).

### `bAllowCustomRecipes`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Custom recipes allowed
- False: Custom recipes not allowed
- Note: Custom-recipe items are only processed (recipe effects applied) when this is on.

### `BloodforgeReinforceExtraDurability` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 0.3
- Confirmed: ✔
- Raising changes: ↑ durability from reinforcing
- Raised: Reinforced items gain more durability
- Lowered: Less durability gain
- Note: Reinforced items get (1 + this) × durability.

### `BloodforgeReinforceSpeedMultiplier` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 0.1
- Confirmed: ✔
- Raising changes: ↑ reinforcing speed
- Raised: Reinforcing is faster
- Lowered: Slower
- Note: Repair-speed multiplier while reinforcing at the Bloodforge.

### `ConfigOverrideItemCraftingCosts`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ConfigItemCraftingCostOverride`](list-settings.md#configoverrideitemcraftingcosts) = (empty)

### `ConfigOverrideItemMaxQuantity`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ConfigMaxItemQuantityOverride`](list-settings.md#configoverrideitemmaxquantity) = (empty)

### `ConfigOverrideSupplyCrateItems`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ConfigSupplyCrateItemsOverride`](list-settings.md#configoverridesupplycrateitems) = (empty)

### `ConfigSettingsModifiedTraitEffectiveness`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: map = (empty)

### `ConfigSettingsModifiedTraitEffectiveness_Key`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: name = —

### `CosmoWeaponAmmoReloadAmount` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: int = 0
- Confirmed: ✔
- Raising changes: ↑ ammo per reload
- Raised: More ammo restored per reload
- Lowered: Less
- Note: Cosmo: if > 0, web ammo per reload = min(this, clip size).

### `CraftingSkillBonusMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ crafting skill bonus
- Raised: More / higher
- Lowered: Less / lower
- Note: Multiplies the crafting-skill stat bonus.

### `CustomRecipeEffectivenessMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✗
- Raising changes: ↑ custom recipe effectiveness
- Raised: More / higher
- Lowered: Less / lower

### `CustomRecipeSkillMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✗
- Raising changes: ↑ custom recipe skill
- Raised: More / stronger
- Lowered: Less / weaker

### `bDisableDefaultMapItemSets`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Default map item sets off
- False: Default map item sets on
- Note: When on, the map's default item sets are not used.

### `bDisableDinoItemBlacklist`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✗
- True: Dino item blacklist off
- False: Dino item blacklist on

### `bDisableLootCrates`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Loot crates off
- False: Loot crates on
- Note: When on, crates are not spawned.

### `bDisableWirelessCrafting`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Wireless crafting off
- False: Wireless crafting on
- Note: When on, wireless crafting (pulling resources from nearby storage) is off.

### `bDisableWirelessCraftingForDinos`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Wireless crafting for dinos off
- False: Wireless crafting for dinos on
- Note: When on, creatures can't craft wirelessly.

### `bDisableWirelessCraftingForPlayers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Wireless crafting for players off
- False: Wireless crafting for players on
- Note: When on, players can't craft wirelessly.

### `ExcludeItemIndices`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of numbers = (empty): One item index per line, for example `ExcludeItemIndices=1234`: that item is left out of supply crates.

### `bForceAllowAscensionItemDownloads`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Allow ascension item downloads forced
- False: Not forced
- Note: When on, ascension items are processed in downloads (allowed).

### `bForceUseInventoryAppends`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ◐
- True: Use inventory appends forced
- False: Not forced
- Note: When on, configured inventory additions are applied.

### `FuelConsumptionIntervalMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ fuel duration
- Raised: Fuel lasts longer
- Lowered: Fuel burns faster

### `GlobalCorpseDecompositionTimeMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ corpse lifetime
- Raised: Corpses last longer
- Lowered: Corpses vanish sooner
- Note: Used only if > 0 (otherwise default); scales corpse lifetime.

### `GlobalItemDecompositionTimeMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ dropped-item lifetime
- Raised: Dropped items last longer
- Lowered: Dropped items vanish sooner
- Note: Used only if > 0 (otherwise default); scales dropped-item lifetime.

### `GlobalPoweredBatteryDurabilityDecreasePerSecond`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 3
- Confirmed: ✔ ×
- Raising changes: ↑ battery drain
- Raised: Batteries drain faster
- Lowered: Drain slower

### `GlobalSpoilingTimeMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ spoil time
- Raised: Items spoil slower
- Lowered: Items spoil faster
- Note: Spoil time = item spoil time x this; used only if > 0.

### `ItemStackSizeMultiplier` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ max stack size
- Raised: Bigger stacks
- Lowered: Smaller stacks (never below 1)
- Note: Max stack = max(1, round(item max x this)) for items without a stack override and a max stack above 1.

### `ItemStatClamps`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int[8] = all 0
- Confirmed: ✔
- Raising changes: ↑ item stat clamps
- Raised: Higher limit
- Lowered: Lower limit
- Note: Per-stat item stat cap; 0 = no clamp.

### `LimitNonPlayerDroppedItemsCount`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✔
- Raising changes: ↑ limit non player dropped items count
- Raised: Higher limit
- Lowered: Lower limit
- Note: Max non-player dropped items within the range.

### `LimitNonPlayerDroppedItemsRange`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ limit non player dropped items range
- Raised: Larger area
- Lowered: Smaller area
- Note: Radius for counting non-player dropped items; 0 = off.

### `MaxCosmoWeaponAmmo` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: int = 0
- Confirmed: ✔
- Raising changes: ↑ max ammo
- Raised: Higher ammo cap
- Lowered: Lower cap
- Note: Cosmo: if > 0, max web ammo = min(this, clip size).

### `MinimumTimebetweeninventoryRetrieval`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 3600
- Confirmed: ✗
- Raising changes: ↑ minimum timebetweeninventory retrieval
- Raised: Higher limit
- Lowered: Lower limit

### `OnLoadItemQualityRatingClamp` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ on load item quality rating clamp
- Raised: Higher limit
- Lowered: Lower limit
- Note: If non-zero (with UseOnLoadClampItemQualityRating), items above this quality are clamped on load.

### `bPreventItemTraitEffects`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Item trait effects blocked
- False: Item trait effects allowed
- Note: When on, item traits have no effect.

### `SingleplayerSettingsCorpseLifespanMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 6
- Confirmed: ✗
- Raising changes: ↑ lifetime
- Raised: Lasts longer
- Lowered: Disappears sooner

### `SupplyCrateLootQualityMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ supply crate loot quality
- Raised: More / higher
- Lowered: Less / lower
- Note: Supply crate quality = the crate's own range × this. Active world buffs that apply to the crate raise it: with bEnableWorldBuffScaling on, × (1 + buff × WorldBuffScalingEfficacy); off, the buff value is added unscaled.

### `UseCorpseLifeSpanMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ corpse lifetime
- Raised: Corpses last longer
- Lowered: Corpses vanish sooner
- Note: Corpse lifetime = species lifetime x this.

### `bUseOnLoadClampItemQualityRating`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Use on load clamp item quality rating
- False: Don't use on load clamp item quality rating
- Note: When on, item quality is clamped on load (to OnLoadItemQualityRatingClamp).

### `WirelessCraftingRangeOverride`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔ lim
- Raising changes: ↑ wireless crafting range override
- Raised: Larger area
- Lowered: Smaller area
