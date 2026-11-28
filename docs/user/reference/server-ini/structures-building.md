# Structures & building

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AllowBunkerModulesAboveGround` † | ✔ | bool = False |  | switch | Bunker modules above ground allowed | Bunker modules above ground not allowed |
| `AllowBunkerModulesInPreventionZones` † | ✔ | bool = False |  | switch | Bunker modules in prevention zones allowed | Bunker modules in prevention zones not allowed |
| `AllowBunkersInPreventionZones` † | ✔ | bool = False |  | switch | Bunkers in prevention zones allowed | Bunkers in prevention zones not allowed |
| `AllowCrateSpawnsOnTopOfStructures` † | ✔ | bool = False |  | switch | Crate spawns on top of structures allowed | Crate spawns on top of structures not allowed |
| `AllowDeprecatedStructures` † | ✗ | bool = False |  | switch | Deprecated structures allowed | Deprecated structures not allowed |
| `AllowDinoAIInsideBunkers` † | ✔ | bool = True | yes | switch | Dino AI inside bunkers allowed | Dino AI inside bunkers not allowed |
| `AllowMultipleAttachedC4` † | ✔ | bool = False |  | switch | Multiple attached c 4 allowed | Multiple attached c 4 not allowed |
| `AllowRidingDinosInsideBunkers` † | ✔ | bool = True | yes | switch | Riding dinos inside bunkers allowed | Riding dinos inside bunkers not allowed |
| `AlwaysAllowStructurePickup` † | ✔ | bool = True | yes | switch | On: always allow structure pickup | Off |
| `AnchoredVesselCheckRadius` † | ✗ | int = 30000 |  | ↑ anchored vessel check radius | Larger area | Smaller area |
| `BunkerUnderHPThresholdDmgMultiplier` † | ✔ | float = 0.05 | yes | ↑ damage to weakened bunkers | Bunkers under the threshold take more damage | Take less damage |
| `DestroyUnconnectedWaterPipes` † | ✔ | bool = False |  | switch | On: destroy unconnected water pipes | Off |
| `EnableExtraStructurePreventionVolumes` † | ✔ | bool = False |  | switch | Extra structure prevention volumes on | Extra structure prevention volumes off |
| `EnableMeshBitingProtection` † | ✔ | bool = True |  | switch | Mesh biting protection on | Mesh biting protection off |
| `EnableStructureComponentMemOpt` | ✗ | bool = False |  | switch | Structure component mem opt on | Structure component mem opt off |
| `EnemyAccessBunkerHPThreshold` † | ✔ | float = 0.25 | yes | ↑ HP fraction for enemy access | Enemies can enter bunkers at higher remaining HP | Bunker must be more damaged first |
| `ForceAllowCaveFlyers` † | ✔ | bool = False |  | switch | Allow cave flyers forced | Not forced |
| `ForceAllStructureLocking` † | ✔ | bool = False |  | switch | All structure locking forced | Not forced |
| `ForceGachaUnhappyInCaves` † | ✔ | bool = True | yes | switch | Gacha unhappy in caves forced | Not forced |
| `IgnoreLimitMaxStructuresInRangeTypeFlag` † | ✔ | bool = False |  | switch | On: ignore limit max structures in range type flag | Off |
| `LimitBunkersPerTribe` † | ✔ | bool = True | yes | switch | Bunkers per tribe limit on | No bunkers per tribe limit |
| `LimitBunkersPerTribeNum` † | ✔ | int = 3 | yes | ↑ limit bunkers per tribe num | Higher limit | Lower limit |
| `MaxAnchoredVesselsInRange` † | ✗ | int = 0 |  | ↑ max anchored vessels in range | Larger area | Smaller area |
| `MaxGateFrameOnSaddles` † | ✔ | int = -1 |  | ↑ max gate frame on saddles | Higher limit | Lower limit |
| `MaxStructuresInSmallRadius` † | ✔ | float = 0 |  | ↑ max structures in small radius | Larger area | Smaller area |
| `MinDistanceBetweenBunkers` † | ✔ | float = 3000 | yes | ↑ min distance between bunkers | Larger area | Smaller area |
| `NeedsPowerToActivateAquaticCompartments` † | ✔ | bool = True | yes | switch | On: needs power to activate aquatic compartments | Off |
| `OverrideStructurePlatformPrevention` † | ✔ | bool = False |  | switch | On: override structure platform prevention | Off |
| `PerPlatformMaxStructuresMultiplier` † | ✔ | float = 1 | yes | ↑ platform saddle cap | More structures on platform saddles | Fewer |
| `PlatformSaddleBuildAreaBoundsMultiplier` † | ◐ | float = 1 | yes | ↑ platform saddle build area bounds multiplier | Larger area | Smaller area |
| `PreventStructurePainting` † | ✔ | bool = False |  | switch | Structure painting blocked | Structure painting allowed |
| `PreventTemplateOnSaddle` † | ✔ | bool = False |  | switch | Template on saddle blocked | Template on saddle allowed |
| `RadiusStructuresInSmallRadius` † | ✔ | float = 0 |  | ↑ radius structures in small radius | Larger area | Smaller area |
| `ServerEnableMeshChecking` † | ✗ | bool = False |  | switch | On: server enable mesh checking | Off |
| `StructureDamageMultiplier` † | ✔ | float = 1 |  | ↑ damage dealt | More damage | Less damage |
| `StructurePickupHoldDuration` | ✗ | float = 0.5 | yes | ↑ hold time to pick up | Must hold the pickup key longer | Shorter hold |
| `StructurePickupTimeAfterPlacement` | ✗ | float = 30 | yes | ↑ pickup window | Structures can be picked up longer after placing | Shorter window |
| `StructureResistanceMultiplier` | ✔ × | float = 1 |  | ↑ damage structures take | Structures take more damage | Structures take less damage (tougher) |
| `TheMaxStructuresInRange` † | ◐ | float = 10500 | yes | ↑ build limit | More structures allowed in range (×1.633 in effect) | Fewer structures allowed |
| `TribeLogDestroyedEnemyStructures` † | ✔ | bool = False |  | switch | On: tribe log destroyed enemy structures | Off |

Notes:

- `AllowBunkerModulesAboveGround`: When on, bunker modules may be placed above ground.
- `AllowBunkerModulesInPreventionZones`: When off, bunker modules are refused inside prevention zones.
- `AllowBunkersInPreventionZones`: When off, bunkers are refused inside prevention zones.
- `AllowCrateSpawnsOnTopOfStructures`: When on, crates may land on structures.
- `AllowDeprecatedStructures`: Load not confirmed.
- `AllowDinoAIInsideBunkers`: When off, creature AI stops inside bunkers.
- `AllowMultipleAttachedC4`: When off, C4 can't be stuck onto a creature/player that already has one.
- `AllowRidingDinosInsideBunkers`: Whether creatures can be ridden inside bunkers.
- `AlwaysAllowStructurePickup`: When on, the pickup check skips the 'recently placed' window (StructurePickupTimeAfterPlacement): structures can always be picked up.
- `AnchoredVesselCheckRadius`: Values below 5000 are raised to 5000.
- `BunkerUnderHPThresholdDmgMultiplier`: Incoming damage × this once the bunker is under EnemyAccessBunkerHPThreshold.
- `DestroyUnconnectedWaterPipes`: When on, unconnected water pipes are destroyed after their timer.
- `EnableExtraStructurePreventionVolumes`: When on, extra structure-prevention volumes are applied.
- `EnableMeshBitingProtection`: When on, creature bites through meshes are blocked. Setting it to False has no effect; the server keeps it on.
- `EnemyAccessBunkerHPThreshold`: Enemies can access when health / max health ≤ this (fraction 0–1).
- `ForceAllowCaveFlyers`: When on, flyers are allowed in caves.
- `ForceAllStructureLocking`: When on, the lock flags are set on all structures.
- `ForceGachaUnhappyInCaves`: When on, gachas are unhappy in caves.
- `IgnoreLimitMaxStructuresInRangeTypeFlag`: When on, the build-limit count skips the per-structure-type exemption check.
- `LimitBunkersPerTribe`: When on, LimitBunkersPerTribeNum applies.
- `LimitBunkersPerTribeNum`: Max bunkers per tribe (with LimitBunkersPerTribe).
- `MaxAnchoredVesselsInRange`: Load not confirmed.
- `MaxGateFrameOnSaddles`: Negative = no limit; 0 = none allowed; otherwise max gateways per platform saddle.
- `MaxStructuresInSmallRadius`: If > 0, max structures within RadiusStructuresInSmallRadius.
- `MinDistanceBetweenBunkers`: If > 0, bunkers must be at least this far apart.
- `NeedsPowerToActivateAquaticCompartments`: When on, aquatic compartments need power to activate.
- `OverrideStructurePlatformPrevention`: When on, restricted structures can be built on platform saddles.
- `PerPlatformMaxStructuresMultiplier`: Platform saddle structure cap x this.
- `PlatformSaddleBuildAreaBoundsMultiplier`: No map in the game sets this; its effect is not confirmed.
- `PreventStructurePainting`: When on, structures can't be painted.
- `PreventTemplateOnSaddle`: When on, structure templates can't be placed on saddles.
- `RadiusStructuresInSmallRadius`: Radius for MaxStructuresInSmallRadius.
- `ServerEnableMeshChecking`: Load not confirmed.
- `StructureDamageMultiplier`: Damage dealt by structures (turrets, traps) x this.
- `TheMaxStructuresInRange`: The effective limit is this × 1.633 (default 10500 → 17146). Official servers force 10500.
- `TribeLogDestroyedEnemyStructures`: When on, destroying an enemy structure is written to the tribe log.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowBunkerModulesAboveGround` (also GUS) † | ✔ | bool = False | switch | Bunker modules above ground allowed | Bunker modules above ground not allowed |
| `bAllowBunkerModulesInPreventionZones` (also GUS) † | ✔ | bool = False | switch | Bunker modules in prevention zones allowed | Bunker modules in prevention zones not allowed |
| `bAllowBunkersInPreventionZones` (also GUS) † | ✔ | bool = False | switch | Bunkers in prevention zones allowed | Bunkers in prevention zones not allowed |
| `bAllowDinoAIInsideBunkers` (also GUS) † | ✔ | bool = True | switch | Dino AI inside bunkers allowed | Dino AI inside bunkers not allowed |
| `bAllowPlatformSaddleMultiFloors` † | ◐ | bool = False | switch | Platform saddle multi floors allowed | Platform saddle multi floors not allowed |
| `bAllowRidingDinosInsideBunkers` (also GUS) † | ✔ | bool = True | switch | Riding dinos inside bunkers allowed | Riding dinos inside bunkers not allowed |
| `BunkerUnderHPThresholdDmgMultiplier` (also GUS) † | ✔ | float = 0.05 | ↑ damage to weakened bunkers | Bunkers under the threshold take more damage | Take less damage |
| `CityOutpostAllowMaxStructuresNearby` † | ✔ | int = 5 | ↑ structures near city outposts | More structures allowed nearby | Fewer |
| `CropPlotStackLimit` † | ✔ | int = 100 | ↑ crop plot stack limit | Higher limit | Lower limit |
| `DinoTurretDamageMultiplier` | ✔ × | float = 1 | ↑ damage dealt | More damage | Less damage |
| `bDisableStructurePlacementCollision` † | ✔ | bool = False | switch | Structure placement collision off | Structure placement collision on |
| `bDisableWirelessCraftingForStructures` † | ✔ | bool = False | switch | Wireless crafting for structures off | Wireless crafting for structures on |
| `EnemyAccessBunkerHPThreshold` (also GUS) † | ✔ | float = 0.25 | ↑ HP fraction for enemy access | Enemies can enter bunkers at higher remaining HP | Bunker must be more damaged first |
| `bFlyerPlatformAllowUnalignedDinoBasing` † | ✔ | bool = True | switch | On: flyer platform allow unaligned dino basing | Off |
| `bForceAllowAllStructures` | ✗ | bool = False | switch | Allow all structures forced | Not forced |
| `bForceGachaUnhappyInCaves` (also GUS) † | ✔ | bool = True | switch | Gacha unhappy in caves forced | Not forced |
| `bGenesisUseStructuresPreventionVolumes` | ✗ | bool = False | switch | On: genesis use structures prevention volumes | Off |
| `bHardLimitTurretsInRange` † | ✔ | bool = False | switch | On: hard limit turrets in range | Off |
| `bIgnoreStructuresPreventionVolumes` † | ✔ | bool = False | switch | On: ignore structures prevention volumes | Off |
| `bLimitBunkersPerTribe` (also GUS) † | ✔ | bool = True | switch | Bunkers per tribe limit on | No bunkers per tribe limit |
| `LimitBunkersPerTribeNum` (also GUS) † | ✔ | int = 3 | ↑ limit bunkers per tribe num | Higher limit | Lower limit |
| `LimitCloningChambersInRangeNum` † | ✔ | int = 10 | ↑ limit cloning chambers in range num | Larger area | Smaller area |
| `LimitCloningChambersInTribeNum` † | ✔ | int = 50 | ↑ limit cloning chambers in tribe num | Higher limit | Lower limit |
| `LimitCloningChambersRange` † | ✔ | float = 10000 | ↑ limit cloning chambers range | Larger area | Smaller area |
| `LimitGeneratorsNum` † | ✔ | int = 3 | ↑ limit generators num | Higher limit | Lower limit |
| `LimitGeneratorsRange` † | ✔ | float = 15000 | ↑ limit generators range | Larger area | Smaller area |
| `LimitLinkedStoragesNum` † | ✔ | int = 4 | ↑ limit linked storages num | Higher limit | Lower limit |
| `LimitReplicatorsPerSaddle` † | ✔ | int = 1 | ↑ limit replicators per saddle | Higher limit | Lower limit |
| `bLimitTurretsInRange` † | ✔ | bool = True | switch | Turrets in range limit on | No turrets in range limit |
| `LimitTurretsNum` † | ✔ | int = 100 | ↑ limit turrets num | Higher limit | Lower limit |
| `LimitTurretsRange` † | ✔ | float = 10000 | ↑ limit turrets range | Larger area | Smaller area |
| `MaxGateFrameOnSaddles` (also GUS) † | ✔ | int = -1 | ↑ max gate frame on saddles | Higher limit | Lower limit |
| `MaxPerTribePlatformSaddleStructureLimit` | ✗ | int = 0 | ↑ max per tribe platform saddle structure limit | Higher limit | Lower limit |
| `MaxPlatformSaddleStructureLimit` † | ✔ | int = 75 | ↑ max platform saddle structure limit | Higher limit | Lower limit |
| `MaxStructuresToAllowForPickupOverride` | ✗ | int = -1 | ↑ max structures to allow for pickup override | Higher limit | Lower limit |
| `MeshCheckingPercentageToFail` † | ✔ | float = 0.2 | ↑ failure threshold | Anti-mesh check is more tolerant | Stricter |
| `MeshCheckingRayDistance` † | ✔ | float = 60000 | ↑ trace distance | Anti-mesh traces reach farther | Shorter traces |
| `MeshCheckingSubdivisons` † | ✔ | float = 10 | ↑ trace count | More thorough anti-mesh check (more CPU) | Coarser check |
| `MinDistanceBetweenBunkers` (also GUS) † | ✔ | float = 3000 | ↑ min distance between bunkers | Larger area | Smaller area |
| `bNeedsPowerToActivateAquaticCompartments` (also GUS) † | ✔ | bool = True | switch | On: needs power to activate aquatic compartments | Off |
| `OutpostAllowMaxStructuresNearby` † | ✔ | int = 50 | ↑ structures near outposts | More structures allowed nearby | Fewer |
| `bPassiveDefensesDamageRiderlessDinos` † | ✔ | bool = False | switch | On: passive defenses damage riderless dinos | Off |
| `bPreventTemplateOnSaddle` (also GUS) † | ✔ | bool = False | switch | Template on saddle blocked | Template on saddle allowed |
| `RTSProximityToEnemyStructureScale` | ✗ | float = 1 | ↑ RTS proximity to enemy structure scale | More / stronger | Less / weaker |
| `StructureDamageRepairCooldown` | ✔ lim | float = 180 | ↑ structure damage repair cooldown | Longer | Shorter |
| `UseStructurePreventionVolumeTagString` |  | string = — |  |  |  |

