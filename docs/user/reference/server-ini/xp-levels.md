# XP & levels

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `DifficultyOffset` [†](#note-gus-difficultyoffset) | ✔ | float = 0 |  | ↑ wild levels | Higher wild levels (toward the map maximum) | Lower wild levels; 0 = difficulty 1.0 |
| `OverrideOfficialDifficulty` [†](#note-gus-overrideofficialdifficulty) | ✔ | float = 0 |  | ↑ wild levels | Higher max wild level (30 × value) | Lower; 0 = use DifficultyOffset |
| `XPMultiplier` [†](#note-gus-xpmultiplier) | ✔ | float = 1 |  | ↑ XP gained | More XP from everything | Less XP |

Notes:

- <a id="note-gus-difficultyoffset"></a>`DifficultyOffset`: Difficulty = lerp(map min, map max difficulty, this); 0 = difficulty 1.0. Ignored when OverrideOfficialDifficulty > 0.
- <a id="note-gus-overrideofficialdifficulty"></a>`OverrideOfficialDifficulty`: If > 0, replaces the difficulty value outright (max wild level = 30 x difficulty); 0 = use DifficultyOffset.
- <a id="note-gus-xpmultiplier"></a>`XPMultiplier`: Multiplies with the Game.ini multiplier for the XP type: Generic, Harvest, Craft, Special or ExplorerNote XPMultiplier, or for kills KillXPMultiplier × the kill-type multiplier.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowFlyerSpeedLeveling` [†](#note-game-ballowflyerspeedleveling) | ✔ | bool = False | switch | Flyer speed leveling allowed | Flyer speed leveling not allowed |
| `bAllowSpeedLeveling` [†](#note-game-ballowspeedleveling) | ✔ | bool = False | switch | Speed leveling allowed | Speed leveling not allowed |
| `bAllowUnlimitedRespecs` [†](#note-game-ballowunlimitedrespecs) | ✔ | bool = False | switch | Unlimited respecs allowed | Unlimited respecs not allowed |
| `AlphaKillXPMultiplier` [†](#note-game-alphakillxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `bAutoUnlockAllEngrams` | ✗ | bool = False | switch | On: auto unlock all engrams | Off |
| `BossKillXPMultiplier` [†](#note-game-bosskillxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `CaveKillXPMultiplier` [†](#note-game-cavekillxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `CraftXPMultiplier` [†](#note-game-craftxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `EngramEntryAutoUnlocks` |  | list of [`EngramEntryAutoUnlock`](list-settings.md#engramentryautounlocks) = (empty) |  |  |  |
| `ExplorerNoteXPMultiplier` [†](#note-game-explorernotexpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `GenericXPMultiplier` [†](#note-game-genericxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `HarvestXPMultiplier` [†](#note-game-harvestxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `KillXPMultiplier` [†](#note-game-killxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `LevelExperienceRampOverrides` |  | list of [`LevelExperienceRamp`](list-settings.md#levelexperiencerampoverrides) = (empty) |  |  |  |
| `MaxDifficulty` [†](#note-game-maxdifficulty) | ✔ | bool = False | switch | Difficulty forced to 5.0 (levels up to 150) | Normal difficulty rules |
| `bOnlyAllowSpecifiedEngrams` | ✗ | bool = False | switch | Only allow specified engrams | Not restricted |
| `OverrideEngramEntries` |  | list of [`EngramEntryOverride`](list-settings.md#overrideengramentries-overridenamedengramentries) = (empty) |  |  |  |
| `OverrideMaxExperiencePointsDino` | ✗ | int = 0 | ↑ creature XP cap | Tames can earn more total XP | Lower cap; 0 = game default |
| `OverrideMaxExperiencePointsPlayer` | ✗ | int = 0 | ↑ player XP cap | Players can earn more total XP (higher max level reachable) | Lower XP cap; 0 = game default |
| `OverrideNamedEngramEntries` |  | list of [`EngramEntryOverride`](list-settings.md#overrideengramentries-overridenamedengramentries) = (empty) |  |  |  |
| `OverridePlayerLevelEngramPoints` |  | list of numbers = (empty): One number per line, one line per level from level 1: `OverridePlayerLevelEngramPoints=5` on the first line gives 5 engram points for level 1, the next line sets level 2, and so on. |  |  |  |
| `PerLevelStatsMultiplier_DinoTamed` [†](#note-game-perlevelstatsmultiplier_dinotamed) | ✔ | float[12] = [0]=0.2, [8]=0.17; others 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PerLevelStatsMultiplier_DinoTamed_Add` [†](#note-game-perlevelstatsmultiplier_dinotamed_add) | ✔ | float[12] = [0]=0.14, [8]=0.14; others 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PerLevelStatsMultiplier_DinoTamed_Affinity` [†](#note-game-perlevelstatsmultiplier_dinotamed_affinity) | ✔ | float[12] = [0]=0.44, [8]=0.44; others 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PerLevelStatsMultiplier_DinoWild` [†](#note-game-perlevelstatsmultiplier_dinowild) | ✔ | float[12] = all 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PerLevelStatsMultiplier_Player` [†](#note-game-perlevelstatsmultiplier_player) | ✔ | float[12] = all 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PlayerBaseStatMultipliers` [†](#note-game-playerbasestatmultipliers) | ✔ | float[12] = all 0 | ↑ base stat | Higher base value for that stat (index = stat); 0 = unchanged | Lower base value |
| `SpecialXPMultiplier` [†](#note-game-specialxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `TamedKillXPMultiplier` [†](#note-game-tamedkillxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `UnclaimedKillXPMultiplier` [†](#note-game-unclaimedkillxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `bUseDinoLevelUpAnimations` [†](#note-game-busedinolevelupanimations) | ✔ | bool = True | switch | Use dino level up animations | Don't use dino level up animations |
| `bUseSingleplayerSettings` [†](#note-game-busesingleplayersettings) | ✔ | bool = False | switch | Single-player balance (tamed level-ups scaled up) | Normal balance |
| `WildKillXPMultiplier` [†](#note-game-wildkillxpmultiplier) | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |

Notes:

- <a id="note-game-ballowflyerspeedleveling"></a>`bAllowFlyerSpeedLeveling`: A flyer's 'can level speed' flag is set only when this is on.
- <a id="note-game-ballowspeedleveling"></a>`bAllowSpeedLeveling`: Guards levelling the movement-speed stat (index 9); off = speed cannot be levelled (players).
- <a id="note-game-ballowunlimitedrespecs"></a>`bAllowUnlimitedRespecs`: When off, each respec records a real-time timestamp (respec cooldown); on = no cooldown.
- <a id="note-game-alphakillxpmultiplier"></a>`AlphaKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-bosskillxpmultiplier"></a>`BossKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-cavekillxpmultiplier"></a>`CaveKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-craftxpmultiplier"></a>`CraftXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-explorernotexpmultiplier"></a>`ExplorerNoteXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-genericxpmultiplier"></a>`GenericXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-harvestxpmultiplier"></a>`HarvestXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-killxpmultiplier"></a>`KillXPMultiplier`: XP = base × this × the kill-type multiplier (Wild, Tamed, Alpha, Boss, Cave or Unclaimed KillXPMultiplier) × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-maxdifficulty"></a>`MaxDifficulty`: When on, the difficulty value is forced to 5.0 (wild levels up to 150).
- <a id="note-game-perlevelstatsmultiplier_dinotamed"></a>`PerLevelStatsMultiplier_DinoTamed`: Per-stat level-up multiplier; 0 is treated as 1.0.
- <a id="note-game-perlevelstatsmultiplier_dinotamed_add"></a>`PerLevelStatsMultiplier_DinoTamed_Add`: Per-stat level-up multiplier; 0 is treated as 1.0.
- <a id="note-game-perlevelstatsmultiplier_dinotamed_affinity"></a>`PerLevelStatsMultiplier_DinoTamed_Affinity`: Per-stat level-up multiplier; 0 is treated as 1.0.
- <a id="note-game-perlevelstatsmultiplier_dinowild"></a>`PerLevelStatsMultiplier_DinoWild`: Per-stat level-up multiplier; 0 is treated as 1.0.
- <a id="note-game-perlevelstatsmultiplier_player"></a>`PerLevelStatsMultiplier_Player`: Per-stat level-up multiplier; 0 is treated as 1.0.
- <a id="note-game-playerbasestatmultipliers"></a>`PlayerBaseStatMultipliers`: Per stat: if > 0, the player's base stat value is multiplied by this.
- <a id="note-game-specialxpmultiplier"></a>`SpecialXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-tamedkillxpmultiplier"></a>`TamedKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-unclaimedkillxpmultiplier"></a>`UnclaimedKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- <a id="note-game-busedinolevelupanimations"></a>`bUseDinoLevelUpAnimations`: When on, creatures play the level-up animation.
- <a id="note-game-busesingleplayersettings"></a>`bUseSingleplayerSettings`: Single-player balance; also scales the tamed per-level defaults (×2.125 health, ×2.35 melee damage, ×3.57 for the _Add values, ×2.27 for the _Affinity values).
- <a id="note-game-wildkillxpmultiplier"></a>`WildKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
