# Creatures, spawns & stats

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`AllowFlyingStaminaRecovery`](#allowflyingstaminarecovery) | bool = False | Flying stamina recovery allowed |
| [`AllowTekSuitPowersInGenesis`](#allowteksuitpowersingenesis) | bool = False | Tek suit powers in genesis allowed |
| [`AllowVariantDinoPacks`](#allowvariantdinopacks) | bool = False | Variant dino packs allowed |
| [`DinoCharacterFoodDrainMultiplier`](#dinocharacterfooddrainmultiplier) | float = 1 | ↑ drain rate |
| [`DinoCharacterHealthRecoveryMultiplier`](#dinocharacterhealthrecoverymultiplier) | float = 1 | ↑ recovery speed |
| [`DinoCharacterStaminaDrainMultiplier`](#dinocharacterstaminadrainmultiplier) | float = 1 | ↑ drain rate |
| [`DinoCountMultiplier`](#dinocountmultiplier) | float = 1 | ↑ wild creature count |
| [`DinoDamageMultiplier`](#dinodamagemultiplier) | float = 1 | ↑ damage dealt |
| [`DinoResistanceMultiplier`](#dinoresistancemultiplier) | float = 1 | ↑ damage creatures take |
| [`DisableTekLegsBoost`](#disableteklegsboost) | bool = False | Tek legs boost off |
| [`EnablePlayerMoveThroughAlly`](#enableplayermovethroughally) | bool = False | Player move through ally on |
| [`EnablePlayerMoveThroughSleeping`](#enableplayermovethroughsleeping) | bool = False | Player move through sleeping on |
| [`bForceCanRideFliers`](#bforcecanridefliers) | bool = False | Can ride fliers forced |
| [`ForceResetWildDinos`](#forceresetwilddinos) | bool = False | Reset wild dinos forced |
| [`NonPermanentDiseases`](#nonpermanentdiseases) | bool = False | No n permanent diseases |
| [`OxygenSwimSpeedStatMultiplier`](#oxygenswimspeedstatmultiplier) | float = 1 | ↑ swim speed from oxygen |
| [`PlayerCharacterFoodDrainMultiplier`](#playercharacterfooddrainmultiplier) | float = 1 | ↑ drain rate |
| [`PlayerCharacterHealthRecoveryMultiplier`](#playercharacterhealthrecoverymultiplier) | float = 1 | ↑ recovery speed |
| [`PlayerCharacterStaminaDrainMultiplier`](#playercharacterstaminadrainmultiplier) | float = 1 | ↑ drain rate |
| [`PlayerCharacterWaterDrainMultiplier`](#playercharacterwaterdrainmultiplier) | float = 1 | ↑ drain rate |
| [`PlayerDamageMultiplier`](#playerdamagemultiplier) | float = 1 | ↑ damage dealt |
| [`PlayerResistanceMultiplier`](#playerresistancemultiplier) | float = 1 | ↑ damage players take |
| [`PreventDiseases`](#preventdiseases) | bool = False | Diseases blocked |
| [`PreventOverworldBosses`](#preventoverworldbosses) | bool = False | Overworld bosses blocked |
| [`PreventSpawnAnimations`](#preventspawnanimations) | bool = False | Spawn animations blocked |
| [`RiderDinoCollision`](#riderdinocollision) | bool = False | On: rider dino collision |
| [`ServerAutoForceRespawnWildDinosInterval`](#serverautoforcerespawnwilddinosinterval) | float = 0 | ↑ server auto force respawn wild dinos interval |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bAllowVariantDinoPacks`](#ballowvariantdinopacks) (also GUS) | bool = False | Variant dino packs allowed |
| [`BaseTemperatureMultiplier`](#basetemperaturemultiplier) | float = 1 | ↑ base temperature |
| [`ConfigAddNPCSpawnEntriesContainer`](#configaddnpcspawnentriescontainer) | list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty) |  |
| [`ConfigOverrideNPCSpawnEntriesContainer`](#configoverridenpcspawnentriescontainer) | list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty) |  |
| [`ConfigSubtractNPCSpawnEntriesContainer`](#configsubtractnpcspawnentriescontainer) | list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty) |  |
| [`DinoClassDamageMultipliers`](#dinoclassdamagemultipliers) | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |
| [`DinoClassResistanceMultipliers`](#dinoclassresistancemultipliers) | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |
| [`DinoClassSpeedMultipliers`](#dinoclassspeedmultipliers) | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |
| [`DinoClassStaminaMultipliers`](#dinoclassstaminamultipliers) | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |
| [`DinoHairGrowthSpeedMultiplier`](#dinohairgrowthspeedmultiplier) | float = 1 | ↑ speed |
| [`DinoSpawnWeightMultipliers`](#dinospawnweightmultipliers) | list of [`DinoSpawnWeightMultiplier`](list-settings.md#dinospawnweightmultipliers) = (empty) |  |
| [`bDisableDinoRiding`](#bdisabledinoriding) | bool = False | Dino riding off |
| [`bDisableTekLegsBoost`](#bdisableteklegsboost) (also GUS) | bool = False | Tek legs boost off |
| [`bEnablePlayerMoveThroughAlly`](#benableplayermovethroughally) (also GUS) | bool = False | Player move through ally on |
| [`bEnablePlayerMoveThroughSleeping`](#benableplayermovethroughsleeping) (also GUS) | bool = False | Player move through sleeping on |
| [`GachasOverTribeLimitPenalty`](#gachasovertribelimitpenalty) | float = 3 | ↑ penalty over gacha limit |
| [`HairGrowthSpeedMultiplier`](#hairgrowthspeedmultiplier) | float = 0 | ↑ hair growth speed |
| [`MaxDinoBaseLevel`](#maxdinobaselevel) | int = 0 | ↑ max dino base level |
| [`MaxFallSpeedMultiplier`](#maxfallspeedmultiplier) | float = 1 | ↑ speed |
| [`NPCReplacements`](#npcreplacements) | list of [`ClassNameReplacement`](list-settings.md#npcreplacements) = (empty) |  |
| [`NumGachasPerTribeForPenalty`](#numgachaspertribeforpenalty) | int = 100 | ↑ gachas before penalty |
| [`PreventMimicDinoClassNames`](#preventmimicdinoclassnames) | list of names = (empty): One creature class name per line, for example `PreventMimicDinoClassNames="Rex_Character_BP_C"`: creatures that copy other creatures cannot copy that class. |  |
| [`bPreventOverworldBosses`](#bpreventoverworldbosses) (also GUS) | bool = False | Overworld bosses blocked |
| [`TamedDinoCharacterFoodDrainMultiplier`](#tameddinocharacterfooddrainmultiplier) | float = 1 | ↑ drain rate |
| [`TamedDinoClassDamageMultipliers`](#tameddinoclassdamagemultipliers) | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |
| [`TamedDinoClassResistanceMultipliers`](#tameddinoclassresistancemultipliers) | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |
| [`TamedDinoClassSpeedMultipliers`](#tameddinoclassspeedmultipliers) | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |
| [`TamedDinoClassStaminaMultipliers`](#tameddinoclassstaminamultipliers) | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |
| [`TamedDinoTorporDrainMultiplier`](#tameddinotorpordrainmultiplier) | float = 1 | ↑ drain rate |
| [`WildDinoCharacterFoodDrainMultiplier`](#wilddinocharacterfooddrainmultiplier) | float = 1 | ↑ drain rate |
| [`WildDinoTorporDrainMultiplier`](#wilddinotorpordrainmultiplier) | float = 1 | ↑ drain rate |
| [`WildFollowerSpawnChanceMultiplier`](#wildfollowerspawnchancemultiplier) | float = 1 | ↑ wild follower spawn chance |
| [`WildFollowerSpawnCountMultiplier`](#wildfollowerspawncountmultiplier) | float = 1 | ↑ wild follower spawn count |

## Key details

### `AllowFlyingStaminaRecovery`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Flying stamina recovery allowed
- False: Flying stamina recovery not allowed
- Note: When on, flyers recover stamina while flying.

### `AllowTekSuitPowersInGenesis`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Tek suit powers in genesis allowed
- False: Tek suit powers in genesis not allowed
- Note: When off, Tek suit powers are restricted in Genesis.

### `AllowVariantDinoPacks`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Variant dino packs allowed
- False: Variant dino packs not allowed
- Note: When on, variant creature pack entries are used when spawning.

### `DinoCharacterFoodDrainMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower
- Note: Creature food drain x this.

### `DinoCharacterHealthRecoveryMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ recovery speed
- Raised: Recovers faster
- Lowered: Recovers slower
- Note: Creature health recovery x this.

### `DinoCharacterStaminaDrainMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower
- Note: Creature stamina drain x this.

### `DinoCountMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ wild creature count
- Raised: More wild creatures
- Lowered: Fewer wild creatures; ~0 disables some spawners
- Note: Clamped and used in the wild spawn-count formula; ~0 also switches a spawner flag off. Load not confirmed.

### `DinoDamageMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ damage dealt
- Raised: More damage
- Lowered: Less damage
- Note: In this build it only affects the crab's attack; it has no effect on other creatures.

### `DinoResistanceMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ damage creatures take
- Raised: Creatures take more damage
- Lowered: Creatures take less damage (tougher)

### `DisableTekLegsBoost`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Tek legs boost off
- False: Tek legs boost on
- Note: When on, the Tek run boost is blocked.

### `EnablePlayerMoveThroughAlly`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Player move through ally on
- False: Player move through ally off

### `EnablePlayerMoveThroughSleeping`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Player move through sleeping on
- False: Player move through sleeping off
- Note: When on, players can walk through sleeping players.

### `bForceCanRideFliers`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Can ride fliers forced
- False: Not forced

### `ForceResetWildDinos`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Reset wild dinos forced
- False: Not forced
- Note: When on, wild creatures are reset (respawned).

### `NonPermanentDiseases`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: No n permanent diseases
- False: N permanent diseases allowed
- Note: In the disease/buff processing loop: when on, buffs flagged as permanent are skipped, so diseases don't stay permanent.

### `OxygenSwimSpeedStatMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✔ ×
- Raising changes: ↑ swim speed from oxygen
- Raised: Oxygen levels give more swim speed
- Lowered: Less swim speed

### `PlayerCharacterFoodDrainMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower

### `PlayerCharacterHealthRecoveryMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ recovery speed
- Raised: Recovers faster
- Lowered: Recovers slower

### `PlayerCharacterStaminaDrainMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower
- Note: Player stamina drain x this.

### `PlayerCharacterWaterDrainMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower

### `PlayerDamageMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ damage dealt
- Raised: More damage
- Lowered: Less damage
- Note: Player-dealt damage x this.

### `PlayerResistanceMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ damage players take
- Raised: Players take more damage
- Lowered: Players take less damage (tougher)

### `PreventDiseases`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Diseases blocked
- False: Diseases allowed
- Note: When on, there are no diseases.

### `PreventOverworldBosses`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Overworld bosses blocked
- False: Overworld bosses allowed
- Note: World-boss spawner and King Kaiju: when on, overworld bosses are not spawned.

### `PreventSpawnAnimations`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Spawn animations blocked
- False: Spawn animations allowed
- Note: When on, the spawn animation bits are cleared: players appear without the wake-up animation.

### `RiderDinoCollision`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: rider dino collision
- False: Off
- Note: Affects collision between riders and creatures.

### `ServerAutoForceRespawnWildDinosInterval`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✗
- Raising changes: ↑ server auto force respawn wild dinos interval
- Raised: Longer
- Lowered: Shorter

### `bAllowVariantDinoPacks`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Variant dino packs allowed
- False: Variant dino packs not allowed
- Note: When on, variant creature pack entries are used when spawning.

### `BaseTemperatureMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ base temperature
- Raised: More / stronger
- Lowered: Less / weaker

### `ConfigAddNPCSpawnEntriesContainer`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty)

### `ConfigOverrideNPCSpawnEntriesContainer`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty)

### `ConfigSubtractNPCSpawnEntriesContainer`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty)

### `DinoClassDamageMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty)

### `DinoClassResistanceMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty)

### `DinoClassSpeedMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty)

### `DinoClassStaminaMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty)

### `DinoHairGrowthSpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ speed
- Raised: Faster
- Lowered: Slower
- Note: Sheep wool / Archelon algae: time to full = base time / this; higher = faster regrowth.

### `DinoSpawnWeightMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`DinoSpawnWeightMultiplier`](list-settings.md#dinospawnweightmultipliers) = (empty)

### `bDisableDinoRiding`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Dino riding off
- False: Dino riding on
- Note: When on, creatures can't be ridden.

### `bDisableTekLegsBoost`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Tek legs boost off
- False: Tek legs boost on
- Note: When on, the Tek run boost is blocked.

### `bEnablePlayerMoveThroughAlly`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✗
- True: Player move through ally on
- False: Player move through ally off

### `bEnablePlayerMoveThroughSleeping`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Player move through sleeping on
- False: Player move through sleeping off
- Note: When on, players can walk through sleeping players.

### `GachasOverTribeLimitPenalty`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 3
- Confirmed: ✔
- Raising changes: ↑ penalty over gacha limit
- Raised: Harsher penalty for gachas over the tribe limit
- Lowered: Milder
- Note: Gacha digestion time × this when the tribe has more gachas than NumGachasPerTribeForPenalty.

### `HairGrowthSpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ hair growth speed
- Raised: Hair grows faster
- Lowered: Hair grows slower; 0 or less stops it
- Note: Growth += dt x this / species time; 0 or less disables hair growth.

### `MaxDinoBaseLevel`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✔
- Raising changes: ↑ max dino base level
- Raised: Higher limit
- Lowered: Lower limit
- Note: If > 0, wild creature base level is capped to this.

### `MaxFallSpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ speed
- Raised: Faster
- Lowered: Slower

### `NPCReplacements`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassNameReplacement`](list-settings.md#npcreplacements) = (empty)

### `NumGachasPerTribeForPenalty`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 100
- Confirmed: ✔
- Raising changes: ↑ gachas before penalty
- Raised: More gachas allowed before the penalty
- Lowered: Fewer
- Note: Gacha: if ≥ 0, the tribe's gacha count above this triggers GachasOverTribeLimitPenalty.

### `PreventMimicDinoClassNames`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of names = (empty): One creature class name per line, for example `PreventMimicDinoClassNames="Rex_Character_BP_C"`: creatures that copy other creatures cannot copy that class.

### `bPreventOverworldBosses`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Overworld bosses blocked
- False: Overworld bosses allowed
- Note: World-boss spawner and King Kaiju: when on, overworld bosses are not spawned.

### `TamedDinoCharacterFoodDrainMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✗
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower

### `TamedDinoClassDamageMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty)

### `TamedDinoClassResistanceMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty)

### `TamedDinoClassSpeedMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty)

### `TamedDinoClassStaminaMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty)

### `TamedDinoTorporDrainMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✗
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower

### `WildDinoCharacterFoodDrainMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✗
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower

### `WildDinoTorporDrainMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✗
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower

### `WildFollowerSpawnChanceMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ wild follower spawn chance
- Raised: More / higher
- Lowered: Less / lower
- Note: Affects wild pack followers.

### `WildFollowerSpawnCountMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ wild follower spawn count
- Raised: More / higher
- Lowered: Less / lower
- Note: Affects wild pack followers.
