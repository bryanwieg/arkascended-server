# Server INI Settings

Every setting the ARK: Survival Ascended dedicated server reads from
`GameUserSettings.ini` `[ServerSettings]` and `Game.ini`
`[/Script/ShooterGame.ShooterGameMode]`, with its default and what it does.
It includes settings ARK never writes to the INI files. Applies to server
version 98.9 (Steam build 26749470); settings can appear or disappear with ARK
updates.

How to change a setting: [Edit server INI files](../../how-to/edit-ini.md).

## Reading this reference

- Settings are grouped by topic, one page per topic. Each page starts with a
  summary table for `GameUserSettings.ini` (GUS) `[ServerSettings]` and one
  for `Game.ini` `[/Script/ShooterGame.ShooterGameMode]`: the key, its type
  and default, and a one-line effect. Click a key for its card under **Key
  details**, which holds everything about it; the [Key index](#key-index)
  links straight to the cards.
- **Confirmed** (on the card) says how well the effect is confirmed:
  - ✔: confirmed; the **Note** describes the details.
  - ✔ × / ✔ ÷: the value multiplies / divides the quantity the name
    describes, so the raise/lower direction is confirmed.
  - ✔ lim: confirmed as a cap, threshold or duration.
  - ◐: partly confirmed; the **Note** says what is known.
  - ○: the switch is used, but its exact effect is not confirmed.
  - ✗: no use found; the setting may have no effect in this build.
  - no mark: strings, lists and structs.
- **Type = default**: the value type and the default when the key is absent.
  `—` = default unknown.
- **written by ARK** (GUS only): ARK writes the key to
  `GameUserSettings.ini` on first start. Keys without it are still read; add
  them yourself.
- **Raising changes**: what goes up when the value is raised. **Raised** and
  **Lowered** (**True** and **False** for switches): the effect of each
  direction. For keys not marked ✔, this text is based on the key's name.
- **Note**: special values (for example "0 = no limit"), inverted switches
  and other details.
- **Load test**: every number and on/off key was set to a non-default value
  on a test server and confirmed to load from the file and section shown,
  unless its note says otherwise. Strings and lists were not tested.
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
| [`ActiveEvent`](server-mods-urls.md#activeevent) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`ActiveMapMod`](server-mods-urls.md#activemapmod) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`ActiveMods`](server-mods-urls.md#activemods) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`ActiveTotalConversion`](server-mods-urls.md#activetotalconversion) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`AdminListURL`](server-mods-urls.md#adminlisturl) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`AdminLogging`](chat-ui-admin.md#adminlogging) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`AllowAnyoneBabyImprintCuddle`](breeding-imprinting.md#allowanyonebabyimprintcuddle) | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| [`AllowBunkerModulesAboveGround`](structures-building.md#allowbunkermodulesaboveground) | GUS | [Structures & building](structures-building.md) |
| [`bAllowBunkerModulesAboveGround`](structures-building.md#ballowbunkermodulesaboveground) | Game.ini | [Structures & building](structures-building.md) |
| [`AllowBunkerModulesInPreventionZones`](structures-building.md#allowbunkermodulesinpreventionzones) | GUS | [Structures & building](structures-building.md) |
| [`bAllowBunkerModulesInPreventionZones`](structures-building.md#ballowbunkermodulesinpreventionzones) | Game.ini | [Structures & building](structures-building.md) |
| [`AllowBunkersInPreventionZones`](structures-building.md#allowbunkersinpreventionzones) | GUS | [Structures & building](structures-building.md) |
| [`bAllowBunkersInPreventionZones`](structures-building.md#ballowbunkersinpreventionzones) | Game.ini | [Structures & building](structures-building.md) |
| [`AllowCaveBuildingPvE`](pvp-pve-rules.md#allowcavebuildingpve) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`AllowCaveBuildingPvP`](pvp-pve-rules.md#allowcavebuildingpvp) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bAllowChatFromDeadNonAdmins`](chat-ui-admin.md#ballowchatfromdeadnonadmins) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`AllowCrateSpawnsOnTopOfStructures`](structures-building.md#allowcratespawnsontopofstructures) | GUS | [Structures & building](structures-building.md) |
| [`AllowCryoFridgeOnSaddle`](cryopods-companions.md#allowcryofridgeonsaddle) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`bAllowCryoFridgeOnSaddle`](cryopods-companions.md#ballowcryofridgeonsaddle) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`bAllowCustomRecipes`](items-crafting-loot.md#ballowcustomrecipes) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`AllowDeprecatedStructures`](structures-building.md#allowdeprecatedstructures) | GUS | [Structures & building](structures-building.md) |
| [`AllowDinoAIInsideBunkers`](structures-building.md#allowdinoaiinsidebunkers) | GUS | [Structures & building](structures-building.md) |
| [`bAllowDinoAIInsideBunkers`](structures-building.md#ballowdinoaiinsidebunkers) | Game.ini | [Structures & building](structures-building.md) |
| [`bAllowDisablingSpectator`](tribes-players.md#ballowdisablingspectator) | Game.ini | [Tribes & players](tribes-players.md) |
| [`AllowFlyerCarryPvE`](pvp-pve-rules.md#allowflyercarrypve) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bAllowFlyerSpeedLeveling`](xp-levels.md#ballowflyerspeedleveling) | Game.ini | [XP & levels](xp-levels.md) |
| [`AllowFlyingStaminaRecovery`](creatures-spawns-stats.md#allowflyingstaminarecovery) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`AllowHideDamageSourceFromLogs`](chat-ui-admin.md#allowhidedamagesourcefromlogs) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`AllowHitMarkers`](chat-ui-admin.md#allowhitmarkers) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`AllowMultipleAttachedC4`](structures-building.md#allowmultipleattachedc4) | GUS | [Structures & building](structures-building.md) |
| [`bAllowPlatformSaddleMultiFloors`](structures-building.md#ballowplatformsaddlemultifloors) | Game.ini | [Structures & building](structures-building.md) |
| [`AllowRaidDinoFeeding`](pvp-pve-rules.md#allowraiddinofeeding) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`AllowRidingDinosInsideBunkers`](structures-building.md#allowridingdinosinsidebunkers) | GUS | [Structures & building](structures-building.md) |
| [`bAllowRidingDinosInsideBunkers`](structures-building.md#ballowridingdinosinsidebunkers) | Game.ini | [Structures & building](structures-building.md) |
| [`AllowSharedConnections`](chat-ui-admin.md#allowsharedconnections) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`bAllowSpeedLeveling`](xp-levels.md#ballowspeedleveling) | Game.ini | [XP & levels](xp-levels.md) |
| [`AllowTekSuitPowersInGenesis`](creatures-spawns-stats.md#allowteksuitpowersingenesis) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`AllowTeslaCoilCaveBuildingPVP`](pvp-pve-rules.md#allowteslacoilcavebuildingpvp) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bAllowTeslaCoilCaveBuildingPVP`](pvp-pve-rules.md#ballowteslacoilcavebuildingpvp) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`AllowThirdPersonPlayer`](chat-ui-admin.md#allowthirdpersonplayer) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`bAllowUnclaimDinos`](taming-tame-limits.md#ballowunclaimdinos) | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| [`bAllowUnlimitedRespecs`](xp-levels.md#ballowunlimitedrespecs) | Game.ini | [XP & levels](xp-levels.md) |
| [`AllowVariantDinoPacks`](creatures-spawns-stats.md#allowvariantdinopacks) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bAllowVariantDinoPacks`](creatures-spawns-stats.md#ballowvariantdinopacks) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`AlphaKillXPMultiplier`](xp-levels.md#alphakillxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`AlwaysAllowStructurePickup`](structures-building.md#alwaysallowstructurepickup) | GUS | [Structures & building](structures-building.md) |
| [`AlwaysNotifyPlayerLeft`](chat-ui-admin.md#alwaysnotifyplayerleft) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`AnchoredVesselCheckRadius`](structures-building.md#anchoredvesselcheckradius) | GUS | [Structures & building](structures-building.md) |
| [`ArmadoggoDeathCooldown`](cryopods-companions.md#armadoggodeathcooldown) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`ArmadoggoDeathCooldown`](cryopods-companions.md#armadoggodeathcooldown-gameini) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`AutoCreateTribes`](tribes-players.md#autocreatetribes) | GUS | [Tribes & players](tribes-players.md) |
| [`AutoDestroyDecayedDinos`](decay-auto-destroy.md#autodestroydecayeddinos) | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`AutoDestroyOldStructuresMultiplier`](decay-auto-destroy.md#autodestroyoldstructuresmultiplier) | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`AutoPvEStartTimeSeconds`](pvp-pve-rules.md#autopvestarttimeseconds) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`AutoPvEStopTimeSeconds`](pvp-pve-rules.md#autopvestoptimeseconds) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bAutoPvETimer`](pvp-pve-rules.md#bautopvetimer) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bAutoPvEUseSystemTime`](pvp-pve-rules.md#bautopveusesystemtime) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`AutoRestartIntervalSeconds`](server-mods-urls.md#autorestartintervalseconds) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`AutoSavePeriodMinutes`](chat-ui-admin.md#autosaveperiodminutes) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`bAutoUnlockAllEngrams`](xp-levels.md#bautounlockallengrams) | Game.ini | [XP & levels](xp-levels.md) |
| [`BabyCuddleGracePeriodMultiplier`](breeding-imprinting.md#babycuddlegraceperiodmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`BabyCuddleIntervalMultiplier`](breeding-imprinting.md#babycuddleintervalmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`BabyCuddleLoseImprintQualitySpeedMultiplier`](breeding-imprinting.md#babycuddleloseimprintqualityspeedmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`BabyFoodConsumptionSpeedMultiplier`](breeding-imprinting.md#babyfoodconsumptionspeedmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`BabyImprintAmountMultiplier`](breeding-imprinting.md#babyimprintamountmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`BabyImprintingStatScaleMultiplier`](breeding-imprinting.md#babyimprintingstatscalemultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`BabyMatureSpeedMultiplier`](breeding-imprinting.md#babymaturespeedmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`BadWordListURL`](server-mods-urls.md#badwordlisturl) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`BadWordWhiteListURL`](server-mods-urls.md#badwordwhitelisturl) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`BanListURL`](server-mods-urls.md#banlisturl) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`BaseHexagonRewardMultiplier`](missions-outposts-hexagons.md#basehexagonrewardmultiplier) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`BaseTemperatureMultiplier`](creatures-spawns-stats.md#basetemperaturemultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`BGOverridePath`](server-mods-urls.md#bgoverridepath) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`BloodforgeReinforceExtraDurability`](items-crafting-loot.md#bloodforgereinforceextradurability) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`BloodforgeReinforceExtraDurability`](items-crafting-loot.md#bloodforgereinforceextradurability-gameini) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`BloodforgeReinforceResourceCostMultiplier`](harvesting-resources.md#bloodforgereinforceresourcecostmultiplier) | GUS | [Harvesting & resources](harvesting-resources.md) |
| [`BloodforgeReinforceResourceCostMultiplier`](harvesting-resources.md#bloodforgereinforceresourcecostmultiplier-gameini) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`BloodforgeReinforceSpeedMultiplier`](items-crafting-loot.md#bloodforgereinforcespeedmultiplier) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`BloodforgeReinforceSpeedMultiplier`](items-crafting-loot.md#bloodforgereinforcespeedmultiplier-gameini) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`BossKillXPMultiplier`](xp-levels.md#bosskillxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`BunkerUnderHPThresholdDmgMultiplier`](structures-building.md#bunkerunderhpthresholddmgmultiplier) | GUS | [Structures & building](structures-building.md) |
| [`BunkerUnderHPThresholdDmgMultiplier`](structures-building.md#bunkerunderhpthresholddmgmultiplier-gameini) | Game.ini | [Structures & building](structures-building.md) |
| [`CaveKillXPMultiplier`](xp-levels.md#cavekillxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`ChatLogFileSplitIntervalSeconds`](chat-ui-admin.md#chatlogfilesplitintervalseconds) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`ChatLogFlushIntervalSeconds`](chat-ui-admin.md#chatlogflushintervalseconds) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`ChatLogMaxAgeInDays`](chat-ui-admin.md#chatlogmaxageindays) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`CheatTeleportLocations`](chat-ui-admin.md#cheatteleportlocations) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`bCheckSoftTameLimitOnTick`](taming-tame-limits.md#bchecksofttamelimitontick) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`CheckSoftTameLimitOnTick`](taming-tame-limits.md#checksofttamelimitontick) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`CityOutpostAllowMaxStructuresNearby`](structures-building.md#cityoutpostallowmaxstructuresnearby) | Game.ini | [Structures & building](structures-building.md) |
| [`ClampItemSpoilingTimes`](items-crafting-loot.md#clampitemspoilingtimes) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`ClampItemStats`](items-crafting-loot.md#clampitemstats) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`ClampResourceHarvestDamage`](harvesting-resources.md#clampresourceharvestdamage) | GUS | [Harvesting & resources](harvesting-resources.md) |
| [`ClassLiveTunableConfigUrl`](server-mods-urls.md#classlivetunableconfigurl) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`CompanionsDeathCooldown`](cryopods-companions.md#companionsdeathcooldown) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CompanionsDeathCooldown`](cryopods-companions.md#companionsdeathcooldown-gameini) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`ConfigAddNPCSpawnEntriesContainer`](creatures-spawns-stats.md#configaddnpcspawnentriescontainer) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`ConfigOverrideItemCraftingCosts`](items-crafting-loot.md#configoverrideitemcraftingcosts) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`ConfigOverrideItemMaxQuantity`](items-crafting-loot.md#configoverrideitemmaxquantity) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`ConfigOverrideNPCSpawnEntriesContainer`](creatures-spawns-stats.md#configoverridenpcspawnentriescontainer) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`ConfigOverrideSupplyCrateItems`](items-crafting-loot.md#configoverridesupplycrateitems) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`ConfigSettingsModifiedTraitEffectiveness`](items-crafting-loot.md#configsettingsmodifiedtraiteffectiveness) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`ConfigSettingsModifiedTraitEffectiveness_Key`](items-crafting-loot.md#configsettingsmodifiedtraiteffectiveness_key) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`ConfigSubtractNPCSpawnEntriesContainer`](creatures-spawns-stats.md#configsubtractnpcspawnentriescontainer) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`CosmeticWhitelistOverride`](server-mods-urls.md#cosmeticwhitelistoverride) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`CosmoWeaponAmmoReloadAmount`](items-crafting-loot.md#cosmoweaponammoreloadamount) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`CosmoWeaponAmmoReloadAmount`](items-crafting-loot.md#cosmoweaponammoreloadamount-gameini) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`CraftingSkillBonusMultiplier`](items-crafting-loot.md#craftingskillbonusmultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`CraftXPMultiplier`](xp-levels.md#craftxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`CropDecaySpeedMultiplier`](decay-auto-destroy.md#cropdecayspeedmultiplier) | Game.ini | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`CropGrowthSpeedMultiplier`](harvesting-resources.md#cropgrowthspeedmultiplier) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`CropPlotStackLimit`](structures-building.md#cropplotstacklimit) | Game.ini | [Structures & building](structures-building.md) |
| [`CrossARKAllowForeignDinoDownloads`](transfers-cluster.md#crossarkallowforeigndinodownloads) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`CryoHospitalHoursToDrainTorpor`](cryopods-companions.md#cryohospitalhourstodraintorpor) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CryoHospitalHoursToDrainTorpor`](cryopods-companions.md#cryohospitalhourstodraintorpor-gameini) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`CryoHospitalHoursToRegenFood`](cryopods-companions.md#cryohospitalhourstoregenfood) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CryoHospitalHoursToRegenFood`](cryopods-companions.md#cryohospitalhourstoregenfood-gameini) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`CryoHospitalHoursToRegenHP`](cryopods-companions.md#cryohospitalhourstoregenhp) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CryoHospitalHoursToRegenHP`](cryopods-companions.md#cryohospitalhourstoregenhp-gameini) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`CryoHospitalMatingCooldownReduction`](cryopods-companions.md#cryohospitalmatingcooldownreduction) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CryoHospitalMatingCooldownReduction`](cryopods-companions.md#cryohospitalmatingcooldownreduction-gameini) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`CryopodFridgeCooldownTime`](cryopods-companions.md#cryopodfridgecooldowntime) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CryopodFridgeCooldownTime`](cryopods-companions.md#cryopodfridgecooldowntime-gameini) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`CryopodNerfDamageMult`](cryopods-companions.md#cryopodnerfdamagemult) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CryopodNerfDuration`](cryopods-companions.md#cryopodnerfduration) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CryopodNerfIncomingDamageMult`](cryopods-companions.md#cryopodnerfincomingdamagemult) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CryopodNerfIncomingDamageMultPercent`](cryopods-companions.md#cryopodnerfincomingdamagemultpercent) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`CustomDynamicConfigUrl`](server-mods-urls.md#customdynamicconfigurl) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`CustomDynamicUndermeshConfigUrl`](server-mods-urls.md#customdynamicundermeshconfigurl) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`CustomLiveTuningUrl`](server-mods-urls.md#customlivetuningurl) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`CustomRecipeEffectivenessMultiplier`](items-crafting-loot.md#customrecipeeffectivenessmultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`CustomRecipeSkillMultiplier`](items-crafting-loot.md#customrecipeskillmultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`DayCycleSpeedScale`](world-time-events.md#daycyclespeedscale) | GUS | [World, time & events](world-time-events.md) |
| [`DayTimeSpeedScale`](world-time-events.md#daytimespeedscale) | GUS | [World, time & events](world-time-events.md) |
| [`DestroyTamesOverLevelClamp`](taming-tame-limits.md#destroytamesoverlevelclamp) | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| [`DestroyTamesOverTheSoftTameLimit`](taming-tame-limits.md#destroytamesoverthesofttamelimit) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`DestroyUnconnectedWaterPipes`](structures-building.md#destroyunconnectedwaterpipes) | GUS | [Structures & building](structures-building.md) |
| [`DifficultyOffset`](xp-levels.md#difficultyoffset) | GUS | [XP & levels](xp-levels.md) |
| [`DinoCharacterFoodDrainMultiplier`](creatures-spawns-stats.md#dinocharacterfooddrainmultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoCharacterHealthRecoveryMultiplier`](creatures-spawns-stats.md#dinocharacterhealthrecoverymultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoCharacterStaminaDrainMultiplier`](creatures-spawns-stats.md#dinocharacterstaminadrainmultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoClassDamageMultipliers`](creatures-spawns-stats.md#dinoclassdamagemultipliers) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoClassResistanceMultipliers`](creatures-spawns-stats.md#dinoclassresistancemultipliers) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoClassSpeedMultipliers`](creatures-spawns-stats.md#dinoclassspeedmultipliers) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoClassStaminaMultipliers`](creatures-spawns-stats.md#dinoclassstaminamultipliers) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoCountMultiplier`](creatures-spawns-stats.md#dinocountmultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoDamageMultiplier`](creatures-spawns-stats.md#dinodamagemultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoHairGrowthSpeedMultiplier`](creatures-spawns-stats.md#dinohairgrowthspeedmultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoHarvestingDamageMultiplier`](harvesting-resources.md#dinoharvestingdamagemultiplier) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`DinoResistanceMultiplier`](creatures-spawns-stats.md#dinoresistancemultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoSpawnWeightMultipliers`](creatures-spawns-stats.md#dinospawnweightmultipliers) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DinoStackingCheckRadius`](items-crafting-loot.md#dinostackingcheckradius) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`DinoStackingChecksPerFrame`](items-crafting-loot.md#dinostackingchecksperframe) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`DinoStackingMaxOverlap`](items-crafting-loot.md#dinostackingmaxoverlap) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`DinoTurretDamageMultiplier`](structures-building.md#dinoturretdamagemultiplier) | Game.ini | [Structures & building](structures-building.md) |
| [`bDisableBuffSavePlayerDataOnSaveWorld`](chat-ui-admin.md#bdisablebuffsaveplayerdataonsaveworld) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`DisableBurrowDecayTimers`](decay-auto-destroy.md#disableburrowdecaytimers) | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`bDisableBurrowDecayTimers`](decay-auto-destroy.md#bdisableburrowdecaytimers) | Game.ini | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`DisableCryopodEnemyCheck`](cryopods-companions.md#disablecryopodenemycheck) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`bDisableCryopodEnemyCheck`](cryopods-companions.md#bdisablecryopodenemycheck) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`DisableCryopodFridgeRequirement`](cryopods-companions.md#disablecryopodfridgerequirement) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`bDisableCryopodFridgeRequirement`](cryopods-companions.md#bdisablecryopodfridgerequirement) | Game.ini | [Cryopods & companions](cryopods-companions.md) |
| [`bDisableCustomFoldersInTributeInventories`](transfers-cluster.md#bdisablecustomfoldersintributeinventories) | Game.ini | [Transfers & cluster](transfers-cluster.md) |
| [`bDisableDefaultDinoTaming`](taming-tame-limits.md#bdisabledefaultdinotaming) | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| [`bDisableDefaultMapItemSets`](items-crafting-loot.md#bdisabledefaultmapitemsets) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`bDisableDinoDecayClaiming`](decay-auto-destroy.md#bdisabledinodecayclaiming) | Game.ini | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`DisableDinoDecayPvE`](pvp-pve-rules.md#disabledinodecaypve) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`DisableDinoItemBlacklist`](items-crafting-loot.md#disabledinoitemblacklist) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`bDisableDinoItemBlacklist`](items-crafting-loot.md#bdisabledinoitemblacklist) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`bDisableDinoRiding`](creatures-spawns-stats.md#bdisabledinoriding) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bDisableDinoTaming`](taming-tame-limits.md#bdisabledinotaming) | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| [`bDisableFriendlyFire`](pvp-pve-rules.md#bdisablefriendlyfire) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bDisableGenesisMissions`](missions-outposts-hexagons.md#bdisablegenesismissions) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`DisableGeneTraits`](breeding-imprinting.md#disablegenetraits) | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| [`bDisableHexagonStore`](missions-outposts-hexagons.md#bdisablehexagonstore) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`DisableImprintDinoBuff`](breeding-imprinting.md#disableimprintdinobuff) | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| [`bDisableLootCrates`](items-crafting-loot.md#bdisablelootcrates) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`bDisableNonTribePinAccess`](tribes-players.md#bdisablenontribepinaccess) | Game.ini | [Tribes & players](tribes-players.md) |
| [`bDisablePhotoMode`](chat-ui-admin.md#bdisablephotomode) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`DisablePvEGamma`](pvp-pve-rules.md#disablepvegamma) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bDisableRailgunPVP`](pvp-pve-rules.md#bdisablerailgunpvp) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`DisableRailgunPVP`](pvp-pve-rules.md#disablerailgunpvp) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`DisableStructureDecayPvE`](pvp-pve-rules.md#disablestructuredecaypve) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bDisableStructurePlacementCollision`](structures-building.md#bdisablestructureplacementcollision) | Game.ini | [Structures & building](structures-building.md) |
| [`DisableTekLegsBoost`](creatures-spawns-stats.md#disableteklegsboost) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bDisableTekLegsBoost`](creatures-spawns-stats.md#bdisableteklegsboost) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`DisableWeatherFog`](world-time-events.md#disableweatherfog) | GUS | [World, time & events](world-time-events.md) |
| [`bDisableWirelessCrafting`](items-crafting-loot.md#bdisablewirelesscrafting) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`bDisableWirelessCraftingForDinos`](items-crafting-loot.md#bdisablewirelesscraftingfordinos) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`bDisableWirelessCraftingForPlayers`](items-crafting-loot.md#bdisablewirelesscraftingforplayers) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`bDisableWirelessCraftingForStructures`](structures-building.md#bdisablewirelesscraftingforstructures) | Game.ini | [Structures & building](structures-building.md) |
| [`bDisableWorldBuffs`](world-time-events.md#bdisableworldbuffs) | Game.ini | [World, time & events](world-time-events.md) |
| [`bDoAutomatedModValidationModeration`](chat-ui-admin.md#bdoautomatedmodvalidationmoderation) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`DontAlwaysNotifyPlayerJoined`](chat-ui-admin.md#dontalwaysnotifyplayerjoined) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`bDontEnforceMilestoneTaskOrder`](missions-outposts-hexagons.md#bdontenforcemilestonetaskorder) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`DontRestoreBackup`](chat-ui-admin.md#dontrestorebackup) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`EggHatchSpeedMultiplier`](breeding-imprinting.md#egghatchspeedmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`ElementalIslandShutdownFrequencyMultiplier`](world-time-events.md#elementalislandshutdownfrequencymultiplier) | GUS | [World, time & events](world-time-events.md) |
| [`EnableAFKKickPlayerCountPercent`](tribes-players.md#enableafkkickplayercountpercent) | GUS | [Tribes & players](tribes-players.md) |
| [`EnableCryopodNerf`](cryopods-companions.md#enablecryopodnerf) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`EnableCryoSicknessPVE`](cryopods-companions.md#enablecryosicknesspve) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`EnableDeathTeamSpectator`](tribes-players.md#enabledeathteamspectator) | GUS | [Tribes & players](tribes-players.md) |
| [`EnableDinoStackingDetection`](items-crafting-loot.md#enabledinostackingdetection) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`EnableExtraStructurePreventionVolumes`](structures-building.md#enableextrastructurepreventionvolumes) | GUS | [Structures & building](structures-building.md) |
| [`EnableMeshBitingProtection`](structures-building.md#enablemeshbitingprotection) | GUS | [Structures & building](structures-building.md) |
| [`EnablePlayerMoveThroughAlly`](creatures-spawns-stats.md#enableplayermovethroughally) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bEnablePlayerMoveThroughAlly`](creatures-spawns-stats.md#benableplayermovethroughally) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`EnablePlayerMoveThroughSleeping`](creatures-spawns-stats.md#enableplayermovethroughsleeping) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bEnablePlayerMoveThroughSleeping`](creatures-spawns-stats.md#benableplayermovethroughsleeping) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`EnablePvPGamma`](pvp-pve-rules.md#enablepvpgamma) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bEnableServerDestroyTamesAboveSoftTameLimit`](taming-tame-limits.md#benableserverdestroytamesabovesofttamelimit) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`EnableStructureComponentMemOpt`](structures-building.md#enablestructurecomponentmemopt) | GUS | [Structures & building](structures-building.md) |
| [`bEnableWorldBuffScaling`](world-time-events.md#benableworldbuffscaling) | Game.ini | [World, time & events](world-time-events.md) |
| [`EnemyAccessBunkerHPThreshold`](structures-building.md#enemyaccessbunkerhpthreshold) | GUS | [Structures & building](structures-building.md) |
| [`EnemyAccessBunkerHPThreshold`](structures-building.md#enemyaccessbunkerhpthreshold-gameini) | Game.ini | [Structures & building](structures-building.md) |
| [`EnforceMilestoneTaskOrder`](missions-outposts-hexagons.md#enforcemilestonetaskorder) | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`EngramEntryAutoUnlocks`](xp-levels.md#engramentryautounlocks) | Game.ini | [XP & levels](xp-levels.md) |
| [`ExcludeItemIndices`](items-crafting-loot.md#excludeitemindices) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`ExplorerNoteXPMultiplier`](xp-levels.md#explorernotexpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`ExtinctionEventTimeInterval`](world-time-events.md#extinctioneventtimeinterval) | GUS | [World, time & events](world-time-events.md) |
| [`ExtinctionEventTimeInterval`](world-time-events.md#extinctioneventtimeinterval-gameini) | Game.ini | [World, time & events](world-time-events.md) |
| [`bFailedWaterDinoSpawnLogEnabled`](chat-ui-admin.md#bfailedwaterdinospawnlogenabled) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`FastDecayInterval`](decay-auto-destroy.md#fastdecayinterval) | Game.ini | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`FastDecayUnsnappedCoreStructures`](decay-auto-destroy.md#fastdecayunsnappedcorestructures) | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`bFilterCharacterNames`](tribes-players.md#bfiltercharacternames) | GUS | [Tribes & players](tribes-players.md) |
| [`bFilterChat`](chat-ui-admin.md#bfilterchat) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`bFilterTribeNames`](tribes-players.md#bfiltertribenames) | GUS | [Tribes & players](tribes-players.md) |
| [`FishingLootQualityMultiplier`](harvesting-resources.md#fishinglootqualitymultiplier) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`bFlyerPlatformAllowUnalignedDinoBasing`](structures-building.md#bflyerplatformallowunaligneddinobasing) | Game.ini | [Structures & building](structures-building.md) |
| [`bForceAllowAllStructures`](structures-building.md#bforceallowallstructures) | Game.ini | [Structures & building](structures-building.md) |
| [`bForceAllowAscensionItemDownloads`](items-crafting-loot.md#bforceallowascensionitemdownloads) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`ForceAllowCaveFlyers`](structures-building.md#forceallowcaveflyers) | GUS | [Structures & building](structures-building.md) |
| [`ForceAllStructureLocking`](structures-building.md#forceallstructurelocking) | GUS | [Structures & building](structures-building.md) |
| [`bForceCanRideFliers`](creatures-spawns-stats.md#bforcecanridefliers) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`ForceExploitedTameDeletion`](taming-tame-limits.md#forceexploitedtamedeletion) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`bForceExploitedTameDeletion`](taming-tame-limits.md#bforceexploitedtamedeletion) | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| [`ForceGachaUnhappyInCaves`](structures-building.md#forcegachaunhappyincaves) | GUS | [Structures & building](structures-building.md) |
| [`bForceGachaUnhappyInCaves`](structures-building.md#bforcegachaunhappyincaves) | Game.ini | [Structures & building](structures-building.md) |
| [`ForceResetWildDinos`](creatures-spawns-stats.md#forceresetwilddinos) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bForceUseInventoryAppends`](items-crafting-loot.md#bforceuseinventoryappends) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`FreezeReaperPregnancy`](breeding-imprinting.md#freezereaperpregnancy) | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| [`bFreezeTribes`](tribes-players.md#bfreezetribes) | Game.ini | [Tribes & players](tribes-players.md) |
| [`FuelConsumptionIntervalMultiplier`](items-crafting-loot.md#fuelconsumptionintervalmultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`GachasOverTribeLimitPenalty`](creatures-spawns-stats.md#gachasovertribelimitpenalty) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bGameplayLogEnabled`](chat-ui-admin.md#bgameplaylogenabled) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`GenericXPMultiplier`](xp-levels.md#genericxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`bGenesisUseStructuresPreventionVolumes`](structures-building.md#bgenesisusestructurespreventionvolumes) | Game.ini | [Structures & building](structures-building.md) |
| [`GlobalCorpseDecompositionTimeMultiplier`](items-crafting-loot.md#globalcorpsedecompositiontimemultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`GlobalItemDecompositionTimeMultiplier`](items-crafting-loot.md#globalitemdecompositiontimemultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`GlobalPoweredBatteryDurabilityDecreasePerSecond`](items-crafting-loot.md#globalpoweredbatterydurabilitydecreasepersecond) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`GlobalSpoilingTimeMultiplier`](items-crafting-loot.md#globalspoilingtimemultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`GlobalVoiceChat`](chat-ui-admin.md#globalvoicechat) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`HairGrowthSpeedMultiplier`](creatures-spawns-stats.md#hairgrowthspeedmultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bHardLimitTurretsInRange`](structures-building.md#bhardlimitturretsinrange) | Game.ini | [Structures & building](structures-building.md) |
| [`HarvestAmountMultiplier`](harvesting-resources.md#harvestamountmultiplier) | GUS | [Harvesting & resources](harvesting-resources.md) |
| [`HarvestHealthMultiplier`](harvesting-resources.md#harvesthealthmultiplier) | GUS | [Harvesting & resources](harvesting-resources.md) |
| [`HarvestResourceItemAmountClassMultipliers`](harvesting-resources.md#harvestresourceitemamountclassmultipliers) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`HarvestXPMultiplier`](xp-levels.md#harvestxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`HexagonCostMultiplier`](missions-outposts-hexagons.md#hexagoncostmultiplier) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`HexagonRewardMultiplier`](missions-outposts-hexagons.md#hexagonrewardmultiplier) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`bHexStoreAllowOnlyEngramTradeOption`](missions-outposts-hexagons.md#bhexstoreallowonlyengramtradeoption) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`IgnoreLimitMaxStructuresInRangeTypeFlag`](structures-building.md#ignorelimitmaxstructuresinrangetypeflag) | GUS | [Structures & building](structures-building.md) |
| [`IgnorePVPMountedWeaponryRestrictions`](pvp-pve-rules.md#ignorepvpmountedweaponryrestrictions) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bIgnoreStructuresPreventionVolumes`](structures-building.md#bignorestructurespreventionvolumes) | Game.ini | [Structures & building](structures-building.md) |
| [`ImplantSuicideCD`](tribes-players.md#implantsuicidecd) | GUS | [Tribes & players](tribes-players.md) |
| [`ImprintLimit`](breeding-imprinting.md#imprintlimit) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`bIncreasePvPRespawnInterval`](pvp-pve-rules.md#bincreasepvprespawninterval) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`IncreasePvPRespawnIntervalBaseAmount`](pvp-pve-rules.md#increasepvprespawnintervalbaseamount) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`IncreasePvPRespawnIntervalCheckPeriod`](pvp-pve-rules.md#increasepvprespawnintervalcheckperiod) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`IncreasePvPRespawnIntervalMultiplier`](pvp-pve-rules.md#increasepvprespawnintervalmultiplier) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`ItemStackSizeMultiplier`](items-crafting-loot.md#itemstacksizemultiplier) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`ItemStackSizeMultiplier`](items-crafting-loot.md#itemstacksizemultiplier-gameini) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`ItemStatClamps`](items-crafting-loot.md#itemstatclamps) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`KickIdlePlayersPeriod`](tribes-players.md#kickidleplayersperiod) | GUS | [Tribes & players](tribes-players.md) |
| [`KillXPMultiplier`](xp-levels.md#killxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`LayEggIntervalMultiplier`](breeding-imprinting.md#layeggintervalmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`LevelExperienceRampOverrides`](xp-levels.md#levelexperiencerampoverrides) | Game.ini | [XP & levels](xp-levels.md) |
| [`LimitBunkersPerTribe`](structures-building.md#limitbunkerspertribe) | GUS | [Structures & building](structures-building.md) |
| [`bLimitBunkersPerTribe`](structures-building.md#blimitbunkerspertribe) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitBunkersPerTribeNum`](structures-building.md#limitbunkerspertribenum) | GUS | [Structures & building](structures-building.md) |
| [`LimitBunkersPerTribeNum`](structures-building.md#limitbunkerspertribenum-gameini) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitCloningChambersInRangeNum`](structures-building.md#limitcloningchambersinrangenum) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitCloningChambersInTribeNum`](structures-building.md#limitcloningchambersintribenum) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitCloningChambersRange`](structures-building.md#limitcloningchambersrange) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitGeneratorsNum`](structures-building.md#limitgeneratorsnum) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitGeneratorsRange`](structures-building.md#limitgeneratorsrange) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitLinkedStoragesNum`](structures-building.md#limitlinkedstoragesnum) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitNonPlayerDroppedItemsCount`](items-crafting-loot.md#limitnonplayerdroppeditemscount) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`LimitNonPlayerDroppedItemsRange`](items-crafting-loot.md#limitnonplayerdroppeditemsrange) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`LimitReplicatorsPerSaddle`](structures-building.md#limitreplicatorspersaddle) | Game.ini | [Structures & building](structures-building.md) |
| [`bLimitTurretsInRange`](structures-building.md#blimitturretsinrange) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitTurretsNum`](structures-building.md#limitturretsnum) | Game.ini | [Structures & building](structures-building.md) |
| [`LimitTurretsRange`](structures-building.md#limitturretsrange) | Game.ini | [Structures & building](structures-building.md) |
| [`LiveTuningFileName`](server-mods-urls.md#livetuningfilename) | Game.ini | [Server, mods & URLs](server-mods-urls.md) |
| [`LogChatMessages`](chat-ui-admin.md#logchatmessages) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`MatingIntervalMultiplier`](breeding-imprinting.md#matingintervalmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`MatingSpeedMultiplier`](breeding-imprinting.md#matingspeedmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`MaxActiveCityOutposts`](missions-outposts-hexagons.md#maxactivecityoutposts) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`MaxActiveCityOutpostsSP`](missions-outposts-hexagons.md#maxactivecityoutpostssp) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`MaxActiveGenesisLandOutposts`](missions-outposts-hexagons.md#maxactivegenesislandoutposts) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`MaxActiveOutposts`](missions-outposts-hexagons.md#maxactiveoutposts) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`MaxActiveOutpostsSP`](missions-outposts-hexagons.md#maxactiveoutpostssp) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`MaxActiveResourceCaches`](harvesting-resources.md#maxactiveresourcecaches) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`MaxActiveResourceCachesSP`](harvesting-resources.md#maxactiveresourcecachessp) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`MaxAlliancesPerTribe`](tribes-players.md#maxalliancespertribe) | Game.ini | [Tribes & players](tribes-players.md) |
| [`MaxAllowedRespawnInterval`](pvp-pve-rules.md#maxallowedrespawninterval) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`MaxAnchoredVesselsInRange`](structures-building.md#maxanchoredvesselsinrange) | GUS | [Structures & building](structures-building.md) |
| [`MaxBlueprintDinoLevel`](items-crafting-loot.md#maxblueprintdinolevel) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`MaxBlueprintDinoQuality`](items-crafting-loot.md#maxblueprintdinoquality) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`MaxBlueprintItemQuality`](items-crafting-loot.md#maxblueprintitemquality) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`MaxBlueprintScoutQuality`](items-crafting-loot.md#maxblueprintscoutquality) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`MaxCosmoWeaponAmmo`](items-crafting-loot.md#maxcosmoweaponammo) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`MaxCosmoWeaponAmmo`](items-crafting-loot.md#maxcosmoweaponammo-gameini) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`MaxDifficulty`](xp-levels.md#maxdifficulty) | Game.ini | [XP & levels](xp-levels.md) |
| [`MaxDinoBaseLevel`](creatures-spawns-stats.md#maxdinobaselevel) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`MaxFallSpeedMultiplier`](creatures-spawns-stats.md#maxfallspeedmultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`MaxGateFrameOnSaddles`](structures-building.md#maxgateframeonsaddles) | GUS | [Structures & building](structures-building.md) |
| [`MaxGateFrameOnSaddles`](structures-building.md#maxgateframeonsaddles-gameini) | Game.ini | [Structures & building](structures-building.md) |
| [`MaxHexagonsPerCharacter`](missions-outposts-hexagons.md#maxhexagonspercharacter) | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`MaxHexagonsPerCharacter`](missions-outposts-hexagons.md#maxhexagonspercharacter-gameini) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`MaxHexagonsToAward`](missions-outposts-hexagons.md#maxhexagonstoaward) | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`MaxHexagonsToAward`](missions-outposts-hexagons.md#maxhexagonstoaward-gameini) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`MaxNumberOfPlayersInTribe`](tribes-players.md#maxnumberofplayersintribe) | Game.ini | [Tribes & players](tribes-players.md) |
| [`MaxPersonalTamedDinos`](taming-tame-limits.md#maxpersonaltameddinos) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`MaxPerTribePlatformSaddleStructureLimit`](structures-building.md#maxpertribeplatformsaddlestructurelimit) | Game.ini | [Structures & building](structures-building.md) |
| [`MaxPlatformSaddleStructureLimit`](structures-building.md#maxplatformsaddlestructurelimit) | Game.ini | [Structures & building](structures-building.md) |
| [`MaxStructuresInSmallRadius`](structures-building.md#maxstructuresinsmallradius) | GUS | [Structures & building](structures-building.md) |
| [`MaxStructuresToAllowForPickupOverride`](structures-building.md#maxstructurestoallowforpickupoverride) | Game.ini | [Structures & building](structures-building.md) |
| [`MaxTamedDinos`](taming-tame-limits.md#maxtameddinos) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`MaxTamedDinos_SoftTameLimit`](taming-tame-limits.md#maxtameddinos_softtamelimit) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`MaxTamedDinos_SoftTameLimit_CountdownForDeletionDuration`](taming-tame-limits.md#maxtameddinos_softtamelimit_countdownfordeletionduration) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`MaxTribeLogs`](tribes-players.md#maxtribelogs) | Game.ini | [Tribes & players](tribes-players.md) |
| [`MaxTribesPerAlliance`](tribes-players.md#maxtribesperalliance) | Game.ini | [Tribes & players](tribes-players.md) |
| [`MaxTributeCharacters`](transfers-cluster.md#maxtributecharacters) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`MaxTributeDinos`](transfers-cluster.md#maxtributedinos) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`MaxTributeItems`](items-crafting-loot.md#maxtributeitems) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`MeshCheckingPercentageToFail`](structures-building.md#meshcheckingpercentagetofail) | Game.ini | [Structures & building](structures-building.md) |
| [`MeshCheckingRayDistance`](structures-building.md#meshcheckingraydistance) | Game.ini | [Structures & building](structures-building.md) |
| [`MeshCheckingSubdivisons`](structures-building.md#meshcheckingsubdivisons) | Game.ini | [Structures & building](structures-building.md) |
| [`MinDistanceBetweenBunkers`](structures-building.md#mindistancebetweenbunkers) | GUS | [Structures & building](structures-building.md) |
| [`MinDistanceBetweenBunkers`](structures-building.md#mindistancebetweenbunkers-gameini) | Game.ini | [Structures & building](structures-building.md) |
| [`MinimumDinoReuploadInterval`](transfers-cluster.md#minimumdinoreuploadinterval) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`MinimumTimebetweeninventoryRetrieval`](items-crafting-loot.md#minimumtimebetweeninventoryretrieval) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`ModValidationFailureWarnings`](chat-ui-admin.md#modvalidationfailurewarnings) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`MutagenLevelBoost`](breeding-imprinting.md#mutagenlevelboost) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`MutagenLevelBoost_Bred`](breeding-imprinting.md#mutagenlevelboost_bred) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`NeedsPowerToActivateAquaticCompartments`](structures-building.md#needspowertoactivateaquaticcompartments) | GUS | [Structures & building](structures-building.md) |
| [`bNeedsPowerToActivateAquaticCompartments`](structures-building.md#bneedspowertoactivateaquaticcompartments) | Game.ini | [Structures & building](structures-building.md) |
| [`NetModBanlistOverride`](server-mods-urls.md#netmodbanlistoverride) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`NextExtinctionEventUTC`](world-time-events.md#nextextinctioneventutc) | Game.ini | [World, time & events](world-time-events.md) |
| [`NightTimeSpeedScale`](world-time-events.md#nighttimespeedscale) | GUS | [World, time & events](world-time-events.md) |
| [`NonPermanentDiseases`](creatures-spawns-stats.md#nonpermanentdiseases) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`NoTributeDownloads`](transfers-cluster.md#notributedownloads) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`NPCReplacements`](creatures-spawns-stats.md#npcreplacements) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`NumGachasPerTribeForPenalty`](creatures-spawns-stats.md#numgachaspertribeforpenalty) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`OfficialDisableGenesisMissions`](missions-outposts-hexagons.md#officialdisablegenesismissions) | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`OnLoadItemQualityRatingClamp`](items-crafting-loot.md#onloaditemqualityratingclamp) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`OnLoadItemQualityRatingClamp`](items-crafting-loot.md#onloaditemqualityratingclamp-gameini) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`bOnlyAllowSpecifiedEngrams`](xp-levels.md#bonlyallowspecifiedengrams) | Game.ini | [XP & levels](xp-levels.md) |
| [`OnlyAutoDestroyCoreStructures`](decay-auto-destroy.md#onlyautodestroycorestructures) | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`OnlyDecayUnsnappedCoreStructures`](decay-auto-destroy.md#onlydecayunsnappedcorestructures) | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`OutpostAllowMaxStructuresNearby`](structures-building.md#outpostallowmaxstructuresnearby) | Game.ini | [Structures & building](structures-building.md) |
| [`OutpostSigilRewardMultiplier`](missions-outposts-hexagons.md#outpostsigilrewardmultiplier) | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`bOutpostsNoInitialDinosSP`](missions-outposts-hexagons.md#boutpostsnoinitialdinossp) | Game.ini | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`OverrideEngramEntries`](xp-levels.md#overrideengramentries) | Game.ini | [XP & levels](xp-levels.md) |
| [`OverrideMaxExperiencePointsDino`](xp-levels.md#overridemaxexperiencepointsdino) | Game.ini | [XP & levels](xp-levels.md) |
| [`OverrideMaxExperiencePointsPlayer`](xp-levels.md#overridemaxexperiencepointsplayer) | Game.ini | [XP & levels](xp-levels.md) |
| [`OverrideNamedEngramEntries`](xp-levels.md#overridenamedengramentries) | Game.ini | [XP & levels](xp-levels.md) |
| [`OverrideOfficialDifficulty`](xp-levels.md#overrideofficialdifficulty) | GUS | [XP & levels](xp-levels.md) |
| [`OverridePlayerLevelEngramPoints`](xp-levels.md#overrideplayerlevelengrampoints) | Game.ini | [XP & levels](xp-levels.md) |
| [`OverrideSecondsUntilBuriedTreasureAutoReveals`](missions-outposts-hexagons.md#overridesecondsuntilburiedtreasureautoreveals) | GUS | [Missions, outposts & hexagons](missions-outposts-hexagons.md) |
| [`OverrideStartTime`](world-time-events.md#overridestarttime) | GUS | [World, time & events](world-time-events.md) |
| [`OverrideStructurePlatformPrevention`](structures-building.md#overridestructureplatformprevention) | GUS | [Structures & building](structures-building.md) |
| [`OxygenSwimSpeedStatMultiplier`](creatures-spawns-stats.md#oxygenswimspeedstatmultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bPassiveDefensesDamageRiderlessDinos`](structures-building.md#bpassivedefensesdamageriderlessdinos) | Game.ini | [Structures & building](structures-building.md) |
| [`PassiveTameIntervalMultiplier`](taming-tame-limits.md#passivetameintervalmultiplier) | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| [`PerLevelStatsMultiplier_DinoTamed`](xp-levels.md#perlevelstatsmultiplier_dinotamed) | Game.ini | [XP & levels](xp-levels.md) |
| [`PerLevelStatsMultiplier_DinoTamed_Add`](xp-levels.md#perlevelstatsmultiplier_dinotamed_add) | Game.ini | [XP & levels](xp-levels.md) |
| [`PerLevelStatsMultiplier_DinoTamed_Affinity`](xp-levels.md#perlevelstatsmultiplier_dinotamed_affinity) | Game.ini | [XP & levels](xp-levels.md) |
| [`PerLevelStatsMultiplier_DinoWild`](xp-levels.md#perlevelstatsmultiplier_dinowild) | Game.ini | [XP & levels](xp-levels.md) |
| [`PerLevelStatsMultiplier_Player`](xp-levels.md#perlevelstatsmultiplier_player) | Game.ini | [XP & levels](xp-levels.md) |
| [`PerPlatformMaxStructuresMultiplier`](structures-building.md#perplatformmaxstructuresmultiplier) | GUS | [Structures & building](structures-building.md) |
| [`PersonalTamedDinosSaddleStructureCost`](taming-tame-limits.md#personaltameddinossaddlestructurecost) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`PhotoModeRangeLimit`](chat-ui-admin.md#photomoderangelimit) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`PlatformSaddleBuildAreaBoundsMultiplier`](structures-building.md#platformsaddlebuildareaboundsmultiplier) | GUS | [Structures & building](structures-building.md) |
| [`PlayerBaseStatMultipliers`](xp-levels.md#playerbasestatmultipliers) | Game.ini | [XP & levels](xp-levels.md) |
| [`PlayerCharacterFoodDrainMultiplier`](creatures-spawns-stats.md#playercharacterfooddrainmultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PlayerCharacterHealthRecoveryMultiplier`](creatures-spawns-stats.md#playercharacterhealthrecoverymultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PlayerCharacterStaminaDrainMultiplier`](creatures-spawns-stats.md#playercharacterstaminadrainmultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PlayerCharacterWaterDrainMultiplier`](creatures-spawns-stats.md#playercharacterwaterdrainmultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PlayerDamageMultiplier`](creatures-spawns-stats.md#playerdamagemultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PlayerHarvestingDamageMultiplier`](harvesting-resources.md#playerharvestingdamagemultiplier) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`PlayerResistanceMultiplier`](creatures-spawns-stats.md#playerresistancemultiplier) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PoopIntervalMultiplier`](breeding-imprinting.md#poopintervalmultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`PreventDinoTameClassNames`](taming-tame-limits.md#preventdinotameclassnames) | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| [`PreventDisableDefaultDinoTameClassNames`](taming-tame-limits.md#preventdisabledefaultdinotameclassnames) | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| [`PreventDiseases`](creatures-spawns-stats.md#preventdiseases) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PreventDownloadDinos`](transfers-cluster.md#preventdownloaddinos) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`PreventDownloadItems`](items-crafting-loot.md#preventdownloaditems) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`PreventDownloadSurvivors`](transfers-cluster.md#preventdownloadsurvivors) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`PreventDroppedItemPhysics`](items-crafting-loot.md#preventdroppeditemphysics) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`PreventItemTraitEffects`](items-crafting-loot.md#preventitemtraiteffects) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`bPreventItemTraitEffects`](items-crafting-loot.md#bpreventitemtraiteffects) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`PreventMateBoost`](breeding-imprinting.md#preventmateboost) | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| [`PreventMimicDinoClassNames`](creatures-spawns-stats.md#preventmimicdinoclassnames) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PreventNonClusterCharacterUploadsWithItems`](items-crafting-loot.md#preventnonclustercharacteruploadswithitems) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`PreventOfflinePvP`](pvp-pve-rules.md#preventofflinepvp) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`PreventOfflinePvPConnectionInvincibleInterval`](pvp-pve-rules.md#preventofflinepvpconnectioninvincibleinterval) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`PreventOfflinePvPInterval`](pvp-pve-rules.md#preventofflinepvpinterval) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`PreventOverworldBosses`](creatures-spawns-stats.md#preventoverworldbosses) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`bPreventOverworldBosses`](creatures-spawns-stats.md#bpreventoverworldbosses) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PreventPlannedStructureDecayReset`](decay-auto-destroy.md#preventplannedstructuredecayreset) | GUS | [Decay & auto-destroy](decay-auto-destroy.md) |
| [`PreventSpawnAnimations`](creatures-spawns-stats.md#preventspawnanimations) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`PreventStructurePainting`](structures-building.md#preventstructurepainting) | GUS | [Structures & building](structures-building.md) |
| [`PreventTekChemBenchBabies`](breeding-imprinting.md#preventtekchembenchbabies) | GUS | [Breeding & imprinting](breeding-imprinting.md) |
| [`bPreventTekChemBenchBabies`](breeding-imprinting.md#bpreventtekchembenchbabies) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`PreventTemplateOnSaddle`](structures-building.md#preventtemplateonsaddle) | GUS | [Structures & building](structures-building.md) |
| [`bPreventTemplateOnSaddle`](structures-building.md#bpreventtemplateonsaddle) | Game.ini | [Structures & building](structures-building.md) |
| [`PreventTransferForClassNames`](transfers-cluster.md#preventtransferforclassnames) | Game.ini | [Transfers & cluster](transfers-cluster.md) |
| [`PreventTribeAlliances`](tribes-players.md#preventtribealliances) | GUS | [Tribes & players](tribes-players.md) |
| [`PreventUploadDinos`](transfers-cluster.md#preventuploaddinos) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`PreventUploadItems`](items-crafting-loot.md#preventuploaditems) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`PreventUploadSurvivors`](transfers-cluster.md#preventuploadsurvivors) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`ProximityChat`](chat-ui-admin.md#proximitychat) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`ProximityChatInnerRadius`](chat-ui-admin.md#proximitychatinnerradius) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`ProximityChatOuterRadius`](chat-ui-admin.md#proximitychatouterradius) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`PvEAllowStructuresAtSupplyDrops`](pvp-pve-rules.md#pveallowstructuresatsupplydrops) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bPvEAllowTribeWar`](pvp-pve-rules.md#bpveallowtribewar) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bPvEAllowTribeWarCancel`](pvp-pve-rules.md#bpveallowtribewarcancel) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`PvEDinoDecayPeriodMultiplier`](pvp-pve-rules.md#pvedinodecayperiodmultiplier) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bPvEDisableFriendlyFire`](pvp-pve-rules.md#bpvedisablefriendlyfire) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`PvEStructureDecayPeriodMultiplier`](pvp-pve-rules.md#pvestructuredecayperiodmultiplier) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`PvPDinoDecay`](pvp-pve-rules.md#pvpdinodecay) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`PvPStructureDecay`](pvp-pve-rules.md#pvpstructuredecay) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`PvPZoneStructureDamageMultiplier`](pvp-pve-rules.md#pvpzonestructuredamagemultiplier) | Game.ini | [PvP / PvE rules](pvp-pve-rules.md) |
| [`RadiusStructuresInSmallRadius`](structures-building.md#radiusstructuresinsmallradius) | GUS | [Structures & building](structures-building.md) |
| [`RaidDinoCharacterFoodDrainMultiplier`](pvp-pve-rules.md#raiddinocharacterfooddrainmultiplier) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`RandomSupplyCratePoints`](items-crafting-loot.md#randomsupplycratepoints) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`RCONEnabled`](chat-ui-admin.md#rconenabled) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`RCONPort`](chat-ui-admin.md#rconport) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`RCONServerGameLogBuffer`](chat-ui-admin.md#rconservergamelogbuffer) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`ResourceNoReplenishRadiusPlayers`](harvesting-resources.md#resourcenoreplenishradiusplayers) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`ResourceNoReplenishRadiusStructures`](harvesting-resources.md#resourcenoreplenishradiusstructures) | Game.ini | [Harvesting & resources](harvesting-resources.md) |
| [`ResourcesRespawnPeriodMultiplier`](harvesting-resources.md#resourcesrespawnperiodmultiplier) | GUS | [Harvesting & resources](harvesting-resources.md) |
| [`RiderDinoCollision`](creatures-spawns-stats.md#riderdinocollision) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`RTSMaxRangeFromPlayerCharacterScale`](chat-ui-admin.md#rtsmaxrangefromplayercharacterscale) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`RTSModeNumSelectableDinosScale`](chat-ui-admin.md#rtsmodenumselectabledinosscale) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`RTSProximityToEnemyStructureScale`](structures-building.md#rtsproximitytoenemystructurescale) | Game.ini | [Structures & building](structures-building.md) |
| [`bSaveFormerTribeOwnerLog`](tribes-players.md#bsaveformertribeownerlog) | Game.ini | [Tribes & players](tribes-players.md) |
| [`ServerAdminPassword`](server-mods-urls.md#serveradminpassword) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`ServerAutoForceRespawnWildDinosInterval`](creatures-spawns-stats.md#serverautoforcerespawnwilddinosinterval) | GUS | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`ServerCrosshair`](chat-ui-admin.md#servercrosshair) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`ServerEnableMeshChecking`](structures-building.md#serverenablemeshchecking) | GUS | [Structures & building](structures-building.md) |
| [`ServerForceNoHUD`](chat-ui-admin.md#serverforcenohud) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`bServerGameLogEnabled`](chat-ui-admin.md#bservergamelogenabled) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`ServerGeneTraitSpawnRateMultiplier`](breeding-imprinting.md#servergenetraitspawnratemultiplier) | Game.ini | [Breeding & imprinting](breeding-imprinting.md) |
| [`ServerHardcore`](pvp-pve-rules.md#serverhardcore) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`ServerPassword`](server-mods-urls.md#serverpassword) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`ServerPVE`](pvp-pve-rules.md#serverpve) | GUS | [PvP / PvE rules](pvp-pve-rules.md) |
| [`bShowCreativeMode`](chat-ui-admin.md#bshowcreativemode) | Game.ini | [Chat, UI & admin](chat-ui-admin.md) |
| [`ShowFloatingDamageText`](chat-ui-admin.md#showfloatingdamagetext) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`ShowMapPlayerLocation`](chat-ui-admin.md#showmapplayerlocation) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`SingleplayerSettingsCorpseLifespanMultiplier`](items-crafting-loot.md#singleplayersettingscorpselifespanmultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`SpecialXPMultiplier`](xp-levels.md#specialxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`SpectatorPassword`](server-mods-urls.md#spectatorpassword) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`StartTimeHour`](world-time-events.md#starttimehour) | GUS | [World, time & events](world-time-events.md) |
| [`StructureDamageMultiplier`](structures-building.md#structuredamagemultiplier) | GUS | [Structures & building](structures-building.md) |
| [`StructureDamageRepairCooldown`](structures-building.md#structuredamagerepaircooldown) | Game.ini | [Structures & building](structures-building.md) |
| [`StructurePickupHoldDuration`](structures-building.md#structurepickupholdduration) | GUS | [Structures & building](structures-building.md) |
| [`StructurePickupTimeAfterPlacement`](structures-building.md#structurepickuptimeafterplacement) | GUS | [Structures & building](structures-building.md) |
| [`StructurePreventResourceRadiusMultiplier`](harvesting-resources.md#structurepreventresourceradiusmultiplier) | GUS | [Harvesting & resources](harvesting-resources.md) |
| [`StructureResistanceMultiplier`](structures-building.md#structureresistancemultiplier) | GUS | [Structures & building](structures-building.md) |
| [`SupplyCrateLootQualityMultiplier`](items-crafting-loot.md#supplycratelootqualitymultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`TamedDinoCharacterFoodDrainMultiplier`](creatures-spawns-stats.md#tameddinocharacterfooddrainmultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`TamedDinoClassDamageMultipliers`](creatures-spawns-stats.md#tameddinoclassdamagemultipliers) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`TamedDinoClassResistanceMultipliers`](creatures-spawns-stats.md#tameddinoclassresistancemultipliers) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`TamedDinoClassSpeedMultipliers`](creatures-spawns-stats.md#tameddinoclassspeedmultipliers) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`TamedDinoClassStaminaMultipliers`](creatures-spawns-stats.md#tameddinoclassstaminamultipliers) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`TamedDinoTorporDrainMultiplier`](creatures-spawns-stats.md#tameddinotorpordrainmultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`TamedKillXPMultiplier`](xp-levels.md#tamedkillxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`TamingSpeedMultiplier`](taming-tame-limits.md#tamingspeedmultiplier) | GUS | [Taming & tame limits](taming-tame-limits.md) |
| [`TheMaxStructuresInRange`](structures-building.md#themaxstructuresinrange) | GUS | [Structures & building](structures-building.md) |
| [`TimePeriodToHideDisconnectedPlayers`](tribes-players.md#timeperiodtohidedisconnectedplayers) | Game.ini | [Tribes & players](tribes-players.md) |
| [`TribeLogDestroyedEnemyStructures`](structures-building.md#tribelogdestroyedenemystructures) | GUS | [Structures & building](structures-building.md) |
| [`TribeNameChangeCooldown`](tribes-players.md#tribenamechangecooldown) | GUS | [Tribes & players](tribes-players.md) |
| [`TribeSlotReuseCooldown`](tribes-players.md#tribeslotreusecooldown) | Game.ini | [Tribes & players](tribes-players.md) |
| [`TribeTowerBonusMultiplier`](tribes-players.md#tribetowerbonusmultiplier) | Game.ini | [Tribes & players](tribes-players.md) |
| [`TributeCharacterExpirationSeconds`](transfers-cluster.md#tributecharacterexpirationseconds) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`TributeDinoExpirationSeconds`](transfers-cluster.md#tributedinoexpirationseconds) | GUS | [Transfers & cluster](transfers-cluster.md) |
| [`TributeItemExpirationSeconds`](items-crafting-loot.md#tributeitemexpirationseconds) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`UnclaimedKillXPMultiplier`](xp-levels.md#unclaimedkillxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`UpdateAllowedCheatersInterval`](chat-ui-admin.md#updateallowedcheatersinterval) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`UseCharacterTracker`](chat-ui-admin.md#usecharactertracker) | GUS | [Chat, UI & admin](chat-ui-admin.md) |
| [`UseCorpseLifeSpanMultiplier`](items-crafting-loot.md#usecorpselifespanmultiplier) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`bUseDinoLevelUpAnimations`](xp-levels.md#busedinolevelupanimations) | Game.ini | [XP & levels](xp-levels.md) |
| [`UseExclusiveList`](tribes-players.md#useexclusivelist) | GUS | [Tribes & players](tribes-players.md) |
| [`UseOnLoadClampItemQualityRating`](items-crafting-loot.md#useonloadclampitemqualityrating) | GUS | [Items, crafting & loot](items-crafting-loot.md) |
| [`bUseOnLoadClampItemQualityRating`](items-crafting-loot.md#buseonloadclampitemqualityrating) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`UseOptimizedHarvestingHealth`](harvesting-resources.md#useoptimizedharvestinghealth) | GUS | [Harvesting & resources](harvesting-resources.md) |
| [`bUseSingleplayerSettings`](xp-levels.md#busesingleplayersettings) | Game.ini | [XP & levels](xp-levels.md) |
| [`UseStructurePreventionVolumeTagString`](structures-building.md#usestructurepreventionvolumetagstring) | Game.ini | [Structures & building](structures-building.md) |
| [`bUseTameLimitForStructuresOnly`](taming-tame-limits.md#busetamelimitforstructuresonly) | Game.ini | [Taming & tame limits](taming-tame-limits.md) |
| [`ValgueroMemorialEntries`](world-time-events.md#valgueromemorialentries) | Game.ini | [World, time & events](world-time-events.md) |
| [`WildDinoCharacterFoodDrainMultiplier`](creatures-spawns-stats.md#wilddinocharacterfooddrainmultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`WildDinoTorporDrainMultiplier`](creatures-spawns-stats.md#wilddinotorpordrainmultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`WildFollowerSpawnChanceMultiplier`](creatures-spawns-stats.md#wildfollowerspawnchancemultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`WildFollowerSpawnCountMultiplier`](creatures-spawns-stats.md#wildfollowerspawncountmultiplier) | Game.ini | [Creatures, spawns & stats](creatures-spawns-stats.md) |
| [`WildKillXPMultiplier`](xp-levels.md#wildkillxpmultiplier) | Game.ini | [XP & levels](xp-levels.md) |
| [`WirelessCraftingRangeOverride`](items-crafting-loot.md#wirelesscraftingrangeoverride) | Game.ini | [Items, crafting & loot](items-crafting-loot.md) |
| [`WorldBuffScalingEfficacy`](world-time-events.md#worldbuffscalingefficacy) | Game.ini | [World, time & events](world-time-events.md) |
| [`WorldModifier`](server-mods-urls.md#worldmodifier) | GUS | [Server, mods & URLs](server-mods-urls.md) |
| [`XPMultiplier`](xp-levels.md#xpmultiplier) | GUS | [XP & levels](xp-levels.md) |
| [`YoungIceFoxDeathCooldown`](cryopods-companions.md#youngicefoxdeathcooldown) | GUS | [Cryopods & companions](cryopods-companions.md) |
| [`YoungIceFoxDeathCooldown`](cryopods-companions.md#youngicefoxdeathcooldown-gameini) | Game.ini | [Cryopods & companions](cryopods-companions.md) |

## Other sections

| File | Section | Keys |
|---|---|---|
| `GameUserSettings.ini` | `[SessionSettings]` | `SessionName` (set from `SESSION_NAME`) |
| `GameUserSettings.ini` | `[/Script/Engine.GameSession]` | `MaxPlayers` (default 70) |
| `GameUserSettings.ini` | `[MessageOfTheDay]` | `Message`, `Duration` |
