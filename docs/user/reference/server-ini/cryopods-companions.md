# Cryopods & companions

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AllowCryoFridgeOnSaddle` [†](#note-gus-allowcryofridgeonsaddle) | ✔ | bool = False |  | switch | Cryo fridge on saddle allowed | Cryo fridge on saddle not allowed |
| `ArmadoggoDeathCooldown` [†](#note-gus-armadoggodeathcooldown) | ✔ | float = 0 |  | ↑ armadoggo death cooldown | Longer | Shorter |
| `CompanionsDeathCooldown` [†](#note-gus-companionsdeathcooldown) | ✔ | float = 0 |  | ↑ companions death cooldown | Longer | Shorter |
| `CryoHospitalHoursToDrainTorpor` [†](#note-gus-cryohospitalhourstodraintorpor) | ✔ | float = 1 | yes | ↑ drain rate | Drains faster | Drains slower |
| `CryoHospitalHoursToRegenFood` [†](#note-gus-cryohospitalhourstoregenfood) | ✔ | float = 24 | yes | ↑ cryo hospital hours to regen food | Longer | Shorter |
| `CryoHospitalHoursToRegenHP` [†](#note-gus-cryohospitalhourstoregenhp) | ✔ | float = 1 | yes | ↑ cryo hospital hours to regen HP | Longer | Shorter |
| `CryoHospitalMatingCooldownReduction` [†](#note-gus-cryohospitalmatingcooldownreduction) | ✔ | float = 2 | yes | ↑ mating cooldown reduction | Mating cooldown shrinks faster in the Cryo Hospital | Slower |
| `CryopodFridgeCooldownTime` [†](#note-gus-cryopodfridgecooldowntime) | ✔ | float = 90 |  | ↑ cryopod fridge cooldown time | Longer | Shorter |
| `CryopodNerfDamageMult` [†](#note-gus-cryopodnerfdamagemult) | ✔ | float = 0 |  | ↑ damage dealt after uncryo | Freshly released creatures deal more damage (milder nerf) | Deal less damage (harsher nerf) |
| `CryopodNerfDuration` [†](#note-gus-cryopodnerfduration) | ✔ | float = 0 |  | ↑ nerf duration | The post-cryo nerf lasts longer | Shorter |
| `CryopodNerfIncomingDamageMult` [†](#note-gus-cryopodnerfincomingdamagemult) | ✗ | float = 0 |  | ↑ damage taken after uncryo | Freshly released creatures take more damage | Take less damage |
| `CryopodNerfIncomingDamageMultPercent` [†](#note-gus-cryopodnerfincomingdamagemultpercent) | ✔ | float = 0 |  | ↑ damage taken after uncryo | Freshly released creatures take more damage | Take less damage |
| `DisableCryopodEnemyCheck` [†](#note-gus-disablecryopodenemycheck) | ✔ | bool = False |  | switch | Cryopod enemy check off | Cryopod enemy check on |
| `DisableCryopodFridgeRequirement` [†](#note-gus-disablecryopodfridgerequirement) | ✔ | bool = False |  | switch | Cryopod fridge requirement off | Cryopod fridge requirement on |
| `EnableCryopodNerf` [†](#note-gus-enablecryopodnerf) | ✔ | bool = False |  | switch | Cryopod nerf on | Cryopod nerf off |
| `EnableCryoSicknessPVE` [†](#note-gus-enablecryosicknesspve) | ✔ | bool = False |  | switch | Cryo sickness PvE on | Cryo sickness PvE off |
| `YoungIceFoxDeathCooldown` [†](#note-gus-youngicefoxdeathcooldown) | ✔ | float = 0 |  | ↑ young ice fox death cooldown | Longer | Shorter |

Notes:

- <a id="note-gus-allowcryofridgeonsaddle"></a>`AllowCryoFridgeOnSaddle`: When off, Cryofridges can't be placed on saddles.
- <a id="note-gus-armadoggodeathcooldown"></a>`ArmadoggoDeathCooldown`: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.
- <a id="note-gus-companionsdeathcooldown"></a>`CompanionsDeathCooldown`: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.
- <a id="note-gus-cryohospitalhourstodraintorpor"></a>`CryoHospitalHoursToDrainTorpor`: In the Cryo Hospital, torpor drain rate = full amount / this hours; higher = slower.
- <a id="note-gus-cryohospitalhourstoregenfood"></a>`CryoHospitalHoursToRegenFood`: In the Cryo Hospital, food regen rate = full amount / this hours; higher = slower.
- <a id="note-gus-cryohospitalhourstoregenhp"></a>`CryoHospitalHoursToRegenHP`: In the Cryo Hospital, health regen rate = full amount / this hours; higher = slower.
- <a id="note-gus-cryohospitalmatingcooldownreduction"></a>`CryoHospitalMatingCooldownReduction`: On release, the mating cooldown is reduced by time spent in the Cryo Hospital × this.
- <a id="note-gus-cryopodfridgecooldowntime"></a>`CryopodFridgeCooldownTime`: Seconds before a cryopod can be taken out of a Cryofridge again.
- <a id="note-gus-cryopodnerfdamagemult"></a>`CryopodNerfDamageMult`: Damage multiplier during the cryopod nerf.
- <a id="note-gus-cryopodnerfduration"></a>`CryopodNerfDuration`: Duration of the cryopod nerf (seconds).
- <a id="note-gus-cryopodnerfincomingdamagemult"></a>`CryopodNerfIncomingDamageMult`: Load not confirmed.
- <a id="note-gus-cryopodnerfincomingdamagemultpercent"></a>`CryopodNerfIncomingDamageMultPercent`: Incoming-damage multiplier during the cryopod nerf.
- <a id="note-gus-disablecryopodenemycheck"></a>`DisableCryopodEnemyCheck`: When on, the 'enemies nearby' check is skipped.
- <a id="note-gus-disablecryopodfridgerequirement"></a>`DisableCryopodFridgeRequirement`: When on, cryopods don't need a Cryofridge/powered storage.
- <a id="note-gus-enablecryopodnerf"></a>`EnableCryopodNerf`: When on, released creatures get the cryopod nerf (CryopodNerfDuration, CryopodNerfDamageMult, CryopodNerfIncomingDamageMultPercent).
- <a id="note-gus-enablecryosicknesspve"></a>`EnableCryoSicknessPVE`: When on, cryo sickness applies on PvE too.
- <a id="note-gus-youngicefoxdeathcooldown"></a>`YoungIceFoxDeathCooldown`: If > 0, post-death cryo duration (seconds); 0 = creature default.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowCryoFridgeOnSaddle` (also GUS) [†](#note-game-ballowcryofridgeonsaddle) | ✔ | bool = False | switch | Cryo fridge on saddle allowed | Cryo fridge on saddle not allowed |
| `ArmadoggoDeathCooldown` (also GUS) [†](#note-game-armadoggodeathcooldown) | ✔ | float = 0 | ↑ armadoggo death cooldown | Longer | Shorter |
| `CompanionsDeathCooldown` (also GUS) [†](#note-game-companionsdeathcooldown) | ✔ | float = 0 | ↑ companions death cooldown | Longer | Shorter |
| `CryoHospitalHoursToDrainTorpor` (also GUS) [†](#note-game-cryohospitalhourstodraintorpor) | ✔ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `CryoHospitalHoursToRegenFood` (also GUS) [†](#note-game-cryohospitalhourstoregenfood) | ✔ | float = 24 | ↑ cryo hospital hours to regen food | Longer | Shorter |
| `CryoHospitalHoursToRegenHP` (also GUS) [†](#note-game-cryohospitalhourstoregenhp) | ✔ | float = 1 | ↑ cryo hospital hours to regen HP | Longer | Shorter |
| `CryoHospitalMatingCooldownReduction` (also GUS) [†](#note-game-cryohospitalmatingcooldownreduction) | ✔ | float = 2 | ↑ mating cooldown reduction | Mating cooldown shrinks faster in the Cryo Hospital | Slower |
| `CryopodFridgeCooldownTime` (also GUS) [†](#note-game-cryopodfridgecooldowntime) | ✔ | float = 90 | ↑ cryopod fridge cooldown time | Longer | Shorter |
| `bDisableCryopodEnemyCheck` (also GUS) [†](#note-game-bdisablecryopodenemycheck) | ✔ | bool = False | switch | Cryopod enemy check off | Cryopod enemy check on |
| `bDisableCryopodFridgeRequirement` (also GUS) [†](#note-game-bdisablecryopodfridgerequirement) | ✔ | bool = False | switch | Cryopod fridge requirement off | Cryopod fridge requirement on |
| `YoungIceFoxDeathCooldown` (also GUS) [†](#note-game-youngicefoxdeathcooldown) | ✔ | float = 0 | ↑ young ice fox death cooldown | Longer | Shorter |

Notes:

- <a id="note-game-ballowcryofridgeonsaddle"></a>`bAllowCryoFridgeOnSaddle`: When off, Cryofridges can't be placed on saddles.
- <a id="note-game-armadoggodeathcooldown"></a>`ArmadoggoDeathCooldown`: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.
- <a id="note-game-companionsdeathcooldown"></a>`CompanionsDeathCooldown`: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.
- <a id="note-game-cryohospitalhourstodraintorpor"></a>`CryoHospitalHoursToDrainTorpor`: In the Cryo Hospital, torpor drain rate = full amount / this hours; higher = slower.
- <a id="note-game-cryohospitalhourstoregenfood"></a>`CryoHospitalHoursToRegenFood`: In the Cryo Hospital, food regen rate = full amount / this hours; higher = slower.
- <a id="note-game-cryohospitalhourstoregenhp"></a>`CryoHospitalHoursToRegenHP`: In the Cryo Hospital, health regen rate = full amount / this hours; higher = slower.
- <a id="note-game-cryohospitalmatingcooldownreduction"></a>`CryoHospitalMatingCooldownReduction`: On release, the mating cooldown is reduced by time spent in the Cryo Hospital × this.
- <a id="note-game-cryopodfridgecooldowntime"></a>`CryopodFridgeCooldownTime`: Seconds before a cryopod can be taken out of a Cryofridge again.
- <a id="note-game-bdisablecryopodenemycheck"></a>`bDisableCryopodEnemyCheck`: When on, the 'enemies nearby' check is skipped.
- <a id="note-game-bdisablecryopodfridgerequirement"></a>`bDisableCryopodFridgeRequirement`: When on, cryopods don't need a Cryofridge/powered storage.
- <a id="note-game-youngicefoxdeathcooldown"></a>`YoungIceFoxDeathCooldown`: If > 0, post-death cryo duration (seconds); 0 = creature default.
