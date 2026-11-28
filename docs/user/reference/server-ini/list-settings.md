# List settings

Applies to server version 98.9 (Steam build 26749470).

These `Game.ini` `[/Script/ShooterGame.ShooterGameMode]` keys take one line
per entry; repeat the key for each entry. Plain lists take `Key=value` (see
their rows); the keys below take one struct per line:

- `(Field=value,Field=value)` is a struct; fields left out keep their default.
- `(value,value)` is a list, and `((...),(...))` a list of structs.
- Strings and class names go in double quotes; class names end in `_C`.
- **Conf.** for fields: ✔ the game's own data uses the field this way;
  blank: the field and its type are exact for this build, and the effect is
  described from its name.

## `CheatTeleportLocations`

Named locations for the admin teleport command. One line per location.

```ini
CheatTeleportLocations=(TeleportName="base",TeleportLocation=(X=42069.0,Y=42069.0,Z=42069.0))
```

### `CheatTeleportLocation`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `TeleportName` | name |  | Name used with the admin teleport command to reach this location. |
| `TeleportLocation` | [`Vector`](#vector) |  | The location, as a vector in world units. |

### `Vector`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `X` | double |  | The X coordinate, in world units (1 unit = 1 cm). |
| `Y` | double |  | The Y coordinate, in world units (1 unit = 1 cm). |
| `Z` | double |  | The Z coordinate, in world units (1 unit = 1 cm). |

## `ConfigAddNPCSpawnEntriesContainer`, `ConfigOverrideNPCSpawnEntriesContainer`, `ConfigSubtractNPCSpawnEntriesContainer`

Change a spawn table: the weighted list of creature groups a spawn zone picks from, with per-creature caps. Each line names one table by class name and applies to every zone that uses it. Existing wild creatures stay; new spawns follow the change.

`ConfigAddNPCSpawnEntriesContainer`: Adds the listed entries and caps to the table; its own entries stay.

```ini
ConfigAddNPCSpawnEntriesContainer=(NPCSpawnEntriesContainerClassString="DinoSpawnEntries_Ragnarok_Jungle_C",NPCSpawnEntries=((AnEntryName="Rex",EntryWeight=0.03,NPCsToSpawnStrings=("Rex_Character_BP_C"))),NPCSpawnLimits=((NPCClassString="Rex_Character_BP_C",MaxPercentageOfDesiredNumToAllow=0.05)))
```

`ConfigOverrideNPCSpawnEntriesContainer`: Replaces the table's entries and caps with the listed ones; anything not listed stops spawning from that table.

```ini
ConfigOverrideNPCSpawnEntriesContainer=(NPCSpawnEntriesContainerClassString="DinoSpawnEntriesMountain_Generic_C",NPCSpawnEntries=((AnEntryName="Raptors",EntryWeight=0.6,NPCsToSpawnStrings=("Raptor_Character_BP_C","Raptor_Character_BP_C"),NPCsToSpawnPercentageChance=(1.0,0.5)),(AnEntryName="Rex",EntryWeight=0.4,NPCsToSpawnStrings=("Rex_Character_BP_C"))),NPCSpawnLimits=((NPCClassString="Rex_Character_BP_C",MaxPercentageOfDesiredNumToAllow=0.1)))
```

`ConfigSubtractNPCSpawnEntriesContainer`: Removes the table's entries that spawn the listed classes, and the listed caps.

```ini
ConfigSubtractNPCSpawnEntriesContainer=(NPCSpawnEntriesContainerClassString="DinoSpawnEntries_Ragnarok_Jungle_C",NPCSpawnEntries=((NPCsToSpawnStrings=("Carno_Character_BP_C"))),NPCSpawnLimits=((NPCClassString="Carno_Character_BP_C")))
```

### `ConfigNPCSpawnEntriesContainer`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `NPCSpawnEntriesContainerClassString` | string |  | Class name of the spawn table to change, with the `_C` suffix (for example `DinoSpawnEntriesMountain_Generic_C`). Every spawn zone that uses this table is affected. |
| `NPCSpawnEntries` | list of [`NPCSpawnEntry`](#npcspawnentry) |  | The spawn entries to add, replace or remove: a list of `NPCSpawnEntry` structs. |
| `NPCSpawnLimits` | list of [`NPCSpawnLimit`](#npcspawnlimit) |  | Per-creature caps for the table: a list of `NPCSpawnLimit` structs. |

### `NPCSpawnEntry`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `AnEntryName` | string | ✔ | A label for the entry; it has no effect on spawning. |
| `NPCsToSpawn` | list of classes | ✔ | The creature classes the entry spawns as one group, as class references. The first one always spawns; the others follow `NPCsToSpawnPercentageChance`. |
| `NPCsToSpawnStrings` | list of strings |  | The same as `NPCsToSpawn`, given as class names (for example `"Rex_Character_BP_C"`). This is the form to use in the INI file. |
| `NPCRandomSpawnClassWeights` | list of [`ClassRemappingWeight`](#classremappingweight) | ✔ | Swaps a spawned class for others by weight, for example turning a small share of Rexes into alpha Rexes: a list of `ClassRemappingWeight` structs. |
| `NPCsSpawnOffsets` | list of [`Vector`](#vector) | ✔ | Where each group member spawns relative to the spawn point, in world units (1 unit = 1 cm); one vector per member, in the same order as the classes. |
| `NPCsToSpawnPercentageChance` | list of floats | ✔ | Chance from 0 to 1 that each group member spawns, in the same order as the classes; for example `(1.0,0.5)` spawns a second creature half the time. |
| `NPCMinLevelOffset` | list of floats |  | Per group member: a value added to the minimum wild level the creature can spawn at, in the same order as the classes. |
| `NPCMaxLevelOffset` | list of floats |  | Per group member: a value added to the maximum wild level the creature can spawn at, in the same order as the classes. |
| `NPCMinLevelMultiplier` | list of floats |  | Per group member: a value multiplying the minimum wild level the creature can spawn at, in the same order as the classes. |
| `NPCMaxLevelMultiplier` | list of floats |  | Per group member: a value multiplying the maximum wild level the creature can spawn at, in the same order as the classes. |
| `bAddLevelOffsetBeforeMultiplier` | bool |  | When true, the level offsets are added before the level multipliers are applied; otherwise after. |
| `NPCOverrideLevel` | list of bytes |  | Per group member: a fixed level for the creature instead of a random one, in the same order as the classes. |
| `ExtentCheck` | [`Vector`](#vector) |  | Size of the free space the group needs at the spawn point, as a vector in world units. |
| `GroupSpawnOffset` | [`Vector`](#vector) |  | Offset of the whole group from the spawn point, as a vector in world units. |
| `EntryWeight` | float | ✔ | Relative chance this entry is picked when the zone spawns: an entry with weight 0.2 is picked twice as often as one with 0.1. |
| `ManualSpawnPointSpreadRadius` | float |  | How far apart the group members spread around the spawn point, in world units. |
| `WaterOnlySpawnMinimumWaterHeight` | float |  | For water creatures: the minimum water depth the entry needs, in world units. |
| `MaximumWaterHeight` | float |  | For water creatures: the maximum water depth the entry spawns in, in world units; 0 for no maximum. |
| `ColorSets` | class |  | A color-set class that overrides the colors of the spawned creatures. |
| `NPCDifficultyLevelRanges` | list of [`NPCDifficultyLevelRange`](#npcdifficultylevelrange) |  | Level ranges per game difficulty for the spawned creatures: a list of `NPCDifficultyLevelRange` structs. |
| `LevelDifficultyTestOverride` | float |  | Overrides the difficulty value used to pick the level range; -1 uses the server's difficulty. |
| `SpawnMinDistanceFromStructuresMultiplier` | float |  | Multiplies the minimum distance this entry keeps from structures when spawning; 0 uses the default. |
| `SpawnMinDistanceFromPlayersMultiplier` | float |  | Multiplies the minimum distance this entry keeps from players when spawning; 0 uses the default. |
| `SpawnMinDistanceFromTamedDinosMultiplier` | float |  | Multiplies the minimum distance this entry keeps from tamed creatures when spawning; 0 uses the default. |
| `RandGroupSpawnOffsetZMin` | float |  | Lowest random height offset added to the group's spawn point, in world units. |
| `RandGroupSpawnOffsetZMax` | float |  | Highest random height offset added to the group's spawn point, in world units. |
| `EscortClass` | class |  | A creature class that spawns alongside the group as an escort. |

### `ClassRemappingWeight`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `FromClass` | class | ✔ | The class to swap when the entry spawns it. |
| `ToClasses` | list of classes | ✔ | The classes it can become; a class may list itself to stay unchanged. |
| `Weights` | list of floats | ✔ | Relative weight of each class in `ToClasses`, in the same order: weights `(1.0,0.02)` keep the class about 98% of the time. |
| `ActiveEvent` | name |  | Name of the event during which the swap applies; `None` for always. |
| `bExactMatch` | bool |  | When true, only the exact class matches `FromClass`, not classes derived from it. |

### `NPCDifficultyLevelRange`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `EnemyLevelsMin` | list of floats |  | Minimum levels, one per difficulty in `GameDifficulties`. |
| `EnemyLevelsMax` | list of floats |  | Maximum levels, one per difficulty in `GameDifficulties`. |
| `GameDifficulties` | list of floats |  | The difficulty values the level ranges apply to. |

### `NPCSpawnLimit`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `NPCClass` | class | ✔ | The creature class the cap applies to, as a class reference. |
| `NPCClassString` | string |  | The same as `NPCClass`, given as a class name. This is the form to use in the INI file. |
| `MaxPercentageOfDesiredNumToAllow` | float | ✔ | Most of a zone's creatures that may be this class, from 0 to 1: 0.1 allows at most a tenth of the zone's creatures. |

## `ConfigOverrideItemCraftingCosts`

Replaces an item's crafting recipe. One line per item.

```ini
ConfigOverrideItemCraftingCosts=(ItemClassString="PrimalItem_WeaponMetalHatchet_C",BaseCraftingResourceRequirements=((ResourceItemTypeString="PrimalItemResource_Wood_C",BaseResourceRequirement=1.0,bCraftingRequireExactResourceType=false),(ResourceItemTypeString="PrimalItemResource_MetalIngot_C",BaseResourceRequirement=1.0,bCraftingRequireExactResourceType=false)))
```

### `ConfigItemCraftingCostOverride`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `ItemClassString` | string |  | Class name of the item whose recipe changes, with the `_C` suffix (for example `PrimalItem_WeaponMetalHatchet_C`). |
| `BaseCraftingResourceRequirements` | list of [`ConfigCraftingResourceRequirement`](#configcraftingresourcerequirement) |  | The new recipe: a list of `ConfigCraftingResourceRequirement` structs, which replaces the item's whole recipe. |

### `ConfigCraftingResourceRequirement`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `BaseResourceRequirement` | float |  | How many of the resource one craft needs. |
| `ResourceItemTypeString` | string |  | Class name of the resource item, with the `_C` suffix (for example `PrimalItemResource_Wood_C`). |
| `bCraftingRequireExactResourceType` | bool |  | When true, only that exact resource counts; otherwise resources that can stand in for it count too. |

## `ConfigOverrideItemMaxQuantity`

Sets an item's stack size. One line per item.

```ini
ConfigOverrideItemMaxQuantity=(ItemClassString="PrimalItemResource_Stone_C",Quantity=(MaxItemQuantity=1000,bIgnoreMultiplier=true))
```

### `ConfigMaxItemQuantityOverride`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `ItemClassString` | string |  | Class name of the item whose stack size changes, with the `_C` suffix. |
| `Quantity` | [`MaxItemQuantityOverride`](#maxitemquantityoverride) |  | The new stack size: a `MaxItemQuantityOverride` struct. |

### `MaxItemQuantityOverride`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `MaxItemQuantity` | int |  | Most of the item one stack can hold. |
| `bIgnoreMultiplier` | bool |  | When true, `ItemStackSizeMultiplier` does not apply to this item, so the stack size is exactly `MaxItemQuantity`. |

## `ConfigOverrideSupplyCrateItems`

Replaces or extends the loot of a supply crate, beacon or other loot source. One line per crate class.

```ini
ConfigOverrideSupplyCrateItems=(SupplyCrateClassString="SupplyCrate_Level03_C",MinItemSets=1,MaxItemSets=1,NumItemSetsPower=1,bSetsRandomWithoutReplacement=true,ItemSets=((MinNumItems=2,MaxNumItems=3,NumItemsPower=1.0,SetWeight=1.0,bItemsRandomWithoutReplacement=true,ItemEntries=((EntryWeight=1.0,ItemClassStrings=("PrimalItemResource_MetalIngot_C"),ItemsWeights=(1.0),MinQuantity=10,MaxQuantity=20,MinQuality=1.0,MaxQuality=1.0,bForceBlueprint=false,ChanceToBeBlueprintOverride=0.0)))))
```

### `ConfigSupplyCrateItemsOverride`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `SupplyCrateClassString` | string |  | Class name of the supply crate or loot source to change, with the `_C` suffix (for example `SupplyCrate_Level03_C`). |
| `MinItemSets` | int |  | Fewest item sets the crate rolls. |
| `MaxItemSets` | int |  | Most item sets the crate rolls. |
| `NumItemSetsPower` | int |  | Shapes the roll between `MinItemSets` and `MaxItemSets`, as a whole number: 1 is even; higher values favour fewer sets. |
| `bSetsRandomWithoutReplacement` | bool |  | When true, an item set is rolled at most once per crate. |
| `ItemSets` | list of [`SupplyCrateItemSet`](#supplycrateitemset) |  | The crate's item sets: a list of `SupplyCrateItemSet` structs. |
| `bAppendItemSets` | bool |  | When true, the item sets are added to the crate's own; otherwise they replace them. |
| `bAppendPreventIncreasingMinMaxItemSets` | bool |  | With `bAppendItemSets`, keeps the crate's own minimum and maximum set counts instead of raising them for the added sets. |

### `SupplyCrateItemSet`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `SetName` | string |  | A label for the set; it has no effect on loot. |
| `ItemEntries` | list of [`SupplyCrateItemEntry`](#supplycrateitementry) | ✔ | The set's possible items: a list of `SupplyCrateItemEntry` structs, picked by their `EntryWeight`. |
| `MinNumItems` | float |  | Fewest entries the set gives each time it is rolled. |
| `MaxNumItems` | float | ✔ | Most entries the set gives each time it is rolled. |
| `NumItemsPower` | float |  | Shapes the roll between `MinNumItems` and `MaxNumItems`: 1 is even; higher values favour fewer items. |
| `SetWeight` | float |  | Relative chance this set is picked among the crate's sets. |
| `bItemsRandomWithoutReplacement` | bool |  | When true, an entry is given at most once per roll of the set. |
| `ItemSetOverride` | class |  | A loot-set class whose contents replace this set's entries. |

### `SupplyCrateItemEntry`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `ItemEntryName` | string | ✔ | A label for the entry; it has no effect on loot. |
| `EntryWeight` | float | ✔ | Relative chance this entry is picked within its set: 0.8 is picked eight times as often as 0.1. |
| `Items` | list of classes | ✔ | The item classes the entry can give, as class references; one is picked by `ItemsWeights`. |
| `ItemClassStrings` | list of strings |  | The same as `Items`, given as class names (for example `"PrimalItemResource_Crystal_C"`). This is the form to use in the INI file. |
| `ItemsWeights` | list of floats | ✔ | Relative weight of each item in `Items` or `ItemClassStrings`, in the same order. |
| `ItemQuantityOverrides` | list of ints |  | A fixed quantity per item, in the same order as the items, instead of the quantity range. |
| `MinQuantity` | float | ✔ | Fewest of the item the entry gives. |
| `MaxQuantity` | float | ✔ | Most of the item the entry gives. |
| `bApplyQuantityToSingleItem` | bool |  | When true, the quantity is the stack size of one item; otherwise that many separate items are given. |
| `QuantityPower` | float |  | Shapes the roll between `MinQuantity` and `MaxQuantity`: 1 is even; higher values favour smaller amounts. |
| `MinRandomQuality` | float |  | Lowest random quality roll for the item. |
| `MinQuality` | float |  | Lowest quality of the item. |
| `MaxQuality` | float |  | Highest quality of the item. |
| `QualityPower` | float |  | Shapes the roll between `MinQuality` and `MaxQuality`: 1 is even; higher values favour lower quality. |
| `bForceBlueprint` | bool |  | When true, the item is always given as a blueprint. |
| `bForcePreventGrinding` | bool |  | When true, the item cannot be ground up for resources. |
| `ChanceToBeBlueprintOverride` | float |  | Chance from 0 to 1 that the item is a blueprint, replacing the item's own chance; 0 keeps the item's own. |
| `ItemStatClampsMultiplier` | float |  | Multiplies the item stat limits the server applies to this entry's items; 0 keeps the normal limits. |
| `ChanceToActuallyGiveItem` | float |  | Chance from 0 to 1 that the entry gives anything once picked. |
| `RequiresMinQuality` | float |  | The entry is used only when the roll's quality is at least this value. |
| `bIgnoreQuantityMultipliers` | bool |  | When true, server quantity multipliers do not change the amount the entry gives. |

## `ClassMultiplier` keys

One multiplier for one class, one line per class. Each key applies the multiplier to a different value.

`DinoClassDamageMultipliers`: Multiplies the damage dealt by wild creatures of the class.

```ini
DinoClassDamageMultipliers=(ClassName="Rex_Character_BP_C",Multiplier=0.8)
```

`DinoClassResistanceMultipliers`: Multiplies the damage taken by wild creatures of the class (above 1 = more damage).

```ini
DinoClassResistanceMultipliers=(ClassName="Rex_Character_BP_C",Multiplier=1.2)
```

`DinoClassSpeedMultipliers`: Multiplies the movement speed of wild creatures of the class.

```ini
DinoClassSpeedMultipliers=(ClassName="Raptor_Character_BP_C",Multiplier=0.9)
```

`DinoClassStaminaMultipliers`: Multiplies the stamina of wild creatures of the class.

```ini
DinoClassStaminaMultipliers=(ClassName="Raptor_Character_BP_C",Multiplier=1.5)
```

`HarvestResourceItemAmountClassMultipliers`: Multiplies how much of one resource item harvesting gives.

```ini
HarvestResourceItemAmountClassMultipliers=(ClassName="PrimalItemResource_Thatch_C",Multiplier=2.0)
```

`TamedDinoClassDamageMultipliers`: Multiplies the damage dealt by tamed creatures of the class.

```ini
TamedDinoClassDamageMultipliers=(ClassName="Rex_Character_BP_C",Multiplier=1.1)
```

`TamedDinoClassResistanceMultipliers`: Multiplies the damage taken by tamed creatures of the class (below 1 = tougher).

```ini
TamedDinoClassResistanceMultipliers=(ClassName="Rex_Character_BP_C",Multiplier=0.9)
```

`TamedDinoClassSpeedMultipliers`: Multiplies the movement speed of tamed creatures of the class.

```ini
TamedDinoClassSpeedMultipliers=(ClassName="Argent_Character_BP_C",Multiplier=1.2)
```

`TamedDinoClassStaminaMultipliers`: Multiplies the stamina of tamed creatures of the class.

```ini
TamedDinoClassStaminaMultipliers=(ClassName="Argent_Character_BP_C",Multiplier=1.5)
```

### `ClassMultiplier`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `ClassName` | string |  | Class name the multiplier applies to, with the `_C` suffix (a creature or an item, depending on the key). |
| `Multiplier` | float |  | The multiplier: 1 changes nothing, 2 doubles the value the key names, 0.5 halves it. |

## `DinoSpawnWeightMultipliers`

Makes one creature more or less likely to spawn on every spawn table, and optionally replaces its cap. One line per creature.

```ini
DinoSpawnWeightMultipliers=(DinoNameTag=Rex,SpawnWeightMultiplier=0.5,OverrideSpawnLimitPercentage=true,SpawnLimitPercentage=0.05)
```

### `DinoSpawnWeightMultiplier`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `DinoNameTag` | name |  | The creature's name tag (for example `Rex`, `Raptor`), not its class name; it matches every variant with that tag. |
| `SpawnWeightMultiplier` | float |  | Multiplies the pick weight of every spawn entry for this creature, on every spawn table: 2 picks it twice as often, 0 stops it spawning. |
| `OverrideSpawnLimitPercentage` | bool |  | When true, `SpawnLimitPercentage` replaces the creature's cap from the spawn tables. |
| `SpawnLimitPercentage` | float |  | The replacement cap, from 0 to 1: the most of a zone's creatures that may be this creature. |

## `EngramEntryAutoUnlocks`

Learns an engram automatically when a player reaches a level. One line per engram.

```ini
EngramEntryAutoUnlocks=(EngramClassName="EngramEntry_Campfire_C",LevelToAutoUnlock=1)
```

### `EngramEntryAutoUnlock`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `EngramClassName` | string |  | Class name of the engram, with the `_C` suffix. |
| `LevelToAutoUnlock` | int |  | Player level at which the engram is learned automatically, without spending points. |

## `LevelExperienceRampOverrides`

Sets the experience needed for every level. The first line applies to players and the second to tamed creatures; the number of values sets the maximum level.

```ini
LevelExperienceRampOverrides=(ExperiencePointsForLevel[0]=10,ExperiencePointsForLevel[1]=30,ExperiencePointsForLevel[2]=60)
```

### `LevelExperienceRamp`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `ExperiencePointsForLevel` | list of floats |  | Total experience needed for each level, one value per level, written as `ExperiencePointsForLevel[N]=value` with `N` from 0 (the experience to reach level 2). |

## `NPCReplacements`

Replaces one creature class with another wherever it would spawn, or stops it spawning. One line per class.

```ini
NPCReplacements=(FromClassName="MegaRex_Character_BP_C",ToClassName="Rex_Character_BP_C")
```

### `ClassNameReplacement`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `FromClassName` | string |  | Class name of the creature to replace, with the `_C` suffix. |
| `ToClassName` | string |  | Class name of the creature that spawns instead; an empty string stops the class from spawning. |

## `OverrideEngramEntries`, `OverrideNamedEngramEntries`

Change one engram: its cost, level requirement, prerequisites or visibility. One line per engram.

`OverrideEngramEntries`: Names the engram by `EngramIndex`.

```ini
OverrideEngramEntries=(EngramIndex=0,EngramHidden=false,EngramPointsCost=2,EngramLevelRequirement=1,RemoveEngramPreReq=false)
```

`OverrideNamedEngramEntries`: Names the engram by `EngramClassName`; the index can change between game updates, the class name does not.

```ini
OverrideNamedEngramEntries=(EngramClassName="EngramEntry_StoneHatchet_C",EngramHidden=false,EngramPointsCost=2,EngramLevelRequirement=1,RemoveEngramPreReq=false)
```

### `EngramEntryOverride`

| Field | Type | Conf. | Effect |
|---|---|---|---|
| `EngramClassName` | string |  | Class name of the engram, with the `_C` suffix (for example `EngramEntry_StoneHatchet_C`). Used by `OverrideNamedEngramEntries`. |
| `EngramIndex` | int |  | Index of the engram in the engram list. Used by `OverrideEngramEntries`. |
| `EngramHidden` | bool |  | When true, the engram is hidden and cannot be learned. |
| `EngramPointsCost` | int |  | Engram points it costs to learn. |
| `EngramLevelRequirement` | int |  | Player level needed to learn it. |
| `RemoveEngramPreReq` | bool |  | When true, the engrams it normally requires first are no longer required. |
