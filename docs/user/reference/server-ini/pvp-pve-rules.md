# PvP / PvE rules

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`AllowCaveBuildingPvE`](#allowcavebuildingpve) | bool = False | PvE: building in caves allowed |
| [`AllowCaveBuildingPvP`](#allowcavebuildingpvp) | bool = True | PvP: building in caves allowed |
| [`AllowFlyerCarryPvE`](#allowflyercarrypve) | bool = False | Flyer carry PvE allowed |
| [`AllowRaidDinoFeeding`](#allowraiddinofeeding) | bool = False | Raid dino feeding allowed |
| [`AllowTeslaCoilCaveBuildingPVP`](#allowteslacoilcavebuildingpvp) | bool = False | Tesla coil cave building PvP allowed |
| [`DisableDinoDecayPvE`](#disabledinodecaypve) | bool = False | PvE: tames never auto-decay |
| [`DisablePvEGamma`](#disablepvegamma) | bool = False | PvE gamma off |
| [`DisableStructureDecayPvE`](#disablestructuredecaypve) | bool = False | PvE: structures never auto-decay |
| [`EnablePvPGamma`](#enablepvpgamma) | bool = False | PvP gamma on |
| [`IgnorePVPMountedWeaponryRestrictions`](#ignorepvpmountedweaponryrestrictions) | bool = False | On: ignore PvP mounted weaponry restrictions |
| [`PreventOfflinePvP`](#preventofflinepvp) | bool = False | Offline PvP blocked |
| [`PreventOfflinePvPInterval`](#preventofflinepvpinterval) | float = 0 | ↑ prevent offline PvP interval |
| [`PvEAllowStructuresAtSupplyDrops`](#pveallowstructuresatsupplydrops) | bool = False | On: PvE allow structures at supply drops |
| [`PvEDinoDecayPeriodMultiplier`](#pvedinodecayperiodmultiplier) | float = 1 | ↑ time before decay |
| [`PvEStructureDecayPeriodMultiplier`](#pvestructuredecayperiodmultiplier) | float = 1 | ↑ time before decay |
| [`PvPDinoDecay`](#pvpdinodecay) | bool = False | PvP: tames auto-decay |
| [`PvPStructureDecay`](#pvpstructuredecay) | bool = False | PvP: structures auto-decay |
| [`RaidDinoCharacterFoodDrainMultiplier`](#raiddinocharacterfooddrainmultiplier) | float = 1 | ↑ drain rate |
| [`ServerHardcore`](#serverhardcore) | bool = False | Hardcore: death resets the survivor |
| [`ServerPVE`](#serverpve) | bool = False | PvE server |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bAllowTeslaCoilCaveBuildingPVP`](#ballowteslacoilcavebuildingpvp) (also GUS) | bool = False | Tesla coil cave building PvP allowed |
| [`AutoPvEStartTimeSeconds`](#autopvestarttimeseconds) | float = 0 | ↑ auto PvE start time seconds |
| [`AutoPvEStopTimeSeconds`](#autopvestoptimeseconds) | float = 0 | ↑ auto PvE stop time seconds |
| [`bAutoPvETimer`](#bautopvetimer) | bool = False | On: auto PvE timer |
| [`bAutoPvEUseSystemTime`](#bautopveusesystemtime) | bool = False | On: auto PvE use system time |
| [`bDisableFriendlyFire`](#bdisablefriendlyfire) | bool = False | Friendly fire off |
| [`bDisableRailgunPVP`](#bdisablerailgunpvp) | bool = False | Railgun PvP off |
| [`DisableRailgunPVP`](#disablerailgunpvp) | bool = False | Railgun PvP off |
| [`bIncreasePvPRespawnInterval`](#bincreasepvprespawninterval) | bool = True | On: increase PvP respawn interval |
| [`IncreasePvPRespawnIntervalBaseAmount`](#increasepvprespawnintervalbaseamount) | float = 60 | ↑ first PvP respawn penalty |
| [`IncreasePvPRespawnIntervalCheckPeriod`](#increasepvprespawnintervalcheckperiod) | float = 300 | ↑ increase PvP respawn interval check period |
| [`IncreasePvPRespawnIntervalMultiplier`](#increasepvprespawnintervalmultiplier) | float = 2 | ↑ penalty growth |
| [`MaxAllowedRespawnInterval`](#maxallowedrespawninterval) | float = 1800 | ↑ respawn penalty cap |
| [`PreventOfflinePvPConnectionInvincibleInterval`](#preventofflinepvpconnectioninvincibleinterval) | float = 5 | ↑ prevent offline PvP connection invincible interval |
| [`bPvEAllowTribeWar`](#bpveallowtribewar) | bool = True | On: PvE allow tribe war |
| [`bPvEAllowTribeWarCancel`](#bpveallowtribewarcancel) | bool = False | On: PvE allow tribe war cancel |
| [`bPvEDisableFriendlyFire`](#bpvedisablefriendlyfire) | bool = False | On: PvE disable friendly fire |
| [`PvPZoneStructureDamageMultiplier`](#pvpzonestructuredamagemultiplier) | float = 6 | ↑ damage dealt |

## Key details

### `AllowCaveBuildingPvE`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: PvE: building in caves allowed
- False: PvE: cave building refused
- Note: PvE servers: when off, structures can't be placed inside caves.

### `AllowCaveBuildingPvP`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True
- Confirmed: ✔
- True: PvP: building in caves allowed
- False: PvP: cave building refused
- Note: PvP servers: when off, structures can't be placed inside caves.

### `AllowFlyerCarryPvE`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Flyer carry PvE allowed
- False: Flyer carry PvE not allowed
- Note: When on, flyers may pick up tribe-owned targets on PvE.

### `AllowRaidDinoFeeding`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Raid dino feeding allowed
- False: Raid dino feeding not allowed
- Note: Titanosaur / its inventory and Sweet Veggie Cake: when on, raid creatures can be fed.

### `AllowTeslaCoilCaveBuildingPVP`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Tesla coil cave building PvP allowed
- False: Tesla coil cave building PvP not allowed
- Note: When off, refused in caves on PvP.

### `DisableDinoDecayPvE`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: PvE: tames never auto-decay
- False: PvE: tames auto-decay
- Note: PvE only: when on, creature decay timers are reset, so tames never auto-decay.

### `DisablePvEGamma`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: PvE gamma off
- False: PvE gamma on

### `DisableStructureDecayPvE`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: PvE: structures never auto-decay
- False: PvE: structures auto-decay
- Note: PvE only: when on, structure decay timers are reset, so structures never auto-decay.

### `EnablePvPGamma`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: PvP gamma on
- False: PvP gamma off

### `IgnorePVPMountedWeaponryRestrictions`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ◐
- True: On: ignore PvP mounted weaponry restrictions
- False: Off
- Note: On = PvP mounted-weapon restrictions ignored.

### `PreventOfflinePvP`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Offline PvP blocked
- False: Offline PvP allowed

### `PreventOfflinePvPInterval`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✗
- Raising changes: ↑ prevent offline PvP interval
- Raised: Longer
- Lowered: Shorter

### `PvEAllowStructuresAtSupplyDrops`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: PvE allow structures at supply drops
- False: Off

### `PvEDinoDecayPeriodMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ time before decay
- Raised: Tames take longer to auto-decay
- Lowered: Tames decay sooner
- Note: Creature decay period × this.

### `PvEStructureDecayPeriodMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ time before decay
- Raised: Structures take longer to auto-decay
- Lowered: Structures decay sooner
- Note: Structure decay period × this.

### `PvPDinoDecay`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: PvP: tames auto-decay
- False: PvP: no tame decay
- Note: PvP only: tames auto-decay only when this is on.

### `PvPStructureDecay`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: PvP: structures auto-decay
- False: PvP: no structure decay
- Note: PvP only: structures auto-decay only when this is on.

### `RaidDinoCharacterFoodDrainMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower
- Note: Food drain of raid creatures x this.

### `ServerHardcore`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Hardcore: death resets the survivor
- False: Normal respawn
- Note: When on, hardcore death handling runs.

### `ServerPVE`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: PvE server
- False: PvP server
- Note: When on, damage between different tribes/players is blocked (PvE).

### `bAllowTeslaCoilCaveBuildingPVP`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Tesla coil cave building PvP allowed
- False: Tesla coil cave building PvP not allowed
- Note: When off, refused in caves on PvP.

### `AutoPvEStartTimeSeconds`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔ lim
- Raising changes: ↑ auto PvE start time seconds
- Raised: Longer
- Lowered: Shorter

### `AutoPvEStopTimeSeconds`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔ lim
- Raising changes: ↑ auto PvE stop time seconds
- Raised: Longer
- Lowered: Shorter

### `bAutoPvETimer`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: auto PvE timer
- False: Off
- Note: When on, the server switches between PvE and PvP by time of day (in-game, or real time with bAutoPvEUseSystemTime), using AutoPvEStartTimeSeconds and AutoPvEStopTimeSeconds.

### `bAutoPvEUseSystemTime`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: auto PvE use system time
- False: Off
- Note: When on, the auto-PvE window uses the server's real clock; off = in-game time.

### `bDisableFriendlyFire`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Friendly fire off
- False: Friendly fire on
- Note: When on, friendly fire is blocked.

### `bDisableRailgunPVP`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Railgun PvP off
- False: Railgun PvP on
- Note: When on, it can't fire on PvP.

### `DisableRailgunPVP`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Railgun PvP off
- False: Railgun PvP on
- Note: When on, it can't fire on PvP.

### `bIncreasePvPRespawnInterval`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: On: increase PvP respawn interval
- False: Off
- Note: Switches on the PvP respawn penalty that IncreasePvPRespawnInterval* configure.

### `IncreasePvPRespawnIntervalBaseAmount`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 60
- Confirmed: ✔
- Raising changes: ↑ first PvP respawn penalty
- Raised: Longer first respawn penalty
- Lowered: Shorter
- Note: First PvP respawn penalty (seconds); later ones scale by IncreasePvPRespawnIntervalMultiplier, capped at MaxAllowedRespawnInterval.

### `IncreasePvPRespawnIntervalCheckPeriod`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 300
- Confirmed: ✔ lim
- Raising changes: ↑ increase PvP respawn interval check period
- Raised: Longer
- Lowered: Shorter

### `IncreasePvPRespawnIntervalMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 2
- Confirmed: ✔ ×
- Raising changes: ↑ penalty growth
- Raised: Respawn penalty grows faster with repeat deaths
- Lowered: Grows slower

### `MaxAllowedRespawnInterval`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1800
- Confirmed: ✔
- Raising changes: ↑ respawn penalty cap
- Raised: Longer maximum respawn delay
- Lowered: Shorter
- Note: Cap on the PvP respawn delay (seconds).

### `PreventOfflinePvPConnectionInvincibleInterval`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 5
- Confirmed: ✗
- Raising changes: ↑ prevent offline PvP connection invincible interval
- Raised: Longer
- Lowered: Shorter

### `bPvEAllowTribeWar`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: On: PvE allow tribe war
- False: Off
- Note: Off = no tribe wars on PvE servers.

### `bPvEAllowTribeWarCancel`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: PvE allow tribe war cancel
- False: Off

### `bPvEDisableFriendlyFire`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: PvE disable friendly fire
- False: Off
- Note: When on, members of the same tribe deal no damage to each other (PvE).

### `PvPZoneStructureDamageMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 6
- Confirmed: ✔
- Raising changes: ↑ damage dealt
- Raised: More damage
- Lowered: Less damage
- Note: If > 0, damage to structures in PvP zones x this.
