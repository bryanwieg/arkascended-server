# Cryopods & companions

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`AllowCryoFridgeOnSaddle`](#allowcryofridgeonsaddle) | bool = False | Cryo fridge on saddle allowed |
| [`ArmadoggoDeathCooldown`](#armadoggodeathcooldown) | float = 0 | ↑ armadoggo death cooldown |
| [`CompanionsDeathCooldown`](#companionsdeathcooldown) | float = 0 | ↑ companions death cooldown |
| [`CryoHospitalHoursToDrainTorpor`](#cryohospitalhourstodraintorpor) | float = 1 | ↑ drain rate |
| [`CryoHospitalHoursToRegenFood`](#cryohospitalhourstoregenfood) | float = 24 | ↑ cryo hospital hours to regen food |
| [`CryoHospitalHoursToRegenHP`](#cryohospitalhourstoregenhp) | float = 1 | ↑ cryo hospital hours to regen HP |
| [`CryoHospitalMatingCooldownReduction`](#cryohospitalmatingcooldownreduction) | float = 2 | ↑ mating cooldown reduction |
| [`CryopodFridgeCooldownTime`](#cryopodfridgecooldowntime) | float = 90 | ↑ cryopod fridge cooldown time |
| [`CryopodNerfDamageMult`](#cryopodnerfdamagemult) | float = 0 | ↑ damage dealt after uncryo |
| [`CryopodNerfDuration`](#cryopodnerfduration) | float = 0 | ↑ nerf duration |
| [`CryopodNerfIncomingDamageMult`](#cryopodnerfincomingdamagemult) | float = 0 | ↑ damage taken after uncryo |
| [`CryopodNerfIncomingDamageMultPercent`](#cryopodnerfincomingdamagemultpercent) | float = 0 | ↑ damage taken after uncryo |
| [`DisableCryopodEnemyCheck`](#disablecryopodenemycheck) | bool = False | Cryopod enemy check off |
| [`DisableCryopodFridgeRequirement`](#disablecryopodfridgerequirement) | bool = False | Cryopod fridge requirement off |
| [`EnableCryopodNerf`](#enablecryopodnerf) | bool = False | Cryopod nerf on |
| [`EnableCryoSicknessPVE`](#enablecryosicknesspve) | bool = False | Cryo sickness PvE on |
| [`YoungIceFoxDeathCooldown`](#youngicefoxdeathcooldown) | float = 0 | ↑ young ice fox death cooldown |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bAllowCryoFridgeOnSaddle`](#ballowcryofridgeonsaddle) (also GUS) | bool = False | Cryo fridge on saddle allowed |
| [`ArmadoggoDeathCooldown`](#armadoggodeathcooldown-gameini) (also GUS) | float = 0 | ↑ armadoggo death cooldown |
| [`CompanionsDeathCooldown`](#companionsdeathcooldown-gameini) (also GUS) | float = 0 | ↑ companions death cooldown |
| [`CryoHospitalHoursToDrainTorpor`](#cryohospitalhourstodraintorpor-gameini) (also GUS) | float = 1 | ↑ drain rate |
| [`CryoHospitalHoursToRegenFood`](#cryohospitalhourstoregenfood-gameini) (also GUS) | float = 24 | ↑ cryo hospital hours to regen food |
| [`CryoHospitalHoursToRegenHP`](#cryohospitalhourstoregenhp-gameini) (also GUS) | float = 1 | ↑ cryo hospital hours to regen HP |
| [`CryoHospitalMatingCooldownReduction`](#cryohospitalmatingcooldownreduction-gameini) (also GUS) | float = 2 | ↑ mating cooldown reduction |
| [`CryopodFridgeCooldownTime`](#cryopodfridgecooldowntime-gameini) (also GUS) | float = 90 | ↑ cryopod fridge cooldown time |
| [`bDisableCryopodEnemyCheck`](#bdisablecryopodenemycheck) (also GUS) | bool = False | Cryopod enemy check off |
| [`bDisableCryopodFridgeRequirement`](#bdisablecryopodfridgerequirement) (also GUS) | bool = False | Cryopod fridge requirement off |
| [`YoungIceFoxDeathCooldown`](#youngicefoxdeathcooldown-gameini) (also GUS) | float = 0 | ↑ young ice fox death cooldown |

## Key details

### `AllowCryoFridgeOnSaddle`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Cryo fridge on saddle allowed
- False: Cryo fridge on saddle not allowed
- Note: When off, Cryofridges can't be placed on saddles.

### `ArmadoggoDeathCooldown`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ armadoggo death cooldown
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.

### `CompanionsDeathCooldown`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ companions death cooldown
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.

### `CryoHospitalHoursToDrainTorpor`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower
- Note: In the Cryo Hospital, torpor drain rate = full amount / this hours; higher = slower.

### `CryoHospitalHoursToRegenFood`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 24 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ cryo hospital hours to regen food
- Raised: Longer
- Lowered: Shorter
- Note: In the Cryo Hospital, food regen rate = full amount / this hours; higher = slower.

### `CryoHospitalHoursToRegenHP`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ cryo hospital hours to regen HP
- Raised: Longer
- Lowered: Shorter
- Note: In the Cryo Hospital, health regen rate = full amount / this hours; higher = slower.

### `CryoHospitalMatingCooldownReduction`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 2 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ mating cooldown reduction
- Raised: Mating cooldown shrinks faster in the Cryo Hospital
- Lowered: Slower
- Note: On release, the mating cooldown is reduced by time spent in the Cryo Hospital × this.

### `CryopodFridgeCooldownTime`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 90
- Confirmed: ✔
- Raising changes: ↑ cryopod fridge cooldown time
- Raised: Longer
- Lowered: Shorter
- Note: Seconds before a cryopod can be taken out of a Cryofridge again.

### `CryopodNerfDamageMult`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ damage dealt after uncryo
- Raised: Freshly released creatures deal more damage (milder nerf)
- Lowered: Deal less damage (harsher nerf)
- Note: Damage multiplier during the cryopod nerf.

### `CryopodNerfDuration`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ nerf duration
- Raised: The post-cryo nerf lasts longer
- Lowered: Shorter
- Note: Duration of the cryopod nerf (seconds).

### `CryopodNerfIncomingDamageMult`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✗
- Raising changes: ↑ damage taken after uncryo
- Raised: Freshly released creatures take more damage
- Lowered: Take less damage
- Note: Load not confirmed.

### `CryopodNerfIncomingDamageMultPercent`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ damage taken after uncryo
- Raised: Freshly released creatures take more damage
- Lowered: Take less damage
- Note: Incoming-damage multiplier during the cryopod nerf.

### `DisableCryopodEnemyCheck`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Cryopod enemy check off
- False: Cryopod enemy check on
- Note: When on, the 'enemies nearby' check is skipped.

### `DisableCryopodFridgeRequirement`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Cryopod fridge requirement off
- False: Cryopod fridge requirement on
- Note: When on, cryopods don't need a Cryofridge/powered storage.

### `EnableCryopodNerf`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Cryopod nerf on
- False: Cryopod nerf off
- Note: When on, released creatures get the cryopod nerf (CryopodNerfDuration, CryopodNerfDamageMult, CryopodNerfIncomingDamageMultPercent).

### `EnableCryoSicknessPVE`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Cryo sickness PvE on
- False: Cryo sickness PvE off
- Note: When on, cryo sickness applies on PvE too.

### `YoungIceFoxDeathCooldown`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ young ice fox death cooldown
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, post-death cryo duration (seconds); 0 = creature default.

### `bAllowCryoFridgeOnSaddle`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Cryo fridge on saddle allowed
- False: Cryo fridge on saddle not allowed
- Note: When off, Cryofridges can't be placed on saddles.

### `ArmadoggoDeathCooldown` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ armadoggo death cooldown
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.

### `CompanionsDeathCooldown` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ companions death cooldown
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.

### `CryoHospitalHoursToDrainTorpor` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ drain rate
- Raised: Drains faster
- Lowered: Drains slower
- Note: In the Cryo Hospital, torpor drain rate = full amount / this hours; higher = slower.

### `CryoHospitalHoursToRegenFood` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 24
- Confirmed: ✔
- Raising changes: ↑ cryo hospital hours to regen food
- Raised: Longer
- Lowered: Shorter
- Note: In the Cryo Hospital, food regen rate = full amount / this hours; higher = slower.

### `CryoHospitalHoursToRegenHP` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ cryo hospital hours to regen HP
- Raised: Longer
- Lowered: Shorter
- Note: In the Cryo Hospital, health regen rate = full amount / this hours; higher = slower.

### `CryoHospitalMatingCooldownReduction` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 2
- Confirmed: ✔
- Raising changes: ↑ mating cooldown reduction
- Raised: Mating cooldown shrinks faster in the Cryo Hospital
- Lowered: Slower
- Note: On release, the mating cooldown is reduced by time spent in the Cryo Hospital × this.

### `CryopodFridgeCooldownTime` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 90
- Confirmed: ✔
- Raising changes: ↑ cryopod fridge cooldown time
- Raised: Longer
- Lowered: Shorter
- Note: Seconds before a cryopod can be taken out of a Cryofridge again.

### `bDisableCryopodEnemyCheck`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Cryopod enemy check off
- False: Cryopod enemy check on
- Note: When on, the 'enemies nearby' check is skipped.

### `bDisableCryopodFridgeRequirement`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Cryopod fridge requirement off
- False: Cryopod fridge requirement on
- Note: When on, cryopods don't need a Cryofridge/powered storage.

### `YoungIceFoxDeathCooldown` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ young ice fox death cooldown
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, post-death cryo duration (seconds); 0 = creature default.
