# Creatures, spawns & stats

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AllowFlyingStaminaRecovery` † | ✔ | bool = False |  | switch | Flying stamina recovery allowed | Flying stamina recovery not allowed |
| `AllowTekSuitPowersInGenesis` † | ✔ | bool = False |  | switch | Tek suit powers in genesis allowed | Tek suit powers in genesis not allowed |
| `AllowVariantDinoPacks` † | ✔ | bool = False |  | switch | Variant dino packs allowed | Variant dino packs not allowed |
| `DinoCharacterFoodDrainMultiplier` † | ✔ | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `DinoCharacterHealthRecoveryMultiplier` † | ✔ | float = 1 |  | ↑ recovery speed | Recovers faster | Recovers slower |
| `DinoCharacterStaminaDrainMultiplier` † | ✔ | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `DinoCountMultiplier` † | ✔ | float = 1 |  | ↑ wild creature count | More wild creatures | Fewer wild creatures; ~0 disables some spawners |
| `DinoDamageMultiplier` † | ✔ | float = 1 |  | ↑ damage dealt | More damage | Less damage |
| `DinoResistanceMultiplier` | ✔ × | float = 1 |  | ↑ damage creatures take | Creatures take more damage | Creatures take less damage (tougher) |
| `DisableTekLegsBoost` † | ✔ | bool = False |  | switch | Tek legs boost off | Tek legs boost on |
| `EnablePlayerMoveThroughAlly` | ✗ | bool = False |  | switch | Player move through ally on | Player move through ally off |
| `EnablePlayerMoveThroughSleeping` † | ✔ | bool = False |  | switch | Player move through sleeping on | Player move through sleeping off |
| `bForceCanRideFliers` | ✗ | bool = False |  | switch | Can ride fliers forced | Not forced |
| `ForceResetWildDinos` † | ✔ | bool = False |  | switch | Reset wild dinos forced | Not forced |
| `NonPermanentDiseases` † | ✔ | bool = False |  | switch | No n permanent diseases | N permanent diseases allowed |
| `OxygenSwimSpeedStatMultiplier` | ✔ × | float = 1 | yes | ↑ swim speed from oxygen | Oxygen levels give more swim speed | Less swim speed |
| `PlayerCharacterFoodDrainMultiplier` | ✔ × | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `PlayerCharacterHealthRecoveryMultiplier` | ✔ × | float = 1 |  | ↑ recovery speed | Recovers faster | Recovers slower |
| `PlayerCharacterStaminaDrainMultiplier` † | ✔ | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `PlayerCharacterWaterDrainMultiplier` | ✔ × | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `PlayerDamageMultiplier` † | ✔ | float = 1 |  | ↑ damage dealt | More damage | Less damage |
| `PlayerResistanceMultiplier` | ✔ × | float = 1 |  | ↑ damage players take | Players take more damage | Players take less damage (tougher) |
| `PreventDiseases` † | ✔ | bool = False |  | switch | Diseases blocked | Diseases allowed |
| `PreventOverworldBosses` † | ✔ | bool = False |  | switch | Overworld bosses blocked | Overworld bosses allowed |
| `PreventSpawnAnimations` † | ✔ | bool = False |  | switch | Spawn animations blocked | Spawn animations allowed |
| `RiderDinoCollision` † | ✔ | bool = False |  | switch | On: rider dino collision | Off |
| `ServerAutoForceRespawnWildDinosInterval` | ✗ | float = 0 |  | ↑ server auto force respawn wild dinos interval | Longer | Shorter |

Notes:

- `AllowFlyingStaminaRecovery`: When on, flyers recover stamina while flying.
- `AllowTekSuitPowersInGenesis`: When off, Tek suit powers are restricted in Genesis.
- `AllowVariantDinoPacks`: When on, variant creature pack entries are used when spawning.
- `DinoCharacterFoodDrainMultiplier`: Creature food drain x this.
- `DinoCharacterHealthRecoveryMultiplier`: Creature health recovery x this.
- `DinoCharacterStaminaDrainMultiplier`: Creature stamina drain x this.
- `DinoCountMultiplier`: Clamped and used in the wild spawn-count formula; ~0 also switches a spawner flag off. Load not confirmed.
- `DinoDamageMultiplier`: In this build it only affects the crab's attack; it has no effect on other creatures.
- `DisableTekLegsBoost`: When on, the Tek run boost is blocked.
- `EnablePlayerMoveThroughSleeping`: When on, players can walk through sleeping players.
- `ForceResetWildDinos`: When on, wild creatures are reset (respawned).
- `NonPermanentDiseases`: In the disease/buff processing loop: when on, buffs flagged as permanent are skipped, so diseases don't stay permanent.
- `PlayerCharacterStaminaDrainMultiplier`: Player stamina drain x this.
- `PlayerDamageMultiplier`: Player-dealt damage x this.
- `PreventDiseases`: When on, there are no diseases.
- `PreventOverworldBosses`: World-boss spawner and King Kaiju: when on, overworld bosses are not spawned.
- `PreventSpawnAnimations`: When on, the spawn animation bits are cleared: players appear without the wake-up animation.
- `RiderDinoCollision`: Affects collision between riders and creatures.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowVariantDinoPacks` (also GUS) † | ✔ | bool = False | switch | Variant dino packs allowed | Variant dino packs not allowed |
| `BaseTemperatureMultiplier` | ✔ × | float = 1 | ↑ base temperature | More / stronger | Less / weaker |
| `ConfigAddNPCSpawnEntriesContainer` |  | list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty) |  |  |  |
| `ConfigOverrideNPCSpawnEntriesContainer` |  | list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty) |  |  |  |
| `ConfigSubtractNPCSpawnEntriesContainer` |  | list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty) |  |  |  |
| `DinoClassDamageMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `DinoClassResistanceMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `DinoClassSpeedMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `DinoClassStaminaMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `DinoHairGrowthSpeedMultiplier` † | ✔ | float = 1 | ↑ speed | Faster | Slower |
| `DinoSpawnWeightMultipliers` |  | list of [`DinoSpawnWeightMultiplier`](list-settings.md#dinospawnweightmultipliers) = (empty) |  |  |  |
| `bDisableDinoRiding` † | ✔ | bool = False | switch | Dino riding off | Dino riding on |
| `bDisableTekLegsBoost` (also GUS) † | ✔ | bool = False | switch | Tek legs boost off | Tek legs boost on |
| `bEnablePlayerMoveThroughAlly` (also GUS) | ✗ | bool = False | switch | Player move through ally on | Player move through ally off |
| `bEnablePlayerMoveThroughSleeping` (also GUS) † | ✔ | bool = False | switch | Player move through sleeping on | Player move through sleeping off |
| `GachasOverTribeLimitPenalty` † | ✔ | float = 3 | ↑ penalty over gacha limit | Harsher penalty for gachas over the tribe limit | Milder |
| `HairGrowthSpeedMultiplier` † | ✔ | float = 0 | ↑ hair growth speed | Hair grows faster | Hair grows slower; 0 or less stops it |
| `MaxDinoBaseLevel` † | ✔ | int = 0 | ↑ max dino base level | Higher limit | Lower limit |
| `MaxFallSpeedMultiplier` | ✔ × | float = 1 | ↑ speed | Faster | Slower |
| `NPCReplacements` |  | list of [`ClassNameReplacement`](list-settings.md#npcreplacements) = (empty) |  |  |  |
| `NumGachasPerTribeForPenalty` † | ✔ | int = 100 | ↑ gachas before penalty | More gachas allowed before the penalty | Fewer |
| `PreventMimicDinoClassNames` |  | list of names = (empty): One creature class name per line, for example `PreventMimicDinoClassNames="Rex_Character_BP_C"`: creatures that copy other creatures cannot copy that class. |  |  |  |
| `bPreventOverworldBosses` (also GUS) † | ✔ | bool = False | switch | Overworld bosses blocked | Overworld bosses allowed |
| `TamedDinoCharacterFoodDrainMultiplier` | ✗ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `TamedDinoClassDamageMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `TamedDinoClassResistanceMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `TamedDinoClassSpeedMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `TamedDinoClassStaminaMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `TamedDinoTorporDrainMultiplier` | ✗ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `WildDinoCharacterFoodDrainMultiplier` | ✗ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `WildDinoTorporDrainMultiplier` | ✗ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `WildFollowerSpawnChanceMultiplier` † | ✔ | float = 1 | ↑ wild follower spawn chance | More / higher | Less / lower |
| `WildFollowerSpawnCountMultiplier` † | ✔ | float = 1 | ↑ wild follower spawn count | More / higher | Less / lower |

Notes:

- `bAllowVariantDinoPacks`: When on, variant creature pack entries are used when spawning.
- `DinoHairGrowthSpeedMultiplier`: Sheep wool / Archelon algae: time to full = base time / this; higher = faster regrowth.
- `bDisableDinoRiding`: When on, creatures can't be ridden.
- `bDisableTekLegsBoost`: When on, the Tek run boost is blocked.
- `bEnablePlayerMoveThroughSleeping`: When on, players can walk through sleeping players.
- `GachasOverTribeLimitPenalty`: Gacha digestion time × this when the tribe has more gachas than NumGachasPerTribeForPenalty.
- `HairGrowthSpeedMultiplier`: Growth += dt x this / species time; 0 or less disables hair growth.
- `MaxDinoBaseLevel`: If > 0, wild creature base level is capped to this.
- `NumGachasPerTribeForPenalty`: Gacha: if ≥ 0, the tribe's gacha count above this triggers GachasOverTribeLimitPenalty.
- `bPreventOverworldBosses`: World-boss spawner and King Kaiju: when on, overworld bosses are not spawned.
- `WildFollowerSpawnChanceMultiplier`: Affects wild pack followers.
- `WildFollowerSpawnCountMultiplier`: Affects wild pack followers.