Notes:

- `bAllowBunkerModulesAboveGround`: When on, bunker modules may be placed above ground.
- `bAllowBunkerModulesInPreventionZones`: When off, bunker modules are refused inside prevention zones.
- `bAllowBunkersInPreventionZones`: When off, bunkers are refused inside prevention zones.
- `bAllowDinoAIInsideBunkers`: When off, creature AI stops inside bunkers.
- `bAllowPlatformSaddleMultiFloors`: No map in the game sets this; its effect is not confirmed.
- `bAllowRidingDinosInsideBunkers`: Whether creatures can be ridden inside bunkers.
- `BunkerUnderHPThresholdDmgMultiplier`: Incoming damage × this once the bunker is under EnemyAccessBunkerHPThreshold.
- `CityOutpostAllowMaxStructuresNearby`: Lost Colony city outposts: max player structures near a spawn point (above this, the outpost doesn't spawn there).
- `CropPlotStackLimit`: Max crop plots stacked on each other (shown as "Can't stack more than N crop plots").
- `bDisableStructurePlacementCollision`: When on, structure placement skips the world-geometry obstruction check.
- `bDisableWirelessCraftingForStructures`: When on, structures can't craft wirelessly.
- `EnemyAccessBunkerHPThreshold`: Enemies can access when health / max health ≤ this (fraction 0–1).
- `bFlyerPlatformAllowUnalignedDinoBasing`: When on, creatures may stand unaligned on flyer platform saddles.
- `bForceGachaUnhappyInCaves`: When on, gachas are unhappy in caves.
- `bHardLimitTurretsInRange`: Turret hard-limit checks (turrets, Spindles): when on, turrets over the limit stop working.
- `bIgnoreStructuresPreventionVolumes`: When on, structure-prevention volumes are ignored. Not applied when set in Game.ini.
- `bLimitBunkersPerTribe`: When on, LimitBunkersPerTribeNum applies.
- `LimitBunkersPerTribeNum`: Max bunkers per tribe (with LimitBunkersPerTribe).
- `LimitCloningChambersInRangeNum`: If ≥ 0, max chambers within LimitCloningChambersRange.
- `LimitCloningChambersInTribeNum`: If ≥ 0, max chambers per tribe.
- `LimitCloningChambersRange`: Radius for LimitCloningChambersInRangeNum.
- `LimitGeneratorsNum`: If > 0, max generators within LimitGeneratorsRange.
- `LimitGeneratorsRange`: If > 0, radius for LimitGeneratorsNum.
- `LimitLinkedStoragesNum`: Linked storage: if > 0, max linked storages.
- `LimitReplicatorsPerSaddle`: Tek Replicator: if ≥ 0, max replicators per saddle.
- `bLimitTurretsInRange`: When on, LimitTurretsNum / LimitTurretsRange apply.
- `LimitTurretsNum`: Max turrets within LimitTurretsRange (with bLimitTurretsInRange).
- `LimitTurretsRange`: Radius for the turret limit (with bLimitTurretsInRange).
- `MaxGateFrameOnSaddles`: Negative = no limit; 0 = none allowed; otherwise max gateways per platform saddle.
- `MaxPlatformSaddleStructureLimit`: If > 0, max structures on a platform saddle.
- `MeshCheckingPercentageToFail`: Parameter of the anti-meshing check.
- `MeshCheckingRayDistance`: Parameter of the anti-meshing check (trace distance).
- `MeshCheckingSubdivisons`: Parameter of the anti-meshing check (trace count).
- `MinDistanceBetweenBunkers`: If > 0, bunkers must be at least this far apart.
- `bNeedsPowerToActivateAquaticCompartments`: When on, aquatic compartments need power to activate.
- `OutpostAllowMaxStructuresNearby`: Lost Colony outposts: max player structures near a spawn point (above this, the outpost doesn't spawn there).
- `bPassiveDefensesDamageRiderlessDinos`: Spike walls: when on, they also damage riderless creatures.
- `bPreventTemplateOnSaddle`: When on, structure templates can't be placed on saddles.
