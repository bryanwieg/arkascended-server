# Breeding & imprinting

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AllowAnyoneBabyImprintCuddle` [†](#note-gus-allowanyonebabyimprintcuddle) | ✔ | bool = False |  | switch | Anyone baby imprint cuddle allowed | Anyone baby imprint cuddle not allowed |
| `DisableGeneTraits` [†](#note-gus-disablegenetraits) | ✔ | bool = False |  | switch | Gene traits off | Gene traits on |
| `DisableImprintDinoBuff` [†](#note-gus-disableimprintdinobuff) | ✔ | bool = False |  | switch | Imprint dino buff off | Imprint dino buff on |
| `FreezeReaperPregnancy` [†](#note-gus-freezereaperpregnancy) | ✗ | bool = False |  | switch | On: freeze reaper pregnancy | Off |
| `PreventMateBoost` [†](#note-gus-preventmateboost) | ✔ | bool = False |  | switch | Mate boost blocked | Mate boost allowed |
| `PreventTekChemBenchBabies` [†](#note-gus-preventtekchembenchbabies) | ✔ | bool = False |  | switch | Tek chem bench babies blocked | Tek chem bench babies allowed |

Notes:

- <a id="note-gus-allowanyonebabyimprintcuddle"></a>`AllowAnyoneBabyImprintCuddle`: When on, anyone may do imprint cuddles, not just the imprinter.
- <a id="note-gus-disablegenetraits"></a>`DisableGeneTraits`: When on, wild creatures spawn without gene traits. Can also be toggled at runtime by an admin command.
- <a id="note-gus-disableimprintdinobuff"></a>`DisableImprintDinoBuff`: When on, the imprint damage bonus is not applied.
- <a id="note-gus-freezereaperpregnancy"></a>`FreezeReaperPregnancy`: Load not confirmed.
- <a id="note-gus-preventmateboost"></a>`PreventMateBoost`: When on, the mate-boost stack timer is skipped: no mate boost.
- <a id="note-gus-preventtekchembenchbabies"></a>`PreventTekChemBenchBabies`: Tek chemistry bench: when on, its 'babyfy creature' option is refused.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `BabyCuddleGracePeriodMultiplier` | ✔ × | float = 1 | ↑ grace period | More time to cuddle before imprint is lost | Less time to cuddle |
| `BabyCuddleIntervalMultiplier` [†](#note-game-babycuddleintervalmultiplier) | ✔ | float = 1 | ↑ time between cuddles | Longer gap between imprint cuddles | Cuddles come more often (lower with BabyMatureSpeedMultiplier) |
| `BabyCuddleLoseImprintQualitySpeedMultiplier` | ✔ × | float = 1 | ↑ imprint loss speed | Imprint is lost faster after a missed cuddle | Imprint is lost slower |
| `BabyFoodConsumptionSpeedMultiplier` [†](#note-game-babyfoodconsumptionspeedmultiplier) | ✔ | float = 1 | ↑ baby food use | Babies eat faster | Babies eat slower |
| `BabyImprintAmountMultiplier` [†](#note-game-babyimprintamountmultiplier) | ✔ | float = 1 | ↑ imprint per cuddle | More imprint % per cuddle | Less imprint % per cuddle |
| `BabyImprintingStatScaleMultiplier` | ✔ × | float = 1 | ↑ imprint stat bonus | Bigger stat bonus from imprinting | Smaller imprint bonus |
| `BabyMatureSpeedMultiplier` [†](#note-game-babymaturespeedmultiplier) | ✔ | float = 1 | ↑ maturation speed | Babies grow up faster | Babies grow up slower |
| `EggHatchSpeedMultiplier` [†](#note-game-egghatchspeedmultiplier) | ✔ | float = 1 | ↑ hatch speed | Eggs hatch faster | Eggs hatch slower |
| `ImprintLimit` | ✔ lim | float = -1 | ↑ imprint limit | Higher limit | Lower limit |
| `LayEggIntervalMultiplier` | ✔ × | float = 1 | ↑ time between eggs | Eggs laid less often | Eggs laid more often |
| `MatingIntervalMultiplier` [†](#note-game-matingintervalmultiplier) | ✔ | float = 1 | ↑ wait between matings | Longer wait between matings | Mating available sooner |
| `MatingSpeedMultiplier` | ✔ × | float = 1 | ↑ speed | Faster | Slower |
| `MutagenLevelBoost` [†](#note-game-mutagenlevelboost) | ✔ | int[12] = [0]=5, [1]=5, [7]=5, [8]=5; others 0 | ↑ levels per stat from Mutagen | More levels added per stat | Fewer |
| `MutagenLevelBoost_Bred` [†](#note-game-mutagenlevelboost_bred) | ✔ | int[12] = [0]=1, [1]=1, [7]=1, [8]=1; others 0 | ↑ levels per stat from Mutagen (bred) | More levels added per stat | Fewer |
| `PoopIntervalMultiplier` [†](#note-game-poopintervalmultiplier) | ✔ | float = 1 | ↑ time between poops | Poops less often | Poops more often |
| `bPreventTekChemBenchBabies` (also GUS) [†](#note-game-bpreventtekchembenchbabies) | ✔ | bool = False | switch | Tek chem bench babies blocked | Tek chem bench babies allowed |
| `ServerGeneTraitSpawnRateMultiplier` [†](#note-game-servergenetraitspawnratemultiplier) | ✔ | float = 1 | ↑ server gene trait spawn rate | More / higher | Less / lower |

Notes:

- <a id="note-game-babycuddleintervalmultiplier"></a>`BabyCuddleIntervalMultiplier`: Cuddle interval = random(min, max) of the species interval, each multiplied by this. Also changes imprint per cuddle (see BabyImprintAmountMultiplier).
- <a id="note-game-babyfoodconsumptionspeedmultiplier"></a>`BabyFoodConsumptionSpeedMultiplier`: Baby food drain multiplied by this.
- <a id="note-game-babyimprintamountmultiplier"></a>`BabyImprintAmountMultiplier`: Imprint per cuddle = this ÷ the number of cuddles that fit into the baby's maturation, at most 100%. That number = species maturation time ÷ (species cuddle interval × BabyCuddleIntervalMultiplier × BabyMatureSpeedMultiplier), rounded: raising either gives fewer cuddles, each worth more.
- <a id="note-game-babymaturespeedmultiplier"></a>`BabyMatureSpeedMultiplier`: Maturation += dt x rate x this (capped at 1.0). Also changes imprint per cuddle (see BabyImprintAmountMultiplier).
- <a id="note-game-egghatchspeedmultiplier"></a>`EggHatchSpeedMultiplier`: Incubation += dt x rate x this.
- <a id="note-game-matingintervalmultiplier"></a>`MatingIntervalMultiplier`: Next mating time = now + interval x this.
- <a id="note-game-mutagenlevelboost"></a>`MutagenLevelBoost`: Levels added per stat (index) by Mutagen on non-bred creatures.
- <a id="note-game-mutagenlevelboost_bred"></a>`MutagenLevelBoost_Bred`: Levels added per stat (index) by Mutagen on bred creatures.
- <a id="note-game-poopintervalmultiplier"></a>`PoopIntervalMultiplier`: Timer += dt / this; the next interval is also multiplied by this.
- <a id="note-game-bpreventtekchembenchbabies"></a>`bPreventTekChemBenchBabies`: Tek chemistry bench: when on, its 'babyfy creature' option is refused.
- <a id="note-game-servergenetraitspawnratemultiplier"></a>`ServerGeneTraitSpawnRateMultiplier`: Number of gene traits rolled x this.
