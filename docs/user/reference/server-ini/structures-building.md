# Structures & building

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`AllowBunkerModulesAboveGround`](#allowbunkermodulesaboveground) | bool = False | Bunker modules above ground allowed |
| [`AllowBunkerModulesInPreventionZones`](#allowbunkermodulesinpreventionzones) | bool = False | Bunker modules in prevention zones allowed |
| [`AllowBunkersInPreventionZones`](#allowbunkersinpreventionzones) | bool = False | Bunkers in prevention zones allowed |
| [`AllowCrateSpawnsOnTopOfStructures`](#allowcratespawnsontopofstructures) | bool = False | Crate spawns on top of structures allowed |
| [`AllowDeprecatedStructures`](#allowdeprecatedstructures) | bool = False | Deprecated structures allowed |
| [`AllowDinoAIInsideBunkers`](#allowdinoaiinsidebunkers) | bool = True | Dino AI inside bunkers allowed |
| [`AllowMultipleAttachedC4`](#allowmultipleattachedc4) | bool = False | Multiple attached c 4 allowed |
| [`AllowRidingDinosInsideBunkers`](#allowridingdinosinsidebunkers) | bool = True | Riding dinos inside bunkers allowed |
| [`AlwaysAllowStructurePickup`](#alwaysallowstructurepickup) | bool = True | On: always allow structure pickup |
| [`AnchoredVesselCheckRadius`](#anchoredvesselcheckradius) | int = 30000 | ↑ anchored vessel check radius |
| [`BunkerUnderHPThresholdDmgMultiplier`](#bunkerunderhpthresholddmgmultiplier) | float = 0.05 | ↑ damage to weakened bunkers |
| [`DestroyUnconnectedWaterPipes`](#destroyunconnectedwaterpipes) | bool = False | On: destroy unconnected water pipes |
| [`EnableExtraStructurePreventionVolumes`](#enableextrastructurepreventionvolumes) | bool = False | Extra structure prevention volumes on |
| [`EnableMeshBitingProtection`](#enablemeshbitingprotection) | bool = True | Mesh biting protection on |
| [`EnableStructureComponentMemOpt`](#enablestructurecomponentmemopt) | bool = False | Structure component mem opt on |
| [`EnemyAccessBunkerHPThreshold`](#enemyaccessbunkerhpthreshold) | float = 0.25 | ↑ HP fraction for enemy access |
| [`ForceAllowCaveFlyers`](#forceallowcaveflyers) | bool = False | Allow cave flyers forced |
| [`ForceAllStructureLocking`](#forceallstructurelocking) | bool = False | All structure locking forced |
| [`ForceGachaUnhappyInCaves`](#forcegachaunhappyincaves) | bool = True | Gacha unhappy in caves forced |
| [`IgnoreLimitMaxStructuresInRangeTypeFlag`](#ignorelimitmaxstructuresinrangetypeflag) | bool = False | On: ignore limit max structures in range type flag |
| [`LimitBunkersPerTribe`](#limitbunkerspertribe) | bool = True | Bunkers per tribe limit on |
| [`LimitBunkersPerTribeNum`](#limitbunkerspertribenum) | int = 3 | ↑ limit bunkers per tribe num |
| [`MaxAnchoredVesselsInRange`](#maxanchoredvesselsinrange) | int = 0 | ↑ max anchored vessels in range |
| [`MaxGateFrameOnSaddles`](#maxgateframeonsaddles) | int = -1 | ↑ max gate frame on saddles |
| [`MaxStructuresInSmallRadius`](#maxstructuresinsmallradius) | float = 0 | ↑ max structures in small radius |
| [`MinDistanceBetweenBunkers`](#mindistancebetweenbunkers) | float = 3000 | ↑ min distance between bunkers |
| [`NeedsPowerToActivateAquaticCompartments`](#needspowertoactivateaquaticcompartments) | bool = True | On: needs power to activate aquatic compartments |
| [`OverrideStructurePlatformPrevention`](#overridestructureplatformprevention) | bool = False | On: override structure platform prevention |
| [`PerPlatformMaxStructuresMultiplier`](#perplatformmaxstructuresmultiplier) | float = 1 | ↑ platform saddle cap |
| [`PlatformSaddleBuildAreaBoundsMultiplier`](#platformsaddlebuildareaboundsmultiplier) | float = 1 | ↑ platform saddle build area bounds multiplier |
| [`PreventStructurePainting`](#preventstructurepainting) | bool = False | Structure painting blocked |
| [`PreventTemplateOnSaddle`](#preventtemplateonsaddle) | bool = False | Template on saddle blocked |
| [`RadiusStructuresInSmallRadius`](#radiusstructuresinsmallradius) | float = 0 | ↑ radius structures in small radius |
| [`ServerEnableMeshChecking`](#serverenablemeshchecking) | bool = False | On: server enable mesh checking |
| [`StructureDamageMultiplier`](#structuredamagemultiplier) | float = 1 | ↑ damage dealt |
| [`StructurePickupHoldDuration`](#structurepickupholdduration) | float = 0.5 | ↑ hold time to pick up |
| [`StructurePickupTimeAfterPlacement`](#structurepickuptimeafterplacement) | float = 30 | ↑ pickup window |
| [`StructureResistanceMultiplier`](#structureresistancemultiplier) | float = 1 | ↑ damage structures take |
| [`TheMaxStructuresInRange`](#themaxstructuresinrange) | float = 10500 | ↑ build limit |
| [`TribeLogDestroyedEnemyStructures`](#tribelogdestroyedenemystructures) | bool = False | On: tribe log destroyed enemy structures |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bAllowBunkerModulesAboveGround`](#ballowbunkermodulesaboveground) (also GUS) | bool = False | Bunker modules above ground allowed |
| [`bAllowBunkerModulesInPreventionZones`](#ballowbunkermodulesinpreventionzones) (also GUS) | bool = False | Bunker modules in prevention zones allowed |
| [`bAllowBunkersInPreventionZones`](#ballowbunkersinpreventionzones) (also GUS) | bool = False | Bunkers in prevention zones allowed |
| [`bAllowDinoAIInsideBunkers`](#ballowdinoaiinsidebunkers) (also GUS) | bool = True | Dino AI inside bunkers allowed |
| [`bAllowPlatformSaddleMultiFloors`](#ballowplatformsaddlemultifloors) | bool = False | Platform saddle multi floors allowed |
| [`bAllowRidingDinosInsideBunkers`](#ballowridingdinosinsidebunkers) (also GUS) | bool = True | Riding dinos inside bunkers allowed |
| [`BunkerUnderHPThresholdDmgMultiplier`](#bunkerunderhpthresholddmgmultiplier-gameini) (also GUS) | float = 0.05 | ↑ damage to weakened bunkers |
| [`CityOutpostAllowMaxStructuresNearby`](#cityoutpostallowmaxstructuresnearby) | int = 5 | ↑ structures near city outposts |
| [`CropPlotStackLimit`](#cropplotstacklimit) | int = 100 | ↑ crop plot stack limit |
| [`DinoTurretDamageMultiplier`](#dinoturretdamagemultiplier) | float = 1 | ↑ damage dealt |
| [`bDisableStructurePlacementCollision`](#bdisablestructureplacementcollision) | bool = False | Structure placement collision off |
| [`bDisableWirelessCraftingForStructures`](#bdisablewirelesscraftingforstructures) | bool = False | Wireless crafting for structures off |
| [`EnemyAccessBunkerHPThreshold`](#enemyaccessbunkerhpthreshold-gameini) (also GUS) | float = 0.25 | ↑ HP fraction for enemy access |
| [`bFlyerPlatformAllowUnalignedDinoBasing`](#bflyerplatformallowunaligneddinobasing) | bool = True | On: flyer platform allow unaligned dino basing |
| [`bForceAllowAllStructures`](#bforceallowallstructures) | bool = False | Allow all structures forced |
| [`bForceGachaUnhappyInCaves`](#bforcegachaunhappyincaves) (also GUS) | bool = True | Gacha unhappy in caves forced |
| [`bGenesisUseStructuresPreventionVolumes`](#bgenesisusestructurespreventionvolumes) | bool = False | On: genesis use structures prevention volumes |
| [`bHardLimitTurretsInRange`](#bhardlimitturretsinrange) | bool = False | On: hard limit turrets in range |
| [`bIgnoreStructuresPreventionVolumes`](#bignorestructurespreventionvolumes) | bool = False | On: ignore structures prevention volumes |
| [`bLimitBunkersPerTribe`](#blimitbunkerspertribe) (also GUS) | bool = True | Bunkers per tribe limit on |
| [`LimitBunkersPerTribeNum`](#limitbunkerspertribenum-gameini) (also GUS) | int = 3 | ↑ limit bunkers per tribe num |
| [`LimitCloningChambersInRangeNum`](#limitcloningchambersinrangenum) | int = 10 | ↑ limit cloning chambers in range num |
| [`LimitCloningChambersInTribeNum`](#limitcloningchambersintribenum) | int = 50 | ↑ limit cloning chambers in tribe num |
| [`LimitCloningChambersRange`](#limitcloningchambersrange) | float = 10000 | ↑ limit cloning chambers range |
| [`LimitGeneratorsNum`](#limitgeneratorsnum) | int = 3 | ↑ limit generators num |
| [`LimitGeneratorsRange`](#limitgeneratorsrange) | float = 15000 | ↑ limit generators range |
| [`LimitLinkedStoragesNum`](#limitlinkedstoragesnum) | int = 4 | ↑ limit linked storages num |
| [`LimitReplicatorsPerSaddle`](#limitreplicatorspersaddle) | int = 1 | ↑ limit replicators per saddle |
| [`bLimitTurretsInRange`](#blimitturretsinrange) | bool = True | Turrets in range limit on |
| [`LimitTurretsNum`](#limitturretsnum) | int = 100 | ↑ limit turrets num |
| [`LimitTurretsRange`](#limitturretsrange) | float = 10000 | ↑ limit turrets range |
| [`MaxGateFrameOnSaddles`](#maxgateframeonsaddles-gameini) (also GUS) | int = -1 | ↑ max gate frame on saddles |
| [`MaxPerTribePlatformSaddleStructureLimit`](#maxpertribeplatformsaddlestructurelimit) | int = 0 | ↑ max per tribe platform saddle structure limit |
| [`MaxPlatformSaddleStructureLimit`](#maxplatformsaddlestructurelimit) | int = 75 | ↑ max platform saddle structure limit |
| [`MaxStructuresToAllowForPickupOverride`](#maxstructurestoallowforpickupoverride) | int = -1 | ↑ max structures to allow for pickup override |
| [`MeshCheckingPercentageToFail`](#meshcheckingpercentagetofail) | float = 0.2 | ↑ failure threshold |
| [`MeshCheckingRayDistance`](#meshcheckingraydistance) | float = 60000 | ↑ trace distance |
| [`MeshCheckingSubdivisons`](#meshcheckingsubdivisons) | float = 10 | ↑ trace count |
| [`MinDistanceBetweenBunkers`](#mindistancebetweenbunkers-gameini) (also GUS) | float = 3000 | ↑ min distance between bunkers |
| [`bNeedsPowerToActivateAquaticCompartments`](#bneedspowertoactivateaquaticcompartments) (also GUS) | bool = True | On: needs power to activate aquatic compartments |
| [`OutpostAllowMaxStructuresNearby`](#outpostallowmaxstructuresnearby) | int = 50 | ↑ structures near outposts |
| [`bPassiveDefensesDamageRiderlessDinos`](#bpassivedefensesdamageriderlessdinos) | bool = False | On: passive defenses damage riderless dinos |
| [`bPreventTemplateOnSaddle`](#bpreventtemplateonsaddle) (also GUS) | bool = False | Template on saddle blocked |
| [`RTSProximityToEnemyStructureScale`](#rtsproximitytoenemystructurescale) | float = 1 | ↑ RTS proximity to enemy structure scale |
| [`StructureDamageRepairCooldown`](#structuredamagerepaircooldown) | float = 180 | ↑ structure damage repair cooldown |
| [`UseStructurePreventionVolumeTagString`](#usestructurepreventionvolumetagstring) | string = — |  |

## Key details

### `AllowBunkerModulesAboveGround`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Bunker modules above ground allowed
- False: Bunker modules above ground not allowed
- Note: When on, bunker modules may be placed above ground.

### `AllowBunkerModulesInPreventionZones`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Bunker modules in prevention zones allowed
- False: Bunker modules in prevention zones not allowed
- Note: When off, bunker modules are refused inside prevention zones.

### `AllowBunkersInPreventionZones`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Bunkers in prevention zones allowed
- False: Bunkers in prevention zones not allowed
- Note: When off, bunkers are refused inside prevention zones.

### `AllowCrateSpawnsOnTopOfStructures`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Crate spawns on top of structures allowed
- False: Crate spawns on top of structures not allowed
- Note: When on, crates may land on structures.

### `AllowDeprecatedStructures`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Deprecated structures allowed
- False: Deprecated structures not allowed
- Note: Load not confirmed.

### `AllowDinoAIInsideBunkers`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: Dino AI inside bunkers allowed
- False: Dino AI inside bunkers not allowed
- Note: When off, creature AI stops inside bunkers.

### `AllowMultipleAttachedC4`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Multiple attached c 4 allowed
- False: Multiple attached c 4 not allowed
- Note: When off, C4 can't be stuck onto a creature/player that already has one.

### `AllowRidingDinosInsideBunkers`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: Riding dinos inside bunkers allowed
- False: Riding dinos inside bunkers not allowed
- Note: Whether creatures can be ridden inside bunkers.

### `AlwaysAllowStructurePickup`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: On: always allow structure pickup
- False: Off
- Note: When on, the pickup check skips the 'recently placed' window (StructurePickupTimeAfterPlacement): structures can always be picked up.

### `AnchoredVesselCheckRadius`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 30000
- Confirmed: ✗
- Raising changes: ↑ anchored vessel check radius
- Raised: Larger area
- Lowered: Smaller area
- Note: Values below 5000 are raised to 5000.

### `BunkerUnderHPThresholdDmgMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0.05 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ damage to weakened bunkers
- Raised: Bunkers under the threshold take more damage
- Lowered: Take less damage
- Note: Incoming damage × this once the bunker is under EnemyAccessBunkerHPThreshold.

### `DestroyUnconnectedWaterPipes`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: destroy unconnected water pipes
- False: Off
- Note: When on, unconnected water pipes are destroyed after their timer.

### `EnableExtraStructurePreventionVolumes`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Extra structure prevention volumes on
- False: Extra structure prevention volumes off
- Note: When on, extra structure-prevention volumes are applied.

### `EnableMeshBitingProtection`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Mesh biting protection on
- False: Mesh biting protection off
- Note: When on, creature bites through meshes are blocked. Setting it to False has no effect; the server keeps it on.

### `EnableStructureComponentMemOpt`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Structure component mem opt on
- False: Structure component mem opt off

### `EnemyAccessBunkerHPThreshold`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0.25 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ HP fraction for enemy access
- Raised: Enemies can enter bunkers at higher remaining HP
- Lowered: Bunker must be more damaged first
- Note: Enemies can access when health / max health ≤ this (fraction 0–1).

### `ForceAllowCaveFlyers`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Allow cave flyers forced
- False: Not forced
- Note: When on, flyers are allowed in caves.

### `ForceAllStructureLocking`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: All structure locking forced
- False: Not forced
- Note: When on, the lock flags are set on all structures.

### `ForceGachaUnhappyInCaves`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: Gacha unhappy in caves forced
- False: Not forced
- Note: When on, gachas are unhappy in caves.

### `IgnoreLimitMaxStructuresInRangeTypeFlag`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: ignore limit max structures in range type flag
- False: Off
- Note: When on, the build-limit count skips the per-structure-type exemption check.

### `LimitBunkersPerTribe`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: Bunkers per tribe limit on
- False: No bunkers per tribe limit
- Note: When on, LimitBunkersPerTribeNum applies.

### `LimitBunkersPerTribeNum`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 3 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ limit bunkers per tribe num
- Raised: Higher limit
- Lowered: Lower limit
- Note: Max bunkers per tribe (with LimitBunkersPerTribe).

### `MaxAnchoredVesselsInRange`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 0
- Confirmed: ✗
- Raising changes: ↑ max anchored vessels in range
- Raised: Larger area
- Lowered: Smaller area
- Note: Load not confirmed.

### `MaxGateFrameOnSaddles`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = -1
- Confirmed: ✔
- Raising changes: ↑ max gate frame on saddles
- Raised: Higher limit
- Lowered: Lower limit
- Note: Negative = no limit; 0 = none allowed; otherwise max gateways per platform saddle.

### `MaxStructuresInSmallRadius`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ max structures in small radius
- Raised: Larger area
- Lowered: Smaller area
- Note: If > 0, max structures within RadiusStructuresInSmallRadius.

### `MinDistanceBetweenBunkers`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 3000 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ min distance between bunkers
- Raised: Larger area
- Lowered: Smaller area
- Note: If > 0, bunkers must be at least this far apart.

### `NeedsPowerToActivateAquaticCompartments`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: On: needs power to activate aquatic compartments
- False: Off
- Note: When on, aquatic compartments need power to activate.

### `OverrideStructurePlatformPrevention`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: override structure platform prevention
- False: Off
- Note: When on, restricted structures can be built on platform saddles.

### `PerPlatformMaxStructuresMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ platform saddle cap
- Raised: More structures on platform saddles
- Lowered: Fewer
- Note: Platform saddle structure cap x this.

### `PlatformSaddleBuildAreaBoundsMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ◐
- Raising changes: ↑ platform saddle build area bounds multiplier
- Raised: Larger area
- Lowered: Smaller area
- Note: No map in the game sets this; its effect is not confirmed.

### `PreventStructurePainting`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Structure painting blocked
- False: Structure painting allowed
- Note: When on, structures can't be painted.

### `PreventTemplateOnSaddle`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Template on saddle blocked
- False: Template on saddle allowed
- Note: When on, structure templates can't be placed on saddles.

### `RadiusStructuresInSmallRadius`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ radius structures in small radius
- Raised: Larger area
- Lowered: Smaller area
- Note: Radius for MaxStructuresInSmallRadius.

### `ServerEnableMeshChecking`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: server enable mesh checking
- False: Off
- Note: Load not confirmed.

### `StructureDamageMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ damage dealt
- Raised: More damage
- Lowered: Less damage
- Note: Damage dealt by structures (turrets, traps) x this.

### `StructurePickupHoldDuration`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0.5 (written by ARK)
- Confirmed: ✗
- Raising changes: ↑ hold time to pick up
- Raised: Must hold the pickup key longer
- Lowered: Shorter hold

### `StructurePickupTimeAfterPlacement`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 30 (written by ARK)
- Confirmed: ✗
- Raising changes: ↑ pickup window
- Raised: Structures can be picked up longer after placing
- Lowered: Shorter window

### `StructureResistanceMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ damage structures take
- Raised: Structures take more damage
- Lowered: Structures take less damage (tougher)

### `TheMaxStructuresInRange`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 10500 (written by ARK)
- Confirmed: ◐
- Raising changes: ↑ build limit
- Raised: More structures allowed in range (×1.633 in effect)
- Lowered: Fewer structures allowed
- Note: The effective limit is this × 1.633 (default 10500 → 17146). Official servers force 10500.

### `TribeLogDestroyedEnemyStructures`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: tribe log destroyed enemy structures
- False: Off
- Note: When on, destroying an enemy structure is written to the tribe log.

### `bAllowBunkerModulesAboveGround`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Bunker modules above ground allowed
- False: Bunker modules above ground not allowed
- Note: When on, bunker modules may be placed above ground.

### `bAllowBunkerModulesInPreventionZones`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Bunker modules in prevention zones allowed
- False: Bunker modules in prevention zones not allowed
- Note: When off, bunker modules are refused inside prevention zones.

### `bAllowBunkersInPreventionZones`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Bunkers in prevention zones allowed
- False: Bunkers in prevention zones not allowed
- Note: When off, bunkers are refused inside prevention zones.

### `bAllowDinoAIInsideBunkers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = True
- Confirmed: ✔
- True: Dino AI inside bunkers allowed
- False: Dino AI inside bunkers not allowed
- Note: When off, creature AI stops inside bunkers.

### `bAllowPlatformSaddleMultiFloors`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ◐
- True: Platform saddle multi floors allowed
- False: Platform saddle multi floors not allowed
- Note: No map in the game sets this; its effect is not confirmed.

### `bAllowRidingDinosInsideBunkers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = True
- Confirmed: ✔
- True: Riding dinos inside bunkers allowed
- False: Riding dinos inside bunkers not allowed
- Note: Whether creatures can be ridden inside bunkers.

### `BunkerUnderHPThresholdDmgMultiplier` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 0.05
- Confirmed: ✔
- Raising changes: ↑ damage to weakened bunkers
- Raised: Bunkers under the threshold take more damage
- Lowered: Take less damage
- Note: Incoming damage × this once the bunker is under EnemyAccessBunkerHPThreshold.

### `CityOutpostAllowMaxStructuresNearby`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 5
- Confirmed: ✔
- Raising changes: ↑ structures near city outposts
- Raised: More structures allowed nearby
- Lowered: Fewer
- Note: Lost Colony city outposts: max player structures near a spawn point (above this, the outpost doesn't spawn there).

### `CropPlotStackLimit`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 100
- Confirmed: ✔
- Raising changes: ↑ crop plot stack limit
- Raised: Higher limit
- Lowered: Lower limit
- Note: Max crop plots stacked on each other (shown as "Can't stack more than N crop plots").

### `DinoTurretDamageMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ damage dealt
- Raised: More damage
- Lowered: Less damage

### `bDisableStructurePlacementCollision`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Structure placement collision off
- False: Structure placement collision on
- Note: When on, structure placement skips the world-geometry obstruction check.

### `bDisableWirelessCraftingForStructures`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Wireless crafting for structures off
- False: Wireless crafting for structures on
- Note: When on, structures can't craft wirelessly.

### `EnemyAccessBunkerHPThreshold` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 0.25
- Confirmed: ✔
- Raising changes: ↑ HP fraction for enemy access
- Raised: Enemies can enter bunkers at higher remaining HP
- Lowered: Bunker must be more damaged first
- Note: Enemies can access when health / max health ≤ this (fraction 0–1).

### `bFlyerPlatformAllowUnalignedDinoBasing`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: On: flyer platform allow unaligned dino basing
- False: Off
- Note: When on, creatures may stand unaligned on flyer platform saddles.

### `bForceAllowAllStructures`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Allow all structures forced
- False: Not forced

### `bForceGachaUnhappyInCaves`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = True
- Confirmed: ✔
- True: Gacha unhappy in caves forced
- False: Not forced
- Note: When on, gachas are unhappy in caves.

### `bGenesisUseStructuresPreventionVolumes`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: genesis use structures prevention volumes
- False: Off

### `bHardLimitTurretsInRange`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: hard limit turrets in range
- False: Off
- Note: Turret hard-limit checks (turrets, Spindles): when on, turrets over the limit stop working.

### `bIgnoreStructuresPreventionVolumes`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: ignore structures prevention volumes
- False: Off
- Note: When on, structure-prevention volumes are ignored. Not applied when set in Game.ini.

### `bLimitBunkersPerTribe`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = True
- Confirmed: ✔
- True: Bunkers per tribe limit on
- False: No bunkers per tribe limit
- Note: When on, LimitBunkersPerTribeNum applies.

### `LimitBunkersPerTribeNum` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: int = 3
- Confirmed: ✔
- Raising changes: ↑ limit bunkers per tribe num
- Raised: Higher limit
- Lowered: Lower limit
- Note: Max bunkers per tribe (with LimitBunkersPerTribe).

### `LimitCloningChambersInRangeNum`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 10
- Confirmed: ✔
- Raising changes: ↑ limit cloning chambers in range num
- Raised: Larger area
- Lowered: Smaller area
- Note: If ≥ 0, max chambers within LimitCloningChambersRange.

### `LimitCloningChambersInTribeNum`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 50
- Confirmed: ✔
- Raising changes: ↑ limit cloning chambers in tribe num
- Raised: Higher limit
- Lowered: Lower limit
- Note: If ≥ 0, max chambers per tribe.

### `LimitCloningChambersRange`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 10000
- Confirmed: ✔
- Raising changes: ↑ limit cloning chambers range
- Raised: Larger area
- Lowered: Smaller area
- Note: Radius for LimitCloningChambersInRangeNum.

### `LimitGeneratorsNum`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 3
- Confirmed: ✔
- Raising changes: ↑ limit generators num
- Raised: Higher limit
- Lowered: Lower limit
- Note: If > 0, max generators within LimitGeneratorsRange.

### `LimitGeneratorsRange`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 15000
- Confirmed: ✔
- Raising changes: ↑ limit generators range
- Raised: Larger area
- Lowered: Smaller area
- Note: If > 0, radius for LimitGeneratorsNum.

### `LimitLinkedStoragesNum`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 4
- Confirmed: ✔
- Raising changes: ↑ limit linked storages num
- Raised: Higher limit
- Lowered: Lower limit
- Note: Linked storage: if > 0, max linked storages.

### `LimitReplicatorsPerSaddle`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 1
- Confirmed: ✔
- Raising changes: ↑ limit replicators per saddle
- Raised: Higher limit
- Lowered: Lower limit
- Note: Tek Replicator: if ≥ 0, max replicators per saddle.

### `bLimitTurretsInRange`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Turrets in range limit on
- False: No turrets in range limit
- Note: When on, LimitTurretsNum / LimitTurretsRange apply.

### `LimitTurretsNum`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 100
- Confirmed: ✔
- Raising changes: ↑ limit turrets num
- Raised: Higher limit
- Lowered: Lower limit
- Note: Max turrets within LimitTurretsRange (with bLimitTurretsInRange).

### `LimitTurretsRange`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 10000
- Confirmed: ✔
- Raising changes: ↑ limit turrets range
- Raised: Larger area
- Lowered: Smaller area
- Note: Radius for the turret limit (with bLimitTurretsInRange).

### `MaxGateFrameOnSaddles` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: int = -1
- Confirmed: ✔
- Raising changes: ↑ max gate frame on saddles
- Raised: Higher limit
- Lowered: Lower limit
- Note: Negative = no limit; 0 = none allowed; otherwise max gateways per platform saddle.

### `MaxPerTribePlatformSaddleStructureLimit`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✗
- Raising changes: ↑ max per tribe platform saddle structure limit
- Raised: Higher limit
- Lowered: Lower limit

### `MaxPlatformSaddleStructureLimit`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 75
- Confirmed: ✔
- Raising changes: ↑ max platform saddle structure limit
- Raised: Higher limit
- Lowered: Lower limit
- Note: If > 0, max structures on a platform saddle.

### `MaxStructuresToAllowForPickupOverride`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = -1
- Confirmed: ✗
- Raising changes: ↑ max structures to allow for pickup override
- Raised: Higher limit
- Lowered: Lower limit

### `MeshCheckingPercentageToFail`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0.2
- Confirmed: ✔
- Raising changes: ↑ failure threshold
- Raised: Anti-mesh check is more tolerant
- Lowered: Stricter
- Note: Parameter of the anti-meshing check.

### `MeshCheckingRayDistance`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 60000
- Confirmed: ✔
- Raising changes: ↑ trace distance
- Raised: Anti-mesh traces reach farther
- Lowered: Shorter traces
- Note: Parameter of the anti-meshing check (trace distance).

### `MeshCheckingSubdivisons`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 10
- Confirmed: ✔
- Raising changes: ↑ trace count
- Raised: More thorough anti-mesh check (more CPU)
- Lowered: Coarser check
- Note: Parameter of the anti-meshing check (trace count).

### `MinDistanceBetweenBunkers` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 3000
- Confirmed: ✔
- Raising changes: ↑ min distance between bunkers
- Raised: Larger area
- Lowered: Smaller area
- Note: If > 0, bunkers must be at least this far apart.

### `bNeedsPowerToActivateAquaticCompartments`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = True
- Confirmed: ✔
- True: On: needs power to activate aquatic compartments
- False: Off
- Note: When on, aquatic compartments need power to activate.

### `OutpostAllowMaxStructuresNearby`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 50
- Confirmed: ✔
- Raising changes: ↑ structures near outposts
- Raised: More structures allowed nearby
- Lowered: Fewer
- Note: Lost Colony outposts: max player structures near a spawn point (above this, the outpost doesn't spawn there).

### `bPassiveDefensesDamageRiderlessDinos`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: passive defenses damage riderless dinos
- False: Off
- Note: Spike walls: when on, they also damage riderless creatures.

### `bPreventTemplateOnSaddle`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Template on saddle blocked
- False: Template on saddle allowed
- Note: When on, structure templates can't be placed on saddles.

### `RTSProximityToEnemyStructureScale`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✗
- Raising changes: ↑ RTS proximity to enemy structure scale
- Raised: More / stronger
- Lowered: Less / weaker

### `StructureDamageRepairCooldown`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 180
- Confirmed: ✔ lim
- Raising changes: ↑ structure damage repair cooldown
- Raised: Longer
- Lowered: Shorter

### `UseStructurePreventionVolumeTagString`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: string = —
