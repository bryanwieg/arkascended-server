# XP & levels

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `DifficultyOffset` † | ✔ | float = 0 |  | ↑ wild levels | Higher wild levels (toward the map maximum) | Lower wild levels; 0 = difficulty 1.0 |
| `OverrideOfficialDifficulty` † | ✔ | float = 0 |  | ↑ wild levels | Higher max wild level (30 × value) | Lower; 0 = use DifficultyOffset |
| `XPMultiplier` † | ✔ | float = 1 |  | ↑ XP gained | More XP from everything | Less XP |

Notes:

- `DifficultyOffset`: Difficulty = lerp(map min, map max difficulty, this); 0 = difficulty 1.0. Ignored when OverrideOfficialDifficulty > 0.
- `OverrideOfficialDifficulty`: If > 0, replaces the difficulty value outright (max wild level = 30 x difficulty); 0 = use DifficultyOffset.
- `XPMultiplier`: Multiplies with the Game.ini multiplier for the XP type: Generic, Harvest, Craft, Special or ExplorerNote XPMultiplier, or for kills KillXPMultiplier × the kill-type multiplier.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowFlyerSpeedLeveling` † | ✔ | bool = False | switch | Flyer speed leveling allowed | Flyer speed leveling not allowed |
| `bAllowSpeedLeveling` † | ✔ | bool = False | switch | Speed leveling allowed | Speed leveling not allowed |
| `bAllowUnlimitedRespecs` † | ✔ | bool = False | switch | Unlimited respecs allowed | Unlimited respecs not allowed |
| `AlphaKillXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `bAutoUnlockAllEngrams` | ✗ | bool = False | switch | On: auto unlock all engrams | Off |
| `BossKillXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `CaveKillXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `CraftXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `EngramEntryAutoUnlocks` |  | list of [`EngramEntryAutoUnlock`](list-settings.md#engramentryautounlocks) = (empty) |  |  |  |
| `ExplorerNoteXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `GenericXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `HarvestXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `KillXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `LevelExperienceRampOverrides` |  | list of [`LevelExperienceRamp`](list-settings.md#levelexperiencerampoverrides) = (empty) |  |  |  |
| `MaxDifficulty` † | ✔ | bool = False | switch | Difficulty forced to 5.0 (levels up to 150) | Normal difficulty rules |
| `bOnlyAllowSpecifiedEngrams` | ✗ | bool = False | switch | Only allow specified engrams | Not restricted |
| `OverrideEngramEntries` |  | list of [`EngramEntryOverride`](list-settings.md#overrideengramentries-overridenamedengramentries) = (empty) |  |  |  |
| `OverrideMaxExperiencePointsDino` | ✗ | int = 0 | ↑ creature XP cap | Tames can earn more total XP | Lower cap; 0 = game default |
| `OverrideMaxExperiencePointsPlayer` | ✗ | int = 0 | ↑ player XP cap | Players can earn more total XP (higher max level reachable) | Lower XP cap; 0 = game default |
| `OverrideNamedEngramEntries` |  | list of [`EngramEntryOverride`](list-settings.md#overrideengramentries-overridenamedengramentries) = (empty) |  |  |  |
| `OverridePlayerLevelEngramPoints` |  | list of numbers = (empty): One number per line, one line per level from level 1: `OverridePlayerLevelEngramPoints=5` on the first line gives 5 engram points for level 1, the next line sets level 2, and so on. |  |  |  |
| `PerLevelStatsMultiplier_DinoTamed` † | ✔ | float[12] = [0]=0.2, [8]=0.17; others 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PerLevelStatsMultiplier_DinoTamed_Add` † | ✔ | float[12] = [0]=0.14, [8]=0.14; others 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PerLevelStatsMultiplier_DinoTamed_Affinity` † | ✔ | float[12] = [0]=0.44, [8]=0.44; others 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PerLevelStatsMultiplier_DinoWild` † | ✔ | float[12] = all 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PerLevelStatsMultiplier_Player` † | ✔ | float[12] = all 0 | ↑ stat gain per level | More stat per level point | Less stat per level point; 0 = 1.0 |
| `PlayerBaseStatMultipliers` † | ✔ | float[12] = all 0 | ↑ base stat | Higher base value for that stat (index = stat); 0 = unchanged | Lower base value |
| `SpecialXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `TamedKillXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `UnclaimedKillXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |
| `bUseDinoLevelUpAnimations` † | ✔ | bool = True | switch | Use dino level up animations | Don't use dino level up animations |
| `bUseSingleplayerSettings` † | ✔ | bool = False | switch | Single-player balance (tamed level-ups scaled up) | Normal balance |
| `WildKillXPMultiplier` † | ✔ | float = 1 | ↑ XP gained | More XP | Less XP |

Notes:

- `bAllowFlyerSpeedLeveling`: A flyer's 'can level speed' flag is set only when this is on.
- `bAllowSpeedLeveling`: Guards levelling the movement-speed stat (index 9); off = speed cannot be levelled (players).
- `bAllowUnlimitedRespecs`: When off, each respec records a real-time timestamp (respec cooldown); on = no cooldown.
- `AlphaKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- `BossKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- `CaveKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- `CraftXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- `ExplorerNoteXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- `GenericXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- `HarvestXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- `KillXPMultiplier`: XP = base × this × the kill-type multiplier (Wild, Tamed, Alpha, Boss, Cave or Unclaimed KillXPMultiplier) × XPMultiplier (GameUserSettings.ini).
- `MaxDifficulty`: When on, the difficulty value is forced to 5.0 (wild levels up to 150).
- `PerLevelStatsMultiplier_DinoTamed`: Per-stat level-up multiplier; 0 is treated as 1.0.
- `PerLevelStatsMultiplier_DinoTamed_Add`: Per-stat level-up multiplier; 0 is treated as 1.0.
- `PerLevelStatsMultiplier_DinoTamed_Affinity`: Per-stat level-up multiplier; 0 is treated as 1.0.
- `PerLevelStatsMultiplier_DinoWild`: Per-stat level-up multiplier; 0 is treated as 1.0.
- `PerLevelStatsMultiplier_Player`: Per-stat level-up multiplier; 0 is treated as 1.0.
- `PlayerBaseStatMultipliers`: Per stat: if > 0, the player's base stat value is multiplied by this.
- `SpecialXPMultiplier`: XP = base × this × XPMultiplier (GameUserSettings.ini).
- `TamedKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- `UnclaimedKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
- `bUseDinoLevelUpAnimations`: When on, creatures play the level-up animation.
- `bUseSingleplayerSettings`: Single-player balance; also scales the tamed per-level defaults (×2.125 health, ×2.35 melee damage, ×3.57 for the _Add values, ×2.27 for the _Affinity values).
- `WildKillXPMultiplier`: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
