# Server INI Settings

Every setting the ARK: Survival Ascended dedicated server reads from
`GameUserSettings.ini` `[ServerSettings]` and `Game.ini`
`[/Script/ShooterGame.ShooterGameMode]`, with its default and what it does.
It includes settings ARK never writes to the INI files. Applies to server
version 98.9 (Steam build 26749470); settings can appear or disappear with ARK
updates.

How to change a setting: [Edit server INI files](../../how-to/edit-ini.md).

## Reading this reference

- Settings are grouped by topic. Each topic has a table for
  `GameUserSettings.ini` (GUS) `[ServerSettings]` and one for `Game.ini`
  `[/Script/ShooterGame.ShooterGameMode]`; the table heading names the file
  and section the keys go in.
- **Conf.** says how well the effect is confirmed:
  - ✔: confirmed; **Notes** describe the details.
  - ✔ × / ✔ ÷: the value multiplies / divides the quantity the name
    describes, so the raise/lower direction is confirmed.
  - ✔ lim: confirmed as a cap, threshold or duration.
  - ◐: partly confirmed; **Notes** say what is known.
  - ○: the switch is used, but its exact effect is not confirmed.
  - ✗: no use found; the setting may have no effect in this build.
  - blank: strings, lists and structs.
- **Type = default**: the value type and the default when the key is absent.
  `—` = default unknown.
- **Written** (GUS only): ARK writes the key to `GameUserSettings.ini` on
  first start. Keys without it are still read; add them yourself.
- **Raising changes**: what goes up when the value is raised; `switch` for
  on/off keys. **Raised / True** and **Lowered / False**: the effect of each
  direction. For rows not marked ✔, this text is based on the key's name.
- **†**: the key has a note in the **Notes** list under its table (click the
  † to jump to it): special
  values (for example "0 = no limit"), inverted switches and other details.
- **Load test**: every number and on/off key was set to a non-default value
  on a test server and confirmed to load from the file and section shown,
  unless its Notes say otherwise. Strings and lists were not tested.
- "(also GUS)" marks Game.ini keys that are also read from GUS
  `[ServerSettings]`. The GUS value always wins: if the key is missing from
  `GameUserSettings.ini`, its GUS default replaces the Game.ini value. Set
  these keys in `GameUserSettings.ini`.
