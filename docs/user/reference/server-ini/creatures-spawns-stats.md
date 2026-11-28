# Creatures, spawns & stats

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AllowFlyingStaminaRecovery` [†](#note-gus-allowflyingstaminarecovery) | ✔ | bool = False |  | switch | Flying stamina recovery allowed | Flying stamina recovery not allowed |
| `AllowTekSuitPowersInGenesis` [†](#note-gus-allowteksuitpowersingenesis) | ✔ | bool = False |  | switch | Tek suit powers in genesis allowed | Tek suit powers in genesis not allowed |
| `AllowVariantDinoPacks` [†](#note-gus-allowvariantdinopacks) | ✔ | bool = False |  | switch | Variant dino packs allowed | Variant dino packs not allowed |
| `DinoCharacterFoodDrainMultiplier` [†](#note-gus-dinocharacterfooddrainmultiplier) | ✔ | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `DinoCharacterHealthRecoveryMultiplier` [†](#note-gus-dinocharacterhealthrecoverymultiplier) | ✔ | float = 1 |  | ↑ recovery speed | Recovers faster | Recovers slower |
| `DinoCharacterStaminaDrainMultiplier` [†](#note-gus-dinocharacterstaminadrainmultiplier) | ✔ | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `DinoCountMultiplier` [†](#note-gus-dinocountmultiplier) | ✔ | float = 1 |  | ↑ wild creature count | More wild creatures | Fewer wild creatures; ~0 disables some spawners |
| `DinoDamageMultiplier` [†](#note-gus-dinodamagemultiplier) | ✔ | float = 1 |  | ↑ damage dealt | More damage | Less damage |
| `DinoResistanceMultiplier` | ✔ × | float = 1 |  | ↑ damage creatures take | Creatures take more damage | Creatures take less damage (tougher) |
| `DisableTekLegsBoost` [†](#note-gus-disableteklegsboost) | ✔ | bool = False |  | switch | Tek legs boost off | Tek legs boost on |
| `EnablePlayerMoveThroughAlly` | ✗ | bool = False |  | switch | Player move through ally on | Player move through ally off |
| `EnablePlayerMoveThroughSleeping` [†](#note-gus-enableplayermovethroughsleeping) | ✔ | bool = False |  | switch | Player move through sleeping on | Player move through sleeping off |
| `bForceCanRideFliers` | ✗ | bool = False |  | switch | Can ride fliers forced | Not forced |
| `ForceResetWildDinos` [†](#note-gus-forceresetwilddinos) | ✔ | bool = False |  | switch | Reset wild dinos forced | Not forced |
| `NonPermanentDiseases` [†](#note-gus-nonpermanentdiseases) | ✔ | bool = False |  | switch | No n permanent diseases | N permanent diseases allowed |
| `OxygenSwimSpeedStatMultiplier` | ✔ × | float = 1 | yes | ↑ swim speed from oxygen | Oxygen levels give more swim speed | Less swim speed |
| `PlayerCharacterFoodDrainMultiplier` | ✔ × | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `PlayerCharacterHealthRecoveryMultiplier` | ✔ × | float = 1 |  | ↑ recovery speed | Recovers faster | Recovers slower |
| `PlayerCharacterStaminaDrainMultiplier` [†](#note-gus-playercharacterstaminadrainmultiplier) | ✔ | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `PlayerCharacterWaterDrainMultiplier` | ✔ × | float = 1 |  | ↑ drain rate | Drains faster | Drains slower |
| `PlayerDamageMultiplier` [†](#note-gus-playerdamagemultiplier) | ✔ | float = 1 |  | ↑ damage dealt | More damage | Less damage |
| `PlayerResistanceMultiplier` | ✔ × | float = 1 |  | ↑ damage players take | Players take more damage | Players take less damage (tougher) |
| `PreventDiseases` [†](#note-gus-preventdiseases) | ✔ | bool = False |  | switch | Diseases blocked | Diseases allowed |
| `PreventOverworldBosses` [†](#note-gus-preventoverworldbosses) | ✔ | bool = False |  | switch | Overworld bosses blocked | Overworld bosses allowed |
| `PreventSpawnAnimations` [†](#note-gus-preventspawnanimations) | ✔ | bool = False |  | switch | Spawn animations blocked | Spawn animations allowed |
| `RiderDinoCollision` [†](#note-gus-riderdinocollision) | ✔ | bool = False |  | switch | On: rider dino collision | Off |
| `ServerAutoForceRespawnWildDinosInterval` | ✗ | float = 0 |  | ↑ server auto force respawn wild dinos interval | Longer | Shorter |

Notes:

- <a id="note-gus-allowflyingstaminarecovery"></a>`AllowFlyingStaminaRecovery`: When on, flyers recover stamina while flying.
- <a id="note-gus-allowteksuitpowersingenesis"></a>`AllowTekSuitPowersInGenesis`: When off, Tek suit powers are restricted in Genesis.
- <a id="note-gus-allowvariantdinopacks"></a>`AllowVariantDinoPacks`: When on, variant creature pack entries are used when spawning.
- <a id="note-gus-dinocharacterfooddrainmultiplier"></a>`DinoCharacterFoodDrainMultiplier`: Creature food drain x this.
- <a id="note-gus-dinocharacterhealthrecoverymultiplier"></a>`DinoCharacterHealthRecoveryMultiplier`: Creature health recovery x this.
- <a id="note-gus-dinocharacterstaminadrainmultiplier"></a>`DinoCharacterStaminaDrainMultiplier`: Creature stamina drain x this.
- <a id="note-gus-dinocountmultiplier"></a>`DinoCountMultiplier`: Clamped and used in the wild spawn-count formula; ~0 also switches a spawner flag off. Load not confirmed.
- <a id="note-gus-dinodamagemultiplier"></a>`DinoDamageMultiplier`: In this build it only affects the crab's attack; it has no effect on other creatures.
- <a id="note-gus-disableteklegsboost"></a>`DisableTekLegsBoost`: When on, the Tek run boost is blocked.
- <a id="note-gus-enableplayermovethroughsleeping"></a>`EnablePlayerMoveThroughSleeping`: When on, players can walk through sleeping players.
- <a id="note-gus-forceresetwilddinos"></a>`ForceResetWildDinos`: When on, wild creatures are reset (respawned).
- <a id="note-gus-nonpermanentdiseases"></a>`NonPermanentDiseases`: In the disease/buff processing loop: when on, buffs flagged as permanent are skipped, so diseases don't stay permanent.
- <a id="note-gus-playercharacterstaminadrainmultiplier"></a>`PlayerCharacterStaminaDrainMultiplier`: Player stamina drain x this.
- <a id="note-gus-playerdamagemultiplier"></a>`PlayerDamageMultiplier`: Player-dealt damage x this.
- <a id="note-gus-preventdiseases"></a>`PreventDiseases`: When on, there are no diseases.
- <a id="note-gus-preventoverworldbosses"></a>`PreventOverworldBosses`: World-boss spawner and King Kaiju: when on, overworld bosses are not spawned.
- <a id="note-gus-preventspawnanimations"></a>`PreventSpawnAnimations`: When on, the spawn animation bits are cleared: players appear without the wake-up animation.
- <a id="note-gus-riderdinocollision"></a>`RiderDinoCollision`: Affects collision between riders and creatures.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowVariantDinoPacks` (also GUS) [†](#note-game-ballowvariantdinopacks) | ✔ | bool = False | switch | Variant dino packs allowed | Variant dino packs not allowed |
| `BaseTemperatureMultiplier` | ✔ × | float = 1 | ↑ base temperature | More / stronger | Less / weaker |
| `ConfigAddNPCSpawnEntriesContainer` |  | list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty) |  |  |  |
| `ConfigOverrideNPCSpawnEntriesContainer` |  | list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty) |  |  |  |
| `ConfigSubtractNPCSpawnEntriesContainer` |  | list of [`ConfigNPCSpawnEntriesContainer`](list-settings.md#configaddnpcspawnentriescontainer-configoverridenpcspawnentriescontainer-configsubtractnpcspawnentriescontainer) = (empty) |  |  |  |
| `DinoClassDamageMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `DinoClassResistanceMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `DinoClassSpeedMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `DinoClassStaminaMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `DinoHairGrowthSpeedMultiplier` [†](#note-game-dinohairgrowthspeedmultiplier) | ✔ | float = 1 | ↑ speed | Faster | Slower |
| `DinoSpawnWeightMultipliers` |  | list of [`DinoSpawnWeightMultiplier`](list-settings.md#dinospawnweightmultipliers) = (empty) |  |  |  |
| `bDisableDinoRiding` [†](#note-game-bdisabledinoriding) | ✔ | bool = False | switch | Dino riding off | Dino riding on |
| `bDisableTekLegsBoost` (also GUS) [†](#note-game-bdisableteklegsboost) | ✔ | bool = False | switch | Tek legs boost off | Tek legs boost on |
| `bEnablePlayerMoveThroughAlly` (also GUS) | ✗ | bool = False | switch | Player move through ally on | Player move through ally off |
| `bEnablePlayerMoveThroughSleeping` (also GUS) [†](#note-game-benableplayermovethroughsleeping) | ✔ | bool = False | switch | Player move through sleeping on | Player move through sleeping off |
| `GachasOverTribeLimitPenalty` [†](#note-game-gachasovertribelimitpenalty) | ✔ | float = 3 | ↑ penalty over gacha limit | Harsher penalty for gachas over the tribe limit | Milder |
| `HairGrowthSpeedMultiplier` [†](#note-game-hairgrowthspeedmultiplier) | ✔ | float = 0 | ↑ hair growth speed | Hair grows faster | Hair grows slower; 0 or less stops it |
| `MaxDinoBaseLevel` [†](#note-game-maxdinobaselevel) | ✔ | int = 0 | ↑ max dino base level | Higher limit | Lower limit |
| `MaxFallSpeedMultiplier` | ✔ × | float = 1 | ↑ speed | Faster | Slower |
| `NPCReplacements` |  | list of [`ClassNameReplacement`](list-settings.md#npcreplacements) = (empty) |  |  |  |
| `NumGachasPerTribeForPenalty` [†](#note-game-numgachaspertribeforpenalty) | ✔ | int = 100 | ↑ gachas before penalty | More gachas allowed before the penalty | Fewer |
| `PreventMimicDinoClassNames` |  | list of names = (empty): One creature class name per line, for example `PreventMimicDinoClassNames="Rex_Character_BP_C"`: creatures that copy other creatures cannot copy that class. |  |  |  |
| `bPreventOverworldBosses` (also GUS) [†](#note-game-bpreventoverworldbosses) | ✔ | bool = False | switch | Overworld bosses blocked | Overworld bosses allowed |
| `TamedDinoCharacterFoodDrainMultiplier` | ✗ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `TamedDinoClassDamageMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `TamedDinoClassResistanceMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `TamedDinoClassSpeedMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `TamedDinoClassStaminaMultipliers` |  | list of [`ClassMultiplier`](list-settings.md#classmultiplier-keys) = (empty) |  |  |  |
| `TamedDinoTorporDrainMultiplier` | ✗ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `WildDinoCharacterFoodDrainMultiplier` | ✗ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `WildDinoTorporDrainMultiplier` | ✗ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `WildFollowerSpawnChanceMultiplier` [†](#note-game-wildfollowerspawnchancemultiplier) | ✔ | float = 1 | ↑ wild follower spawn chance | More / higher | Less / lower |
| `WildFollowerSpawnCountMultiplier` [†](#note-game-wildfollowerspawncountmultiplier) | ✔ | float = 1 | ↑ wild follower spawn count | More / higher | Less / lower |

Notes:

- <a id="note-game-ballowvariantdinopacks"></a>`bAllowVariantDinoPacks`: When on, variant creature pack entries are used when spawning.
- <a id="note-game-dinohairgrowthspeedmultiplier"></a>`DinoHairGrowthSpeedMultiplier`: Sheep wool / Archelon algae: time to full = base time / this; higher = faster regrowth.
- <a id="note-game-bdisabledinoriding"></a>`bDisableDinoRiding`: When on, creatures can't be ridden.
- <a id="note-game-bdisableteklegsboost"></a>`bDisableTekLegsBoost`: When on, the Tek run boost is blocked.
- <a id="note-game-benableplayermovethroughsleeping"></a>`bEnablePlayerMoveThroughSleeping`: When on, players can walk through sleeping players.
- <a id="note-game-gachasovertribelimitpenalty"></a>`GachasOverTribeLimitPenalty`: Gacha digestion time × this when the tribe has more gachas than NumGachasPerTribeForPenalty.
- <a id="note-game-hairgrowthspeedmultiplier"></a>`HairGrowthSpeedMultiplier`: Growth += dt x this / species time; 0 or less disables hair growth.
- <a id="note-game-maxdinobaselevel"></a>`MaxDinoBaseLevel`: If > 0, wild creature base level is capped to this.
- <a id="note-game-numgachaspertribeforpenalty"></a>`NumGachasPerTribeForPenalty`: Gacha: if ≥ 0, the tribe's gacha count above this triggers GachasOverTribeLimitPenalty.
- <a id="note-game-bpreventoverworldbosses"></a>`bPreventOverworldBosses`: World-boss spawner and King Kaiju: when on, overworld bosses are not spawned.
- <a id="note-game-wildfollowerspawnchancemultiplier"></a>`WildFollowerSpawnChanceMultiplier`: Affects wild pack followers.
- <a id="note-game-wildfollowerspawncountmultiplier"></a>`WildFollowerSpawnCountMultiplier`: Affects wild pack followers.
