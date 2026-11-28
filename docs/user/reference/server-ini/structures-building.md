# Structures & building

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AllowBunkerModulesAboveGround` [†](#note-gus-allowbunkermodulesaboveground) | ✔ | bool = False |  | switch | Bunker modules above ground allowed | Bunker modules above ground not allowed |
| `AllowBunkerModulesInPreventionZones` [†](#note-gus-allowbunkermodulesinpreventionzones) | ✔ | bool = False |  | switch | Bunker modules in prevention zones allowed | Bunker modules in prevention zones not allowed |
| `AllowBunkersInPreventionZones` [†](#note-gus-allowbunkersinpreventionzones) | ✔ | bool = False |  | switch | Bunkers in prevention zones allowed | Bunkers in prevention zones not allowed |
| `AllowCrateSpawnsOnTopOfStructures` [†](#note-gus-allowcratespawnsontopofstructures) | ✔ | bool = False |  | switch | Crate spawns on top of structures allowed | Crate spawns on top of structures not allowed |
| `AllowDeprecatedStructures` [†](#note-gus-allowdeprecatedstructures) | ✗ | bool = False |  | switch | Deprecated structures allowed | Deprecated structures not allowed |
| `AllowDinoAIInsideBunkers` [†](#note-gus-allowdinoaiinsidebunkers) | ✔ | bool = True | yes | switch | Dino AI inside bunkers allowed | Dino AI inside bunkers not allowed |
| `AllowMultipleAttachedC4` [†](#note-gus-allowmultipleattachedc4) | ✔ | bool = False |  | switch | Multiple attached c 4 allowed | Multiple attached c 4 not allowed |
| `AllowRidingDinosInsideBunkers` [†](#note-gus-allowridingdinosinsidebunkers) | ✔ | bool = True | yes | switch | Riding dinos inside bunkers allowed | Riding dinos inside bunkers not allowed |
| `AlwaysAllowStructurePickup` [†](#note-gus-alwaysallowstructurepickup) | ✔ | bool = True | yes | switch | On: always allow structure pickup | Off |
| `AnchoredVesselCheckRadius` [†](#note-gus-anchoredvesselcheckradius) | ✗ | int = 30000 |  | ↑ anchored vessel check radius | Larger area | Smaller area |
| `BunkerUnderHPThresholdDmgMultiplier` [†](#note-gus-bunkerunderhpthresholddmgmultiplier) | ✔ | float = 0.05 | yes | ↑ damage to weakened bunkers | Bunkers under the threshold take more damage | Take less damage |
| `DestroyUnconnectedWaterPipes` [†](#note-gus-destroyunconnectedwaterpipes) | ✔ | bool = False |  | switch | On: destroy unconnected water pipes | Off |
| `EnableExtraStructurePreventionVolumes` [†](#note-gus-enableextrastructurepreventionvolumes) | ✔ | bool = False |  | switch | Extra structure prevention volumes on | Extra structure prevention volumes off |
| `EnableMeshBitingProtection` [†](#note-gus-enablemeshbitingprotection) | ✔ | bool = True |  | switch | Mesh biting protection on | Mesh biting protection off |
| `EnableStructureComponentMemOpt` | ✗ | bool = False |  | switch | Structure component mem opt on | Structure component mem opt off |
| `EnemyAccessBunkerHPThreshold` [†](#note-gus-enemyaccessbunkerhpthreshold) | ✔ | float = 0.25 | yes | ↑ HP fraction for enemy access | Enemies can enter bunkers at higher remaining HP | Bunker must be more damaged first |
| `ForceAllowCaveFlyers` [†](#note-gus-forceallowcaveflyers) | ✔ | bool = False |  | switch | Allow cave flyers forced | Not forced |
| `ForceAllStructureLocking` [†](#note-gus-forceallstructurelocking) | ✔ | bool = False |  | switch | All structure locking forced | Not forced |
| `ForceGachaUnhappyInCaves` [†](#note-gus-forcegachaunhappyincaves) | ✔ | bool = True | yes | switch | Gacha unhappy in caves forced | Not forced |
| `IgnoreLimitMaxStructuresInRangeTypeFlag` [†](#note-gus-ignorelimitmaxstructuresinrangetypeflag) | ✔ | bool = False |  | switch | On: ignore limit max structures in range type flag | Off |
| `LimitBunkersPerTribe` [†](#note-gus-limitbunkerspertribe) | ✔ | bool = True | yes | switch | Bunkers per tribe limit on | No bunkers per tribe limit |
| `LimitBunkersPerTribeNum` [†](#note-gus-limitbunkerspertribenum) | ✔ | int = 3 | yes | ↑ limit bunkers per tribe num | Higher limit | Lower limit |
| `MaxAnchoredVesselsInRange` [†](#note-gus-maxanchoredvesselsinrange) | ✗ | int = 0 |  | ↑ max anchored vessels in range | Larger area | Smaller area |
| `MaxGateFrameOnSaddles` [†](#note-gus-maxgateframeonsaddles) | ✔ | int = -1 |  | ↑ max gate frame on saddles | Higher limit | Lower limit |
| `MaxStructuresInSmallRadius` [†](#note-gus-maxstructuresinsmallradius) | ✔ | float = 0 |  | ↑ max structures in small radius | Larger area | Smaller area |
| `MinDistanceBetweenBunkers` [†](#note-gus-mindistancebetweenbunkers) | ✔ | float = 3000 | yes | ↑ min distance between bunkers | Larger area | Smaller area |
| `NeedsPowerToActivateAquaticCompartments` [†](#note-gus-needspowertoactivateaquaticcompartments) | ✔ | bool = True | yes | switch | On: needs power to activate aquatic compartments | Off |
| `OverrideStructurePlatformPrevention` [†](#note-gus-overridestructureplatformprevention) | ✔ | bool = False |  | switch | On: override structure platform prevention | Off |
| `PerPlatformMaxStructuresMultiplier` [†](#note-gus-perplatformmaxstructuresmultiplier) | ✔ | float = 1 | yes | ↑ platform saddle cap | More structures on platform saddles | Fewer |
| `PlatformSaddleBuildAreaBoundsMultiplier` [†](#note-gus-platformsaddlebuildareaboundsmultiplier) | ◐ | float = 1 | yes | ↑ platform saddle build area bounds multiplier | Larger area | Smaller area |
| `PreventStructurePainting` [†](#note-gus-preventstructurepainting) | ✔ | bool = False |  | switch | Structure painting blocked | Structure painting allowed |
| `PreventTemplateOnSaddle` [†](#note-gus-preventtemplateonsaddle) | ✔ | bool = False |  | switch | Template on saddle blocked | Template on saddle allowed |
| `RadiusStructuresInSmallRadius` [†](#note-gus-radiusstructuresinsmallradius) | ✔ | float = 0 |  | ↑ radius structures in small radius | Larger area | Smaller area |
| `ServerEnableMeshChecking` [†](#note-gus-serverenablemeshchecking) | ✗ | bool = False |  | switch | On: server enable mesh checking | Off |
| `StructureDamageMultiplier` [†](#note-gus-structuredamagemultiplier) | ✔ | float = 1 |  | ↑ damage dealt | More damage | Less damage |
| `StructurePickupHoldDuration` | ✗ | float = 0.5 | yes | ↑ hold time to pick up | Must hold the pickup key longer | Shorter hold |
| `StructurePickupTimeAfterPlacement` | ✗ | float = 30 | yes | ↑ pickup window | Structures can be picked up longer after placing | Shorter window |
| `StructureResistanceMultiplier` | ✔ × | float = 1 |  | ↑ damage structures take | Structures take more damage | Structures take less damage (tougher) |
| `TheMaxStructuresInRange` [†](#note-gus-themaxstructuresinrange) | ◐ | float = 10500 | yes | ↑ build limit | More structures allowed in range (×1.633 in effect) | Fewer structures allowed |
| `TribeLogDestroyedEnemyStructures` [†](#note-gus-tribelogdestroyedenemystructures) | ✔ | bool = False |  | switch | On: tribe log destroyed enemy structures | Off |

Notes:

- <a id="note-gus-allowbunkermodulesaboveground"></a>`AllowBunkerModulesAboveGround`: When on, bunker modules may be placed above ground.
- <a id="note-gus-allowbunkermodulesinpreventionzones"></a>`AllowBunkerModulesInPreventionZones`: When off, bunker modules are refused inside prevention zones.
- <a id="note-gus-allowbunkersinpreventionzones"></a>`AllowBunkersInPreventionZones`: When off, bunkers are refused inside prevention zones.
- <a id="note-gus-allowcratespawnsontopofstructures"></a>`AllowCrateSpawnsOnTopOfStructures`: When on, crates may land on structures.
- <a id="note-gus-allowdeprecatedstructures"></a>`AllowDeprecatedStructures`: Load not confirmed.
- <a id="note-gus-allowdinoaiinsidebunkers"></a>`AllowDinoAIInsideBunkers`: When off, creature AI stops inside bunkers.
- <a id="note-gus-allowmultipleattachedc4"></a>`AllowMultipleAttachedC4`: When off, C4 can't be stuck onto a creature/player that already has one.
- <a id="note-gus-allowridingdinosinsidebunkers"></a>`AllowRidingDinosInsideBunkers`: Whether creatures can be ridden inside bunkers.
- <a id="note-gus-alwaysallowstructurepickup"></a>`AlwaysAllowStructurePickup`: When on, the pickup check skips the 'recently placed' window (StructurePickupTimeAfterPlacement): structures can always be picked up.
- <a id="note-gus-anchoredvesselcheckradius"></a>`AnchoredVesselCheckRadius`: Values below 5000 are raised to 5000.
- <a id="note-gus-bunkerunderhpthresholddmgmultiplier"></a>`BunkerUnderHPThresholdDmgMultiplier`: Incoming damage × this once the bunker is under EnemyAccessBunkerHPThreshold.
- <a id="note-gus-destroyunconnectedwaterpipes"></a>`DestroyUnconnectedWaterPipes`: When on, unconnected water pipes are destroyed after their timer.
- <a id="note-gus-enableextrastructurepreventionvolumes"></a>`EnableExtraStructurePreventionVolumes`: When on, extra structure-prevention volumes are applied.
- <a id="note-gus-enablemeshbitingprotection"></a>`EnableMeshBitingProtection`: When on, creature bites through meshes are blocked. Setting it to False has no effect; the server keeps it on.
- <a id="note-gus-enemyaccessbunkerhpthreshold"></a>`EnemyAccessBunkerHPThreshold`: Enemies can access when health / max health ≤ this (fraction 0–1).
- <a id="note-gus-forceallowcaveflyers"></a>`ForceAllowCaveFlyers`: When on, flyers are allowed in caves.
- <a id="note-gus-forceallstructurelocking"></a>`ForceAllStructureLocking`: When on, the lock flags are set on all structures.
- <a id="note-gus-forcegachaunhappyincaves"></a>`ForceGachaUnhappyInCaves`: When on, gachas are unhappy in caves.
- <a id="note-gus-ignorelimitmaxstructuresinrangetypeflag"></a>`IgnoreLimitMaxStructuresInRangeTypeFlag`: When on, the build-limit count skips the per-structure-type exemption check.
- <a id="note-gus-limitbunkerspertribe"></a>`LimitBunkersPerTribe`: When on, LimitBunkersPerTribeNum applies.
- <a id="note-gus-limitbunkerspertribenum"></a>`LimitBunkersPerTribeNum`: Max bunkers per tribe (with LimitBunkersPerTribe).
- <a id="note-gus-maxanchoredvesselsinrange"></a>`MaxAnchoredVesselsInRange`: Load not confirmed.
- <a id="note-gus-maxgateframeonsaddles"></a>`MaxGateFrameOnSaddles`: Negative = no limit; 0 = none allowed; otherwise max gateways per platform saddle.
- <a id="note-gus-maxstructuresinsmallradius"></a>`MaxStructuresInSmallRadius`: If > 0, max structures within RadiusStructuresInSmallRadius.
- <a id="note-gus-mindistancebetweenbunkers"></a>`MinDistanceBetweenBunkers`: If > 0, bunkers must be at least this far apart.
- <a id="note-gus-needspowertoactivateaquaticcompartments"></a>`NeedsPowerToActivateAquaticCompartments`: When on, aquatic compartments need power to activate.
- <a id="note-gus-overridestructureplatformprevention"></a>`OverrideStructurePlatformPrevention`: When on, restricted structures can be built on platform saddles.
- <a id="note-gus-perplatformmaxstructuresmultiplier"></a>`PerPlatformMaxStructuresMultiplier`: Platform saddle structure cap x this.
- <a id="note-gus-platformsaddlebuildareaboundsmultiplier"></a>`PlatformSaddleBuildAreaBoundsMultiplier`: No map in the game sets this; its effect is not confirmed.
- <a id="note-gus-preventstructurepainting"></a>`PreventStructurePainting`: When on, structures can't be painted.
- <a id="note-gus-preventtemplateonsaddle"></a>`PreventTemplateOnSaddle`: When on, structure templates can't be placed on saddles.
- <a id="note-gus-radiusstructuresinsmallradius"></a>`RadiusStructuresInSmallRadius`: Radius for MaxStructuresInSmallRadius.
- <a id="note-gus-serverenablemeshchecking"></a>`ServerEnableMeshChecking`: Load not confirmed.
- <a id="note-gus-structuredamagemultiplier"></a>`StructureDamageMultiplier`: Damage dealt by structures (turrets, traps) x this.
- <a id="note-gus-themaxstructuresinrange"></a>`TheMaxStructuresInRange`: The effective limit is this × 1.633 (default 10500 → 17146). Official servers force 10500.
- <a id="note-gus-tribelogdestroyedenemystructures"></a>`TribeLogDestroyedEnemyStructures`: When on, destroying an enemy structure is written to the tribe log.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowBunkerModulesAboveGround` (also GUS) [†](#note-game-ballowbunkermodulesaboveground) | ✔ | bool = False | switch | Bunker modules above ground allowed | Bunker modules above ground not allowed |
| `bAllowBunkerModulesInPreventionZones` (also GUS) [†](#note-game-ballowbunkermodulesinpreventionzones) | ✔ | bool = False | switch | Bunker modules in prevention zones allowed | Bunker modules in prevention zones not allowed |
| `bAllowBunkersInPreventionZones` (also GUS) [†](#note-game-ballowbunkersinpreventionzones) | ✔ | bool = False | switch | Bunkers in prevention zones allowed | Bunkers in prevention zones not allowed |
| `bAllowDinoAIInsideBunkers` (also GUS) [†](#note-game-ballowdinoaiinsidebunkers) | ✔ | bool = True | switch | Dino AI inside bunkers allowed | Dino AI inside bunkers not allowed |
| `bAllowPlatformSaddleMultiFloors` [†](#note-game-ballowplatformsaddlemultifloors) | ◐ | bool = False | switch | Platform saddle multi floors allowed | Platform saddle multi floors not allowed |
| `bAllowRidingDinosInsideBunkers` (also GUS) [†](#note-game-ballowridingdinosinsidebunkers) | ✔ | bool = True | switch | Riding dinos inside bunkers allowed | Riding dinos inside bunkers not allowed |
| `BunkerUnderHPThresholdDmgMultiplier` (also GUS) [†](#note-game-bunkerunderhpthresholddmgmultiplier) | ✔ | float = 0.05 | ↑ damage to weakened bunkers | Bunkers under the threshold take more damage | Take less damage |
| `CityOutpostAllowMaxStructuresNearby` [†](#note-game-cityoutpostallowmaxstructuresnearby) | ✔ | int = 5 | ↑ structures near city outposts | More structures allowed nearby | Fewer |
| `CropPlotStackLimit` [†](#note-game-cropplotstacklimit) | ✔ | int = 100 | ↑ crop plot stack limit | Higher limit | Lower limit |
| `DinoTurretDamageMultiplier` | ✔ × | float = 1 | ↑ damage dealt | More damage | Less damage |
| `bDisableStructurePlacementCollision` [†](#note-game-bdisablestructureplacementcollision) | ✔ | bool = False | switch | Structure placement collision off | Structure placement collision on |
| `bDisableWirelessCraftingForStructures` [†](#note-game-bdisablewirelesscraftingforstructures) | ✔ | bool = False | switch | Wireless crafting for structures off | Wireless crafting for structures on |
| `EnemyAccessBunkerHPThreshold` (also GUS) [†](#note-game-enemyaccessbunkerhpthreshold) | ✔ | float = 0.25 | ↑ HP fraction for enemy access | Enemies can enter bunkers at higher remaining HP | Bunker must be more damaged first |
| `bFlyerPlatformAllowUnalignedDinoBasing` [†](#note-game-bflyerplatformallowunaligneddinobasing) | ✔ | bool = True | switch | On: flyer platform allow unaligned dino basing | Off |
| `bForceAllowAllStructures` | ✗ | bool = False | switch | Allow all structures forced | Not forced |
| `bForceGachaUnhappyInCaves` (also GUS) [†](#note-game-bforcegachaunhappyincaves) | ✔ | bool = True | switch | Gacha unhappy in caves forced | Not forced |
| `bGenesisUseStructuresPreventionVolumes` | ✗ | bool = False | switch | On: genesis use structures prevention volumes | Off |
| `bHardLimitTurretsInRange` [†](#note-game-bhardlimitturretsinrange) | ✔ | bool = False | switch | On: hard limit turrets in range | Off |
| `bIgnoreStructuresPreventionVolumes` [†](#note-game-bignorestructurespreventionvolumes) | ✔ | bool = False | switch | On: ignore structures prevention volumes | Off |
| `bLimitBunkersPerTribe` (also GUS) [†](#note-game-blimitbunkerspertribe) | ✔ | bool = True | switch | Bunkers per tribe limit on | No bunkers per tribe limit |
| `LimitBunkersPerTribeNum` (also GUS) [†](#note-game-limitbunkerspertribenum) | ✔ | int = 3 | ↑ limit bunkers per tribe num | Higher limit | Lower limit |
| `LimitCloningChambersInRangeNum` [†](#note-game-limitcloningchambersinrangenum) | ✔ | int = 10 | ↑ limit cloning chambers in range num | Larger area | Smaller area |
| `LimitCloningChambersInTribeNum` [†](#note-game-limitcloningchambersintribenum) | ✔ | int = 50 | ↑ limit cloning chambers in tribe num | Higher limit | Lower limit |
| `LimitCloningChambersRange` [†](#note-game-limitcloningchambersrange) | ✔ | float = 10000 | ↑ limit cloning chambers range | Larger area | Smaller area |
| `LimitGeneratorsNum` [†](#note-game-limitgeneratorsnum) | ✔ | int = 3 | ↑ limit generators num | Higher limit | Lower limit |
| `LimitGeneratorsRange` [†](#note-game-limitgeneratorsrange) | ✔ | float = 15000 | ↑ limit generators range | Larger area | Smaller area |
| `LimitLinkedStoragesNum` [†](#note-game-limitlinkedstoragesnum) | ✔ | int = 4 | ↑ limit linked storages num | Higher limit | Lower limit |
| `LimitReplicatorsPerSaddle` [†](#note-game-limitreplicatorspersaddle) | ✔ | int = 1 | ↑ limit replicators per saddle | Higher limit | Lower limit |
| `bLimitTurretsInRange` [†](#note-game-blimitturretsinrange) | ✔ | bool = True | switch | Turrets in range limit on | No turrets in range limit |
| `LimitTurretsNum` [†](#note-game-limitturretsnum) | ✔ | int = 100 | ↑ limit turrets num | Higher limit | Lower limit |
| `LimitTurretsRange` [†](#note-game-limitturretsrange) | ✔ | float = 10000 | ↑ limit turrets range | Larger area | Smaller area |
| `MaxGateFrameOnSaddles` (also GUS) [†](#note-game-maxgateframeonsaddles) | ✔ | int = -1 | ↑ max gate frame on saddles | Higher limit | Lower limit |
| `MaxPerTribePlatformSaddleStructureLimit` | ✗ | int = 0 | ↑ max per tribe platform saddle structure limit | Higher limit | Lower limit |
| `MaxPlatformSaddleStructureLimit` [†](#note-game-maxplatformsaddlestructurelimit) | ✔ | int = 75 | ↑ max platform saddle structure limit | Higher limit | Lower limit |
| `MaxStructuresToAllowForPickupOverride` | ✗ | int = -1 | ↑ max structures to allow for pickup override | Higher limit | Lower limit |
| `MeshCheckingPercentageToFail` [†](#note-game-meshcheckingpercentagetofail) | ✔ | float = 0.2 | ↑ failure threshold | Anti-mesh check is more tolerant | Stricter |
| `MeshCheckingRayDistance` [†](#note-game-meshcheckingraydistance) | ✔ | float = 60000 | ↑ trace distance | Anti-mesh traces reach farther | Shorter traces |
| `MeshCheckingSubdivisons` [†](#note-game-meshcheckingsubdivisons) | ✔ | float = 10 | ↑ trace count | More thorough anti-mesh check (more CPU) | Coarser check |
| `MinDistanceBetweenBunkers` (also GUS) [†](#note-game-mindistancebetweenbunkers) | ✔ | float = 3000 | ↑ min distance between bunkers | Larger area | Smaller area |
| `bNeedsPowerToActivateAquaticCompartments` (also GUS) [†](#note-game-bneedspowertoactivateaquaticcompartments) | ✔ | bool = True | switch | On: needs power to activate aquatic compartments | Off |
| `OutpostAllowMaxStructuresNearby` [†](#note-game-outpostallowmaxstructuresnearby) | ✔ | int = 50 | ↑ structures near outposts | More structures allowed nearby | Fewer |
| `bPassiveDefensesDamageRiderlessDinos` [†](#note-game-bpassivedefensesdamageriderlessdinos) | ✔ | bool = False | switch | On: passive defenses damage riderless dinos | Off |
| `bPreventTemplateOnSaddle` (also GUS) [†](#note-game-bpreventtemplateonsaddle) | ✔ | bool = False | switch | Template on saddle blocked | Template on saddle allowed |
| `RTSProximityToEnemyStructureScale` | ✗ | float = 1 | ↑ RTS proximity to enemy structure scale | More / stronger | Less / weaker |
| `StructureDamageRepairCooldown` | ✔ lim | float = 180 | ↑ structure damage repair cooldown | Longer | Shorter |
| `UseStructurePreventionVolumeTagString` |  | string = — |  |  |  |

Notes:

- <a id="note-game-ballowbunkermodulesaboveground"></a>`bAllowBunkerModulesAboveGround`: When on, bunker modules may be placed above ground.
- <a id="note-game-ballowbunkermodulesinpreventionzones"></a>`bAllowBunkerModulesInPreventionZones`: When off, bunker modules are refused inside prevention zones.
- <a id="note-game-ballowbunkersinpreventionzones"></a>`bAllowBunkersInPreventionZones`: When off, bunkers are refused inside prevention zones.
- <a id="note-game-ballowdinoaiinsidebunkers"></a>`bAllowDinoAIInsideBunkers`: When off, creature AI stops inside bunkers.
- <a id="note-game-ballowplatformsaddlemultifloors"></a>`bAllowPlatformSaddleMultiFloors`: No map in the game sets this; its effect is not confirmed.
- <a id="note-game-ballowridingdinosinsidebunkers"></a>`bAllowRidingDinosInsideBunkers`: Whether creatures can be ridden inside bunkers.
- <a id="note-game-bunkerunderhpthresholddmgmultiplier"></a>`BunkerUnderHPThresholdDmgMultiplier`: Incoming damage × this once the bunker is under EnemyAccessBunkerHPThreshold.
- <a id="note-game-cityoutpostallowmaxstructuresnearby"></a>`CityOutpostAllowMaxStructuresNearby`: Lost Colony city outposts: max player structures near a spawn point (above this, the outpost doesn't spawn there).
- <a id="note-game-cropplotstacklimit"></a>`CropPlotStackLimit`: Max crop plots stacked on each other (shown as "Can't stack more than N crop plots").
- <a id="note-game-bdisablestructureplacementcollision"></a>`bDisableStructurePlacementCollision`: When on, structure placement skips the world-geometry obstruction check.
- <a id="note-game-bdisablewirelesscraftingforstructures"></a>`bDisableWirelessCraftingForStructures`: When on, structures can't craft wirelessly.
- <a id="note-game-enemyaccessbunkerhpthreshold"></a>`EnemyAccessBunkerHPThreshold`: Enemies can access when health / max health ≤ this (fraction 0–1).
- <a id="note-game-bflyerplatformallowunaligneddinobasing"></a>`bFlyerPlatformAllowUnalignedDinoBasing`: When on, creatures may stand unaligned on flyer platform saddles.
- <a id="note-game-bforcegachaunhappyincaves"></a>`bForceGachaUnhappyInCaves`: When on, gachas are unhappy in caves.
- <a id="note-game-bhardlimitturretsinrange"></a>`bHardLimitTurretsInRange`: Turret hard-limit checks (turrets, Spindles): when on, turrets over the limit stop working.
- <a id="note-game-bignorestructurespreventionvolumes"></a>`bIgnoreStructuresPreventionVolumes`: When on, structure-prevention volumes are ignored. Not applied when set in Game.ini.
- <a id="note-game-blimitbunkerspertribe"></a>`bLimitBunkersPerTribe`: When on, LimitBunkersPerTribeNum applies.
- <a id="note-game-limitbunkerspertribenum"></a>`LimitBunkersPerTribeNum`: Max bunkers per tribe (with LimitBunkersPerTribe).
- <a id="note-game-limitcloningchambersinrangenum"></a>`LimitCloningChambersInRangeNum`: If ≥ 0, max chambers within LimitCloningChambersRange.
- <a id="note-game-limitcloningchambersintribenum"></a>`LimitCloningChambersInTribeNum`: If ≥ 0, max chambers per tribe.
- <a id="note-game-limitcloningchambersrange"></a>`LimitCloningChambersRange`: Radius for LimitCloningChambersInRangeNum.
- <a id="note-game-limitgeneratorsnum"></a>`LimitGeneratorsNum`: If > 0, max generators within LimitGeneratorsRange.
- <a id="note-game-limitgeneratorsrange"></a>`LimitGeneratorsRange`: If > 0, radius for LimitGeneratorsNum.
- <a id="note-game-limitlinkedstoragesnum"></a>`LimitLinkedStoragesNum`: Linked storage: if > 0, max linked storages.
- <a id="note-game-limitreplicatorspersaddle"></a>`LimitReplicatorsPerSaddle`: Tek Replicator: if ≥ 0, max replicators per saddle.
- <a id="note-game-blimitturretsinrange"></a>`bLimitTurretsInRange`: When on, LimitTurretsNum / LimitTurretsRange apply.
- <a id="note-game-limitturretsnum"></a>`LimitTurretsNum`: Max turrets within LimitTurretsRange (with bLimitTurretsInRange).
- <a id="note-game-limitturretsrange"></a>`LimitTurretsRange`: Radius for the turret limit (with bLimitTurretsInRange).
- <a id="note-game-maxgateframeonsaddles"></a>`MaxGateFrameOnSaddles`: Negative = no limit; 0 = none allowed; otherwise max gateways per platform saddle.
- <a id="note-game-maxplatformsaddlestructurelimit"></a>`MaxPlatformSaddleStructureLimit`: If > 0, max structures on a platform saddle.
- <a id="note-game-meshcheckingpercentagetofail"></a>`MeshCheckingPercentageToFail`: Parameter of the anti-meshing check.
- <a id="note-game-meshcheckingraydistance"></a>`MeshCheckingRayDistance`: Parameter of the anti-meshing check (trace distance).
- <a id="note-game-meshcheckingsubdivisons"></a>`MeshCheckingSubdivisons`: Parameter of the anti-meshing check (trace count).
- <a id="note-game-mindistancebetweenbunkers"></a>`MinDistanceBetweenBunkers`: If > 0, bunkers must be at least this far apart.
- <a id="note-game-bneedspowertoactivateaquaticcompartments"></a>`bNeedsPowerToActivateAquaticCompartments`: When on, aquatic compartments need power to activate.
- <a id="note-game-outpostallowmaxstructuresnearby"></a>`OutpostAllowMaxStructuresNearby`: Lost Colony outposts: max player structures near a spawn point (above this, the outpost doesn't spawn there).
- <a id="note-game-bpassivedefensesdamageriderlessdinos"></a>`bPassiveDefensesDamageRiderlessDinos`: Spike walls: when on, they also damage riderless creatures.
- <a id="note-game-bpreventtemplateonsaddle"></a>`bPreventTemplateOnSaddle`: When on, structure templates can't be placed on saddles.