- `RCONEnabled`, `RCONPort`, `ServerAdminPassword` and `ServerPassword` are
  rewritten from the environment on every start
  ([managed keys](../../how-to/edit-ini.md#keys-managed-from-the-environment)).
- Servers flagged as official ignore several of these settings: they force
  `ItemStackSizeMultiplier` 1, `MaxTamedDinos` 5000, `TheMaxStructuresInRange`
  10500, and their own tame-limit and buried-treasure timers.

## Reading the multipliers

Most multipliers are "higher = more or faster". These are inverted or easy
to misread:

| Key | Higher value means | For easier/faster |
|---|---|---|
| `PlayerResistanceMultiplier`, `DinoResistanceMultiplier`, `StructureResistanceMultiplier` | takes **more** damage (multiplies incoming damage) | below 1.0 |
| `MatingIntervalMultiplier`, `LayEggIntervalMultiplier`, `PoopIntervalMultiplier` | longer wait between events | lower |
| `BabyCuddleIntervalMultiplier` | longer gap between imprint cuddles | lower, in step with `BabyMatureSpeedMultiplier` |
| `ResourcesRespawnPeriodMultiplier` | resources respawn slower | lower |
| `PassiveTameIntervalMultiplier` | longer between passive-tame feedings | lower |
| `*DrainMultiplier`, `BabyFoodConsumptionSpeedMultiplier`, `CropDecaySpeedMultiplier` | drains or decays faster | lower |
| `FuelConsumptionIntervalMultiplier`, `GlobalSpoilingTimeMultiplier`, `*DecompositionTimeMultiplier`, `*DecayPeriodMultiplier` | things last **longer** | higher |
| `HarvestHealthMultiplier` | nodes have more HP (more hits, more total yield) | higher |

`PerLevelStatsMultiplier_*[N]` (Game.ini): a value of 0 is treated as 1.0.
Several other multipliers are used
only when greater than 0 and otherwise fall back to the default (see their
**Notes**); a 0 default does not necessarily mean "off".
The stat index `N` is 0 health, 1 stamina, 2 torpidity, 3 oxygen, 4 food,
5 water, 6 temperature, 7 weight, 8 melee damage, 9 movement speed,
10 fortitude, 11 crafting speed.


## Settings by topic

246 `GameUserSettings.ini` `[ServerSettings]` keys (45 written by ARK) and
268 `Game.ini` `[/Script/ShooterGame.ShooterGameMode]` keys, grouped by what they affect.
Each topic lists its `GameUserSettings.ini` keys first, then its `Game.ini` keys.
Game.ini array keys take one line per element (`Key[N]=value`); `list` keys
take one line per entry, repeating the key: `Key=value` for plain lists and
`Key=(...)` for structs, described in [List settings](list-settings.md).

- [Server, mods & URLs](server-mods-urls.md) (20 + 1)
- [Cryopods & companions](cryopods-companions.md) (17 + 11)
- [Breeding & imprinting](breeding-imprinting.md) (6 + 17)
- [Taming & tame limits](taming-tame-limits.md) (11 + 9)
- [XP & levels](xp-levels.md) (3 + 33)
- [PvP / PvE rules](pvp-pve-rules.md) (20 + 18)
- [Decay & auto-destroy](decay-auto-destroy.md) (7 + 4)
- [Structures & building](structures-building.md) (40 + 46)
- [Harvesting & resources](harvesting-resources.md) (7 + 10)
- [Items, crafting & loot](items-crafting-loot.md) (26 + 39)
- [Creatures, spawns & stats](creatures-spawns-stats.md) (27 + 33)
- [Transfers & cluster](transfers-cluster.md) (11 + 2)
- [Tribes & players](tribes-players.md) (10 + 11)
- [Chat, UI & admin](chat-ui-admin.md) (27 + 13)
- [World, time & events](world-time-events.md) (8 + 6)
- [Missions, outposts & hexagons](missions-outposts-hexagons.md) (6 + 15)

All keys, alphabetically: [Key index](#key-index).

## Key index

| Key | File | Page |
|---|---|---|
| `ActiveEvent` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `ActiveMapMod` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `ActiveMods` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `ActiveTotalConversion` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `AdminListURL` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `AdminLogging` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `AllowAnyoneBabyImprintCuddle` | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| `AllowBunkerModulesAboveGround` | GUS | [Structures & building](structures-building.md) |
| `bAllowBunkerModulesAboveGround` | Game.ini | [Structures & building](structures-building.md) |
| `AllowBunkerModulesInPreventionZones` | GUS | [Structures & building](structures-building.md) |
| `bAllowBunkerModulesInPreventionZones` | Game.ini | [Structures & building](structures-building.md) |
| `AllowBunkersInPreventionZones` | GUS | [Structures & building](structures-building.md) |
| `bAllowBunkersInPreventionZones` | Game.ini | [Structures & building](structures-building.md) |
| `AllowCaveBuildingPvE` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `AllowCaveBuildingPvP` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bAllowChatFromDeadNonAdmins` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `AllowCrateSpawnsOnTopOfStructures` | GUS | [Structures & building](structures-building.md) |
| `AllowCryoFridgeOnSaddle` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `bAllowCryoFridgeOnSaddle` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `bAllowCustomRecipes` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `AllowDeprecatedStructures` | GUS | [Structures & building](structures-building.md) |
| `AllowDinoAIInsideBunkers` | GUS | [Structures & building](structures-building.md) |
| `bAllowDinoAIInsideBunkers` | Game.ini | [Structures & building](structures-building.md) |
| `bAllowDisablingSpectator` | Game.ini | [Tribes & players](tribes-players.md) |
| `AllowFlyerCarryPvE` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bAllowFlyerSpeedLeveling` | Game.ini | [XP & levels](xp-levels.md) |
| `AllowFlyingStaminaRecovery` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `AllowHideDamageSourceFromLogs` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `AllowHitMarkers` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `AllowMultipleAttachedC4` | GUS | [Structures & building](structures-building.md) |
| `bAllowPlatformSaddleMultiFloors` | Game.ini | [Structures & building](structures-building.md) |
| `AllowRaidDinoFeeding` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `AllowRidingDinosInsideBunkers` | GUS | [Structures & building](structures-building.md) |
| `bAllowRidingDinosInsideBunkers` | Game.ini | [Structures & building](structures-building.md) |
| `AllowSharedConnections` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `bAllowSpeedLeveling` | Game.ini | [XP & levels](xp-levels.md) |
| `AllowTekSuitPowersInGenesis` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `AllowTeslaCoilCaveBuildingPVP` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bAllowTeslaCoilCaveBuildingPVP` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `AllowThirdPersonPlayer` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `bAllowUnclaimDinos` | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| `bAllowUnlimitedRespecs` | Game.ini | [XP & levels](xp-levels.md) |
| `AllowVariantDinoPacks` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bAllowVariantDinoPacks` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `AlphaKillXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `AlwaysAllowStructurePickup` | GUS | [Structures & building](structures-building.md) |
| `AlwaysNotifyPlayerLeft` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `AnchoredVesselCheckRadius` | GUS | [Structures & building](structures-building.md) |
| `ArmadoggoDeathCooldown` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `ArmadoggoDeathCooldown` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `AutoCreateTribes` | GUS | [Tribes & players](tribes-players.md) |
| `AutoDestroyDecayedDinos` | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| `AutoDestroyOldStructuresMultiplier` | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| `AutoPvEStartTimeSeconds` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `AutoPvEStopTimeSeconds` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `bAutoPvETimer` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `bAutoPvEUseSystemTime` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `AutoRestartIntervalSeconds` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `AutoSavePeriodMinutes` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `bAutoUnlockAllEngrams` | Game.ini | [XP & levels](xp-levels.md) |
| `BabyCuddleGracePeriodMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `BabyCuddleIntervalMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `BabyCuddleLoseImprintQualitySpeedMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `BabyFoodConsumptionSpeedMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `BabyImprintAmountMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `BabyImprintingStatScaleMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `BabyMatureSpeedMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `BadWordListURL` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `BadWordWhiteListURL` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `BanListURL` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `BaseHexagonRewardMultiplier` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `BaseTemperatureMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `BGOverridePath` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `BloodforgeReinforceExtraDurability` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `BloodforgeReinforceExtraDurability` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `BloodforgeReinforceResourceCostMultiplier` | GUS | [Harvesting & resources](harvesting-resources.md) |
| `BloodforgeReinforceResourceCostMultiplier` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `BloodforgeReinforceSpeedMultiplier` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `BloodforgeReinforceSpeedMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `BossKillXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `BunkerUnderHPThresholdDmgMultiplier` | GUS | [Structures & building](structures-building.md) |
| `BunkerUnderHPThresholdDmgMultiplier` | Game.ini | [Structures & building](structures-building.md) |
| `CaveKillXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `ChatLogFileSplitIntervalSeconds` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `ChatLogFlushIntervalSeconds` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `ChatLogMaxAgeInDays` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `CheatTeleportLocations` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `bCheckSoftTameLimitOnTick` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `CheckSoftTameLimitOnTick` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `CityOutpostAllowMaxStructuresNearby` | Game.ini | [Structures & building](structures-building.md) |
| `ClampItemSpoilingTimes` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `ClampItemStats` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `ClampResourceHarvestDamage` | GUS | [Harvesting & resources](harvesting-resources.md) |
| `ClassLiveTunableConfigUrl` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `CompanionsDeathCooldown` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CompanionsDeathCooldown` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `ConfigAddNPCSpawnEntriesContainer` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `ConfigOverrideItemCraftingCosts` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `ConfigOverrideItemMaxQuantity` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `ConfigOverrideNPCSpawnEntriesContainer` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `ConfigOverrideSupplyCrateItems` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `ConfigSettingsModifiedTraitEffectiveness` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `ConfigSettingsModifiedTraitEffectiveness_Key` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `ConfigSubtractNPCSpawnEntriesContainer` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `CosmeticWhitelistOverride` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `CosmoWeaponAmmoReloadAmount` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `CosmoWeaponAmmoReloadAmount` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `CraftingSkillBonusMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `CraftXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `CropDecaySpeedMultiplier` | Game.ini | [Decay & auto-destroy](decay-auto-destroy.md) |
| `CropGrowthSpeedMultiplier` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `CropPlotStackLimit` | Game.ini | [Structures & building](structures-building.md) |
| `CrossARKAllowForeignDinoDownloads` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `CryoHospitalHoursToDrainTorpor` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CryoHospitalHoursToDrainTorpor` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `CryoHospitalHoursToRegenFood` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CryoHospitalHoursToRegenFood` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `CryoHospitalHoursToRegenHP` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CryoHospitalHoursToRegenHP` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `CryoHospitalMatingCooldownReduction` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CryoHospitalMatingCooldownReduction` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `CryopodFridgeCooldownTime` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CryopodFridgeCooldownTime` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `CryopodNerfDamageMult` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CryopodNerfDuration` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CryopodNerfIncomingDamageMult` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CryopodNerfIncomingDamageMultPercent` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `CustomDynamicConfigUrl` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `CustomDynamicUndermeshConfigUrl` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `CustomLiveTuningUrl` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `CustomRecipeEffectivenessMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `CustomRecipeSkillMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `DayCycleSpeedScale` | GUS | [World, time & events](world-time-events.md) |
| `DayTimeSpeedScale` | GUS | [World, time & events](world-time-events.md) |
| `DestroyTamesOverLevelClamp` | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| `DestroyTamesOverTheSoftTameLimit` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `DestroyUnconnectedWaterPipes` | GUS | [Structures & building](structures-building.md) |
| `DifficultyOffset` | GUS | [XP & levels](xp-levels.md) |
| `DinoCharacterFoodDrainMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoCharacterHealthRecoveryMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoCharacterStaminaDrainMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoClassDamageMultipliers` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoClassResistanceMultipliers` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoClassSpeedMultipliers` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoClassStaminaMultipliers` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoCountMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoDamageMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoHairGrowthSpeedMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoHarvestingDamageMultiplier` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `DinoResistanceMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoSpawnWeightMultipliers` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DinoStackingCheckRadius` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `DinoStackingChecksPerFrame` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `DinoStackingMaxOverlap` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `DinoTurretDamageMultiplier` | Game.ini | [Structures & building](structures-building.md) |
| `bDisableBuffSavePlayerDataOnSaveWorld` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `DisableBurrowDecayTimers` | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| `bDisableBurrowDecayTimers` | Game.ini | [Decay & auto-destroy](decay-auto-destroy.md) |
| `DisableCryopodEnemyCheck` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `bDisableCryopodEnemyCheck` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `DisableCryopodFridgeRequirement` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `bDisableCryopodFridgeRequirement` | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| `bDisableCustomFoldersInTributeInventories` | Game.ini | [Transfers & cluster](transfers-cluster.md) |
| `bDisableDefaultDinoTaming` | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| `bDisableDefaultMapItemSets` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `bDisableDinoDecayClaiming` | Game.ini | [Decay & auto-destroy](decay-auto-destroy.md) |
| `DisableDinoDecayPvE` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `DisableDinoItemBlacklist` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `bDisableDinoItemBlacklist` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `bDisableDinoRiding` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bDisableDinoTaming` | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| `bDisableFriendlyFire` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `bDisableGenesisMissions` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `DisableGeneTraits` | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| `bDisableHexagonStore` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `DisableImprintDinoBuff` | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| `bDisableLootCrates` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `bDisableNonTribePinAccess` | Game.ini | [Tribes & players](tribes-players.md) |
| `bDisablePhotoMode` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `DisablePvEGamma` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bDisableRailgunPVP` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `DisableRailgunPVP` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `DisableStructureDecayPvE` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bDisableStructurePlacementCollision` | Game.ini | [Structures & building](structures-building.md) |
| `DisableTekLegsBoost` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bDisableTekLegsBoost` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `DisableWeatherFog` | GUS | [World, time & events](world-time-events.md) |
| `bDisableWirelessCrafting` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `bDisableWirelessCraftingForDinos` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `bDisableWirelessCraftingForPlayers` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `bDisableWirelessCraftingForStructures` | Game.ini | [Structures & building](structures-building.md) |
| `bDisableWorldBuffs` | Game.ini | [World, time & events](world-time-events.md) |
| `bDoAutomatedModValidationModeration` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `DontAlwaysNotifyPlayerJoined` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `bDontEnforceMilestoneTaskOrder` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `DontRestoreBackup` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `EggHatchSpeedMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `ElementalIslandShutdownFrequencyMultiplier` | GUS | [World, time & events](world-time-events.md) |
| `EnableAFKKickPlayerCountPercent` | GUS | [Tribes & players](tribes-players.md) |
| `EnableCryopodNerf` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `EnableCryoSicknessPVE` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `EnableDeathTeamSpectator` | GUS | [Tribes & players](tribes-players.md) |
| `EnableDinoStackingDetection` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `EnableExtraStructurePreventionVolumes` | GUS | [Structures & building](structures-building.md) |
| `EnableMeshBitingProtection` | GUS | [Structures & building](structures-building.md) |
| `EnablePlayerMoveThroughAlly` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bEnablePlayerMoveThroughAlly` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `EnablePlayerMoveThroughSleeping` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bEnablePlayerMoveThroughSleeping` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `EnablePvPGamma` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bEnableServerDestroyTamesAboveSoftTameLimit` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `EnableStructureComponentMemOpt` | GUS | [Structures & building](structures-building.md) |
| `bEnableWorldBuffScaling` | Game.ini | [World, time & events](world-time-events.md) |
| `EnemyAccessBunkerHPThreshold` | GUS | [Structures & building](structures-building.md) |
| `EnemyAccessBunkerHPThreshold` | Game.ini | [Structures & building](structures-building.md) |
| `EnforceMilestoneTaskOrder` | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `EngramEntryAutoUnlocks` | Game.ini | [XP & levels](xp-levels.md) |
| `ExcludeItemIndices` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `ExplorerNoteXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `ExtinctionEventTimeInterval` | GUS | [World, time & events](world-time-events.md) |
| `ExtinctionEventTimeInterval` | Game.ini | [World, time & events](world-time-events.md) |
| `bFailedWaterDinoSpawnLogEnabled` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `FastDecayInterval` | Game.ini | [Decay & auto-destroy](decay-auto-destroy.md) |
| `FastDecayUnsnappedCoreStructures` | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| `bFilterCharacterNames` | GUS | [Tribes & players](tribes-players.md) |
| `bFilterChat` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `bFilterTribeNames` | GUS | [Tribes & players](tribes-players.md) |
| `FishingLootQualityMultiplier` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `bFlyerPlatformAllowUnalignedDinoBasing` | Game.ini | [Structures & building](structures-building.md) |
| `bForceAllowAllStructures` | Game.ini | [Structures & building](structures-building.md) |
| `bForceAllowAscensionItemDownloads` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `ForceAllowCaveFlyers` | GUS | [Structures & building](structures-building.md) |
| `ForceAllStructureLocking` | GUS | [Structures & building](structures-building.md) |
| `bForceCanRideFliers` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `ForceExploitedTameDeletion` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `bForceExploitedTameDeletion` | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| `ForceGachaUnhappyInCaves` | GUS | [Structures & building](structures-building.md) |
| `bForceGachaUnhappyInCaves` | Game.ini | [Structures & building](structures-building.md) |
| `ForceResetWildDinos` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bForceUseInventoryAppends` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `FreezeReaperPregnancy` | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| `bFreezeTribes` | Game.ini | [Tribes & players](tribes-players.md) |
| `FuelConsumptionIntervalMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `GachasOverTribeLimitPenalty` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bGameplayLogEnabled` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `GenericXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `bGenesisUseStructuresPreventionVolumes` | Game.ini | [Structures & building](structures-building.md) |
| `GlobalCorpseDecompositionTimeMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `GlobalItemDecompositionTimeMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `GlobalPoweredBatteryDurabilityDecreasePerSecond` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `GlobalSpoilingTimeMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `GlobalVoiceChat` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `HairGrowthSpeedMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bHardLimitTurretsInRange` | Game.ini | [Structures & building](structures-building.md) |
| `HarvestAmountMultiplier` | GUS | [Harvesting & resources](harvesting-resources.md) |
| `HarvestHealthMultiplier` | GUS | [Harvesting & resources](harvesting-resources.md) |
| `HarvestResourceItemAmountClassMultipliers` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `HarvestXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `HexagonCostMultiplier` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `HexagonRewardMultiplier` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `bHexStoreAllowOnlyEngramTradeOption` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `IgnoreLimitMaxStructuresInRangeTypeFlag` | GUS | [Structures & building](structures-building.md) |
| `IgnorePVPMountedWeaponryRestrictions` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bIgnoreStructuresPreventionVolumes` | Game.ini | [Structures & building](structures-building.md) |
| `ImplantSuicideCD` | GUS | [Tribes & players](tribes-players.md) |
| `ImprintLimit` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `bIncreasePvPRespawnInterval` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `IncreasePvPRespawnIntervalBaseAmount` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `IncreasePvPRespawnIntervalCheckPeriod` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `IncreasePvPRespawnIntervalMultiplier` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `ItemStackSizeMultiplier` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `ItemStackSizeMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `ItemStatClamps` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `KickIdlePlayersPeriod` | GUS | [Tribes & players](tribes-players.md) |
| `KillXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `LayEggIntervalMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `LevelExperienceRampOverrides` | Game.ini | [XP & levels](xp-levels.md) |
| `LimitBunkersPerTribe` | GUS | [Structures & building](structures-building.md) |
| `bLimitBunkersPerTribe` | Game.ini | [Structures & building](structures-building.md) |
| `LimitBunkersPerTribeNum` | GUS | [Structures & building](structures-building.md) |
| `LimitBunkersPerTribeNum` | Game.ini | [Structures & building](structures-building.md) |
| `LimitCloningChambersInRangeNum` | Game.ini | [Structures & building](structures-building.md) |
| `LimitCloningChambersInTribeNum` | Game.ini | [Structures & building](structures-building.md) |
| `LimitCloningChambersRange` | Game.ini | [Structures & building](structures-building.md) |
| `LimitGeneratorsNum` | Game.ini | [Structures & building](structures-building.md) |
| `LimitGeneratorsRange` | Game.ini | [Structures & building](structures-building.md) |
| `LimitLinkedStoragesNum` | Game.ini | [Structures & building](structures-building.md) |
| `LimitNonPlayerDroppedItemsCount` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `LimitNonPlayerDroppedItemsRange` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `LimitReplicatorsPerSaddle` | Game.ini | [Structures & building](structures-building.md) |
| `bLimitTurretsInRange` | Game.ini | [Structures & building](structures-building.md) |
| `LimitTurretsNum` | Game.ini | [Structures & building](structures-building.md) |
| `LimitTurretsRange` | Game.ini | [Structures & building](structures-building.md) |
| `LiveTuningFileName` | Game.ini | [Server, mods & URLs](server-mods-urls.md) |
| `LogChatMessages` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `MatingIntervalMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `MatingSpeedMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `MaxActiveCityOutposts` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `MaxActiveCityOutpostsSP` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `MaxActiveGenesisLandOutposts` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `MaxActiveOutposts` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `MaxActiveOutpostsSP` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `MaxActiveResourceCaches` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `MaxActiveResourceCachesSP` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `MaxAlliancesPerTribe` | Game.ini | [Tribes & players](tribes-players.md) |
| `MaxAllowedRespawnInterval` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `MaxAnchoredVesselsInRange` | GUS | [Structures & building](structures-building.md) |
| `MaxBlueprintDinoLevel` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `MaxBlueprintDinoQuality` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `MaxBlueprintItemQuality` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `MaxBlueprintScoutQuality` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `MaxCosmoWeaponAmmo` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `MaxCosmoWeaponAmmo` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `MaxDifficulty` | Game.ini | [XP & levels](xp-levels.md) |
| `MaxDinoBaseLevel` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `MaxFallSpeedMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `MaxGateFrameOnSaddles` | GUS | [Structures & building](structures-building.md) |
| `MaxGateFrameOnSaddles` | Game.ini | [Structures & building](structures-building.md) |
| `MaxHexagonsPerCharacter` | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `MaxHexagonsPerCharacter` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `MaxHexagonsToAward` | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `MaxHexagonsToAward` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `MaxNumberOfPlayersInTribe` | Game.ini | [Tribes & players](tribes-players.md) |
| `MaxPersonalTamedDinos` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `MaxPerTribePlatformSaddleStructureLimit` | Game.ini | [Structures & building](structures-building.md) |
| `MaxPlatformSaddleStructureLimit` | Game.ini | [Structures & building](structures-building.md) |
| `MaxStructuresInSmallRadius` | GUS | [Structures & building](structures-building.md) |
| `MaxStructuresToAllowForPickupOverride` | Game.ini | [Structures & building](structures-building.md) |
| `MaxTamedDinos` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `MaxTamedDinos_SoftTameLimit` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `MaxTamedDinos_SoftTameLimit_CountdownForDeletionDuration` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `MaxTribeLogs` | Game.ini | [Tribes & players](tribes-players.md) |
| `MaxTribesPerAlliance` | Game.ini | [Tribes & players](tribes-players.md) |
| `MaxTributeCharacters` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `MaxTributeDinos` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `MaxTributeItems` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `MeshCheckingPercentageToFail` | Game.ini | [Structures & building](structures-building.md) |
| `MeshCheckingRayDistance` | Game.ini | [Structures & building](structures-building.md) |
| `MeshCheckingSubdivisons` | Game.ini | [Structures & building](structures-building.md) |
| `MinDistanceBetweenBunkers` | GUS | [Structures & building](structures-building.md) |
| `MinDistanceBetweenBunkers` | Game.ini | [Structures & building](structures-building.md) |
| `MinimumDinoReuploadInterval` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `MinimumTimebetweeninventoryRetrieval` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `ModValidationFailureWarnings` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `MutagenLevelBoost` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `MutagenLevelBoost_Bred` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `NeedsPowerToActivateAquaticCompartments` | GUS | [Structures & building](structures-building.md) |
| `bNeedsPowerToActivateAquaticCompartments` | Game.ini | [Structures & building](structures-building.md) |
| `NetModBanlistOverride` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `NextExtinctionEventUTC` | Game.ini | [World, time & events](world-time-events.md) |
| `NightTimeSpeedScale` | GUS | [World, time & events](world-time-events.md) |
| `NonPermanentDiseases` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `NoTributeDownloads` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `NPCReplacements` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `NumGachasPerTribeForPenalty` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `OfficialDisableGenesisMissions` | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `OnLoadItemQualityRatingClamp` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `OnLoadItemQualityRatingClamp` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `bOnlyAllowSpecifiedEngrams` | Game.ini | [XP & levels](xp-levels.md) |
| `OnlyAutoDestroyCoreStructures` | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| `OnlyDecayUnsnappedCoreStructures` | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| `OutpostAllowMaxStructuresNearby` | Game.ini | [Structures & building](structures-building.md) |
| `OutpostSigilRewardMultiplier` | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `bOutpostsNoInitialDinosSP` | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `OverrideEngramEntries` | Game.ini | [XP & levels](xp-levels.md) |
| `OverrideMaxExperiencePointsDino` | Game.ini | [XP & levels](xp-levels.md) |
| `OverrideMaxExperiencePointsPlayer` | Game.ini | [XP & levels](xp-levels.md) |
| `OverrideNamedEngramEntries` | Game.ini | [XP & levels](xp-levels.md) |
| `OverrideOfficialDifficulty` | GUS | [XP & levels](xp-levels.md) |
| `OverridePlayerLevelEngramPoints` | Game.ini | [XP & levels](xp-levels.md) |
| `OverrideSecondsUntilBuriedTreasureAutoReveals` | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| `OverrideStartTime` | GUS | [World, time & events](world-time-events.md) |
| `OverrideStructurePlatformPrevention` | GUS | [Structures & building](structures-building.md) |
| `OxygenSwimSpeedStatMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bPassiveDefensesDamageRiderlessDinos` | Game.ini | [Structures & building](structures-building.md) |
| `PassiveTameIntervalMultiplier` | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| `PerLevelStatsMultiplier_DinoTamed` | Game.ini | [XP & levels](xp-levels.md) |
| `PerLevelStatsMultiplier_DinoTamed_Add` | Game.ini | [XP & levels](xp-levels.md) |
| `PerLevelStatsMultiplier_DinoTamed_Affinity` | Game.ini | [XP & levels](xp-levels.md) |
| `PerLevelStatsMultiplier_DinoWild` | Game.ini | [XP & levels](xp-levels.md) |
| `PerLevelStatsMultiplier_Player` | Game.ini | [XP & levels](xp-levels.md) |
| `PerPlatformMaxStructuresMultiplier` | GUS | [Structures & building](structures-building.md) |
| `PersonalTamedDinosSaddleStructureCost` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `PhotoModeRangeLimit` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `PlatformSaddleBuildAreaBoundsMultiplier` | GUS | [Structures & building](structures-building.md) |
| `PlayerBaseStatMultipliers` | Game.ini | [XP & levels](xp-levels.md) |
| `PlayerCharacterFoodDrainMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PlayerCharacterHealthRecoveryMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PlayerCharacterStaminaDrainMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PlayerCharacterWaterDrainMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PlayerDamageMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PlayerHarvestingDamageMultiplier` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `PlayerResistanceMultiplier` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PoopIntervalMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `PreventDinoTameClassNames` | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| `PreventDisableDefaultDinoTameClassNames` | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| `PreventDiseases` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PreventDownloadDinos` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `PreventDownloadItems` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `PreventDownloadSurvivors` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `PreventDroppedItemPhysics` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `PreventItemTraitEffects` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `bPreventItemTraitEffects` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `PreventMateBoost` | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| `PreventMimicDinoClassNames` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PreventNonClusterCharacterUploadsWithItems` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `PreventOfflinePvP` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `PreventOfflinePvPConnectionInvincibleInterval` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `PreventOfflinePvPInterval` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `PreventOverworldBosses` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `bPreventOverworldBosses` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PreventPlannedStructureDecayReset` | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| `PreventSpawnAnimations` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `PreventStructurePainting` | GUS | [Structures & building](structures-building.md) |
| `PreventTekChemBenchBabies` | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| `bPreventTekChemBenchBabies` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `PreventTemplateOnSaddle` | GUS | [Structures & building](structures-building.md) |
| `bPreventTemplateOnSaddle` | Game.ini | [Structures & building](structures-building.md) |
| `PreventTransferForClassNames` | Game.ini | [Transfers & cluster](transfers-cluster.md) |
| `PreventTribeAlliances` | GUS | [Tribes & players](tribes-players.md) |
| `PreventUploadDinos` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `PreventUploadItems` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `PreventUploadSurvivors` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `ProximityChat` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `ProximityChatInnerRadius` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `ProximityChatOuterRadius` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `PvEAllowStructuresAtSupplyDrops` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bPvEAllowTribeWar` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `bPvEAllowTribeWarCancel` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `PvEDinoDecayPeriodMultiplier` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bPvEDisableFriendlyFire` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `PvEStructureDecayPeriodMultiplier` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `PvPDinoDecay` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `PvPStructureDecay` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `PvPZoneStructureDamageMultiplier` | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| `RadiusStructuresInSmallRadius` | GUS | [Structures & building](structures-building.md) |
| `RaidDinoCharacterFoodDrainMultiplier` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `RandomSupplyCratePoints` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `RCONEnabled` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `RCONPort` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `RCONServerGameLogBuffer` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `ResourceNoReplenishRadiusPlayers` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `ResourceNoReplenishRadiusStructures` | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| `ResourcesRespawnPeriodMultiplier` | GUS | [Harvesting & resources](harvesting-resources.md) |
| `RiderDinoCollision` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `RTSMaxRangeFromPlayerCharacterScale` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `RTSModeNumSelectableDinosScale` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `RTSProximityToEnemyStructureScale` | Game.ini | [Structures & building](structures-building.md) |
| `bSaveFormerTribeOwnerLog` | Game.ini | [Tribes & players](tribes-players.md) |
| `ServerAdminPassword` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `ServerAutoForceRespawnWildDinosInterval` | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `ServerCrosshair` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `ServerEnableMeshChecking` | GUS | [Structures & building](structures-building.md) |
| `ServerForceNoHUD` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `bServerGameLogEnabled` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `ServerGeneTraitSpawnRateMultiplier` | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| `ServerHardcore` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `ServerPassword` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `ServerPVE` | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| `bShowCreativeMode` | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| `ShowFloatingDamageText` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `ShowMapPlayerLocation` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `SingleplayerSettingsCorpseLifespanMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `SpecialXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `SpectatorPassword` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `StartTimeHour` | GUS | [World, time & events](world-time-events.md) |
| `StructureDamageMultiplier` | GUS | [Structures & building](structures-building.md) |
| `StructureDamageRepairCooldown` | Game.ini | [Structures & building](structures-building.md) |
| `StructurePickupHoldDuration` | GUS | [Structures & building](structures-building.md) |
| `StructurePickupTimeAfterPlacement` | GUS | [Structures & building](structures-building.md) |
| `StructurePreventResourceRadiusMultiplier` | GUS | [Harvesting & resources](harvesting-resources.md) |
| `StructureResistanceMultiplier` | GUS | [Structures & building](structures-building.md) |
| `SupplyCrateLootQualityMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `TamedDinoCharacterFoodDrainMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `TamedDinoClassDamageMultipliers` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `TamedDinoClassResistanceMultipliers` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `TamedDinoClassSpeedMultipliers` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `TamedDinoClassStaminaMultipliers` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `TamedDinoTorporDrainMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `TamedKillXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `TamingSpeedMultiplier` | GUS | [Taming & tame limits](taming-tame-limits.md) |
| `TheMaxStructuresInRange` | GUS | [Structures & building](structures-building.md) |
| `TimePeriodToHideDisconnectedPlayers` | Game.ini | [Tribes & players](tribes-players.md) |
| `TribeLogDestroyedEnemyStructures` | GUS | [Structures & building](structures-building.md) |
| `TribeNameChangeCooldown` | GUS | [Tribes & players](tribes-players.md) |
| `TribeSlotReuseCooldown` | Game.ini | [Tribes & players](tribes-players.md) |
| `TribeTowerBonusMultiplier` | Game.ini | [Tribes & players](tribes-players.md) |
| `TributeCharacterExpirationSeconds` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `TributeDinoExpirationSeconds` | GUS | [Transfers & cluster](transfers-cluster.md) |
| `TributeItemExpirationSeconds` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `UnclaimedKillXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `UpdateAllowedCheatersInterval` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `UseCharacterTracker` | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| `UseCorpseLifeSpanMultiplier` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `bUseDinoLevelUpAnimations` | Game.ini | [XP & levels](xp-levels.md) |
| `UseExclusiveList` | GUS | [Tribes & players](tribes-players.md) |
| `UseOnLoadClampItemQualityRating` | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| `bUseOnLoadClampItemQualityRating` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `UseOptimizedHarvestingHealth` | GUS | [Harvesting & resources](harvesting-resources.md) |
| `bUseSingleplayerSettings` | Game.ini | [XP & levels](xp-levels.md) |
| `UseStructurePreventionVolumeTagString` | Game.ini | [Structures & building](structures-building.md) |
| `bUseTameLimitForStructuresOnly` | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| `ValgueroMemorialEntries` | Game.ini | [World, time & events](world-time-events.md) |
| `WildDinoCharacterFoodDrainMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `WildDinoTorporDrainMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `WildFollowerSpawnChanceMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `WildFollowerSpawnCountMultiplier` | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| `WildKillXPMultiplier` | Game.ini | [XP & levels](xp-levels.md) |
| `WirelessCraftingRangeOverride` | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| `WorldBuffScalingEfficacy` | Game.ini | [World, time & events](world-time-events.md) |
| `WorldModifier` | GUS | [Server, mods & URLs](server-mods-urls.md) |
| `XPMultiplier` | GUS | [XP & levels](xp-levels.md) |
| `YoungIceFoxDeathCooldown` | GUS | [Cryopods & companions](cryopods-companions.md) |
| `YoungIceFoxDeathCooldown` | Game.ini | [Cryopods & companions](cryopods-companions.md) |

## Other sections

| File | Section | Keys |
|---|---|---|
| `GameUserSettings.ini` | `[SessionSettings]` | `SessionName` (set from `SESSION_NAME`) |
| `GameUserSettings.ini` | `[/Script/Engine.GameSession]` | `MaxPlayers` (default 70) |
| `GameUserSettings.ini` | `[MessageOfTheDay]` | `Message`, `Duration` |
