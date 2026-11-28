# Breeding & imprinting

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`AllowAnyoneBabyImprintCuddle`](#allowanyonebabyimprintcuddle) | bool = False | Anyone baby imprint cuddle allowed |
| [`DisableGeneTraits`](#disablegenetraits) | bool = False | Gene traits off |
| [`DisableImprintDinoBuff`](#disableimprintdinobuff) | bool = False | Imprint dino buff off |
| [`FreezeReaperPregnancy`](#freezereaperpregnancy) | bool = False | On: freeze reaper pregnancy |
| [`PreventMateBoost`](#preventmateboost) | bool = False | Mate boost blocked |
| [`PreventTekChemBenchBabies`](#preventtekchembenchbabies) | bool = False | Tek chem bench babies blocked |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`BabyCuddleGracePeriodMultiplier`](#babycuddlegraceperiodmultiplier) | float = 1 | ↑ grace period |
| [`BabyCuddleIntervalMultiplier`](#babycuddleintervalmultiplier) | float = 1 | ↑ time between cuddles |
| [`BabyCuddleLoseImprintQualitySpeedMultiplier`](#babycuddleloseimprintqualityspeedmultiplier) | float = 1 | ↑ imprint loss speed |
| [`BabyFoodConsumptionSpeedMultiplier`](#babyfoodconsumptionspeedmultiplier) | float = 1 | ↑ baby food use |
| [`BabyImprintAmountMultiplier`](#babyimprintamountmultiplier) | float = 1 | ↑ imprint per cuddle |
| [`BabyImprintingStatScaleMultiplier`](#babyimprintingstatscalemultiplier) | float = 1 | ↑ imprint stat bonus |
| [`BabyMatureSpeedMultiplier`](#babymaturespeedmultiplier) | float = 1 | ↑ maturation speed |
| [`EggHatchSpeedMultiplier`](#egghatchspeedmultiplier) | float = 1 | ↑ hatch speed |
| [`ImprintLimit`](#imprintlimit) | float = -1 | ↑ imprint limit |
| [`LayEggIntervalMultiplier`](#layeggintervalmultiplier) | float = 1 | ↑ time between eggs |
| [`MatingIntervalMultiplier`](#matingintervalmultiplier) | float = 1 | ↑ wait between matings |
| [`MatingSpeedMultiplier`](#matingspeedmultiplier) | float = 1 | ↑ speed |
| [`MutagenLevelBoost`](#mutagenlevelboost) | int[12] = [0]=5, [1]=5, [7]=5, [8]=5; others 0 | ↑ levels per stat from Mutagen |
| [`MutagenLevelBoost_Bred`](#mutagenlevelboost_bred) | int[12] = [0]=1, [1]=1, [7]=1, [8]=1; others 0 | ↑ levels per stat from Mutagen (bred) |
| [`PoopIntervalMultiplier`](#poopintervalmultiplier) | float = 1 | ↑ time between poops |
| [`bPreventTekChemBenchBabies`](#bpreventtekchembenchbabies) (also GUS) | bool = False | Tek chem bench babies blocked |
| [`ServerGeneTraitSpawnRateMultiplier`](#servergenetraitspawnratemultiplier) | float = 1 | ↑ server gene trait spawn rate |

## Key details

### `AllowAnyoneBabyImprintCuddle`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Anyone baby imprint cuddle allowed
- False: Anyone baby imprint cuddle not allowed
- Note: When on, anyone may do imprint cuddles, not just the imprinter.

### `DisableGeneTraits`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Gene traits off
- False: Gene traits on
- Note: When on, wild creatures spawn without gene traits. Can also be toggled at runtime by an admin command.

### `DisableImprintDinoBuff`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Imprint dino buff off
- False: Imprint dino buff on
- Note: When on, the imprint damage bonus is not applied.

### `FreezeReaperPregnancy`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: freeze reaper pregnancy
- False: Off
- Note: Load not confirmed.

### `PreventMateBoost`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Mate boost blocked
- False: Mate boost allowed
- Note: When on, the mate-boost stack timer is skipped: no mate boost.

### `PreventTekChemBenchBabies`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Tek chem bench babies blocked
- False: Tek chem bench babies allowed
- Note: Tek chemistry bench: when on, its 'babyfy creature' option is refused.

### `BabyCuddleGracePeriodMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ grace period
- Raised: More time to cuddle before imprint is lost
- Lowered: Less time to cuddle

### `BabyCuddleIntervalMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ time between cuddles
- Raised: Longer gap between imprint cuddles
- Lowered: Cuddles come more often (lower with BabyMatureSpeedMultiplier)
- Note: Cuddle interval = random(min, max) of the species interval, each multiplied by this. Also changes imprint per cuddle (see BabyImprintAmountMultiplier).

### `BabyCuddleLoseImprintQualitySpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ imprint loss speed
- Raised: Imprint is lost faster after a missed cuddle
- Lowered: Imprint is lost slower

### `BabyFoodConsumptionSpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ baby food use
- Raised: Babies eat faster
- Lowered: Babies eat slower
- Note: Baby food drain multiplied by this.

### `BabyImprintAmountMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ imprint per cuddle
- Raised: More imprint % per cuddle
- Lowered: Less imprint % per cuddle
- Note: Imprint per cuddle = this ÷ the number of cuddles that fit into the baby's maturation, at most 100%. That number = species maturation time ÷ (species cuddle interval × BabyCuddleIntervalMultiplier × BabyMatureSpeedMultiplier), rounded: raising either gives fewer cuddles, each worth more.

### `BabyImprintingStatScaleMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ imprint stat bonus
- Raised: Bigger stat bonus from imprinting
- Lowered: Smaller imprint bonus

### `BabyMatureSpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ maturation speed
- Raised: Babies grow up faster
- Lowered: Babies grow up slower
- Note: Maturation += dt x rate x this (capped at 1.0). Also changes imprint per cuddle (see BabyImprintAmountMultiplier).

### `EggHatchSpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ hatch speed
- Raised: Eggs hatch faster
- Lowered: Eggs hatch slower
- Note: Incubation += dt x rate x this.

### `ImprintLimit`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = -1
- Confirmed: ✔ lim
- Raising changes: ↑ imprint limit
- Raised: Higher limit
- Lowered: Lower limit

### `LayEggIntervalMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ time between eggs
- Raised: Eggs laid less often
- Lowered: Eggs laid more often

### `MatingIntervalMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ wait between matings
- Raised: Longer wait between matings
- Lowered: Mating available sooner
- Note: Next mating time = now + interval x this.

### `MatingSpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ speed
- Raised: Faster
- Lowered: Slower

### `MutagenLevelBoost`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int[12] = [0]=5, [1]=5, [7]=5, [8]=5; others 0
- Confirmed: ✔
- Raising changes: ↑ levels per stat from Mutagen
- Raised: More levels added per stat
- Lowered: Fewer
- Note: Levels added per stat (index) by Mutagen on non-bred creatures.

### `MutagenLevelBoost_Bred`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int[12] = [0]=1, [1]=1, [7]=1, [8]=1; others 0
- Confirmed: ✔
- Raising changes: ↑ levels per stat from Mutagen (bred)
- Raised: More levels added per stat
- Lowered: Fewer
- Note: Levels added per stat (index) by Mutagen on bred creatures.

### `PoopIntervalMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ time between poops
- Raised: Poops less often
- Lowered: Poops more often
- Note: Timer += dt / this; the next interval is also multiplied by this.

### `bPreventTekChemBenchBabies`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Tek chem bench babies blocked
- False: Tek chem bench babies allowed
- Note: Tek chemistry bench: when on, its 'babyfy creature' option is refused.

### `ServerGeneTraitSpawnRateMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ server gene trait spawn rate
- Raised: More / higher
- Lowered: Less / lower
- Note: Number of gene traits rolled x this.
