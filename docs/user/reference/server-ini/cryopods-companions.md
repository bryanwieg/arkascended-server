# Cryopods & companions

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AllowCryoFridgeOnSaddle` † | ✔ | bool = False |  | switch | Cryo fridge on saddle allowed | Cryo fridge on saddle not allowed |
| `ArmadoggoDeathCooldown` † | ✔ | float = 0 |  | ↑ armadoggo death cooldown | Longer | Shorter |
| `CompanionsDeathCooldown` † | ✔ | float = 0 |  | ↑ companions death cooldown | Longer | Shorter |
| `CryoHospitalHoursToDrainTorpor` † | ✔ | float = 1 | yes | ↑ drain rate | Drains faster | Drains slower |
| `CryoHospitalHoursToRegenFood` † | ✔ | float = 24 | yes | ↑ cryo hospital hours to regen food | Longer | Shorter |
| `CryoHospitalHoursToRegenHP` † | ✔ | float = 1 | yes | ↑ cryo hospital hours to regen HP | Longer | Shorter |
| `CryoHospitalMatingCooldownReduction` † | ✔ | float = 2 | yes | ↑ mating cooldown reduction | Mating cooldown shrinks faster in the Cryo Hospital | Slower |
| `CryopodFridgeCooldownTime` † | ✔ | float = 90 |  | ↑ cryopod fridge cooldown time | Longer | Shorter |
| `CryopodNerfDamageMult` † | ✔ | float = 0 |  | ↑ damage dealt after uncryo | Freshly released creatures deal more damage (milder nerf) | Deal less damage (harsher nerf) |
| `CryopodNerfDuration` † | ✔ | float = 0 |  | ↑ nerf duration | The post-cryo nerf lasts longer | Shorter |
| `CryopodNerfIncomingDamageMult` † | ✗ | float = 0 |  | ↑ damage taken after uncryo | Freshly released creatures take more damage | Take less damage |
| `CryopodNerfIncomingDamageMultPercent` † | ✔ | float = 0 |  | ↑ damage taken after uncryo | Freshly released creatures take more damage | Take less damage |
| `DisableCryopodEnemyCheck` † | ✔ | bool = False |  | switch | Cryopod enemy check off | Cryopod enemy check on |
| `DisableCryopodFridgeRequirement` † | ✔ | bool = False |  | switch | Cryopod fridge requirement off | Cryopod fridge requirement on |
| `EnableCryopodNerf` † | ✔ | bool = False |  | switch | Cryopod nerf on | Cryopod nerf off |
| `EnableCryoSicknessPVE` † | ✔ | bool = False |  | switch | Cryo sickness PvE on | Cryo sickness PvE off |
| `YoungIceFoxDeathCooldown` † | ✔ | float = 0 |  | ↑ young ice fox death cooldown | Longer | Shorter |

Notes:

- `AllowCryoFridgeOnSaddle`: When off, Cryofridges can't be placed on saddles.
- `ArmadoggoDeathCooldown`: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.
- `CompanionsDeathCooldown`: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.
- `CryoHospitalHoursToDrainTorpor`: In the Cryo Hospital, torpor drain rate = full amount / this hours; higher = slower.
- `CryoHospitalHoursToRegenFood`: In the Cryo Hospital, food regen rate = full amount / this hours; higher = slower.
- `CryoHospitalHoursToRegenHP`: In the Cryo Hospital, health regen rate = full amount / this hours; higher = slower.
- `CryoHospitalMatingCooldownReduction`: On release, the mating cooldown is reduced by time spent in the Cryo Hospital × this.
- `CryopodFridgeCooldownTime`: Seconds before a cryopod can be taken out of a Cryofridge again.
- `CryopodNerfDamageMult`: Damage multiplier during the cryopod nerf.
- `CryopodNerfDuration`: Duration of the cryopod nerf (seconds).
- `CryopodNerfIncomingDamageMult`: Load not confirmed.
- `CryopodNerfIncomingDamageMultPercent`: Incoming-damage multiplier during the cryopod nerf.
- `DisableCryopodEnemyCheck`: When on, the 'enemies nearby' check is skipped.
- `DisableCryopodFridgeRequirement`: When on, cryopods don't need a Cryofridge/powered storage.
- `EnableCryopodNerf`: When on, released creatures get the cryopod nerf (CryopodNerfDuration, CryopodNerfDamageMult, CryopodNerfIncomingDamageMultPercent).
- `EnableCryoSicknessPVE`: When on, cryo sickness applies on PvE too.
- `YoungIceFoxDeathCooldown`: If > 0, post-death cryo duration (seconds); 0 = creature default.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowCryoFridgeOnSaddle` (also GUS) † | ✔ | bool = False | switch | Cryo fridge on saddle allowed | Cryo fridge on saddle not allowed |
| `ArmadoggoDeathCooldown` (also GUS) † | ✔ | float = 0 | ↑ armadoggo death cooldown | Longer | Shorter |
| `CompanionsDeathCooldown` (also GUS) † | ✔ | float = 0 | ↑ companions death cooldown | Longer | Shorter |
| `CryoHospitalHoursToDrainTorpor` (also GUS) † | ✔ | float = 1 | ↑ drain rate | Drains faster | Drains slower |
| `CryoHospitalHoursToRegenFood` (also GUS) † | ✔ | float = 24 | ↑ cryo hospital hours to regen food | Longer | Shorter |
| `CryoHospitalHoursToRegenHP` (also GUS) † | ✔ | float = 1 | ↑ cryo hospital hours to regen HP | Longer | Shorter |
| `CryoHospitalMatingCooldownReduction` (also GUS) † | ✔ | float = 2 | ↑ mating cooldown reduction | Mating cooldown shrinks faster in the Cryo Hospital | Slower |
| `CryopodFridgeCooldownTime` (also GUS) † | ✔ | float = 90 | ↑ cryopod fridge cooldown time | Longer | Shorter |
| `bDisableCryopodEnemyCheck` (also GUS) † | ✔ | bool = False | switch | Cryopod enemy check off | Cryopod enemy check on |
| `bDisableCryopodFridgeRequirement` (also GUS) † | ✔ | bool = False | switch | Cryopod fridge requirement off | Cryopod fridge requirement on |
| `YoungIceFoxDeathCooldown` (also GUS) † | ✔ | float = 0 | ↑ young ice fox death cooldown | Longer | Shorter |

Notes:

- `bAllowCryoFridgeOnSaddle`: When off, Cryofridges can't be placed on saddles.
- `ArmadoggoDeathCooldown`: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.
- `CompanionsDeathCooldown`: If > 0, the companion's post-death cryo duration (seconds); 0 = creature default.
- `CryoHospitalHoursToDrainTorpor`: In the Cryo Hospital, torpor drain rate = full amount / this hours; higher = slower.
- `CryoHospitalHoursToRegenFood`: In the Cryo Hospital, food regen rate = full amount / this hours; higher = slower.
- `CryoHospitalHoursToRegenHP`: In the Cryo Hospital, health regen rate = full amount / this hours; higher = slower.
- `CryoHospitalMatingCooldownReduction`: On release, the mating cooldown is reduced by time spent in the Cryo Hospital × this.
- `CryopodFridgeCooldownTime`: Seconds before a cryopod can be taken out of a Cryofridge again.
- `bDisableCryopodEnemyCheck`: When on, the 'enemies nearby' check is skipped.
- `bDisableCryopodFridgeRequirement`: When on, cryopods don't need a Cryofridge/powered storage.
- `YoungIceFoxDeathCooldown`: If > 0, post-death cryo duration (seconds); 0 = creature default.
