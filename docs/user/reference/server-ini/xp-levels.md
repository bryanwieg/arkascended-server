# XP & levels

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`DifficultyOffset`](#difficultyoffset) | float = 0 | ↑ wild levels |
| [`OverrideOfficialDifficulty`](#overrideofficialdifficulty) | float = 0 | ↑ wild levels |
| [`XPMultiplier`](#xpmultiplier) | float = 1 | ↑ XP gained |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bAllowFlyerSpeedLeveling`](#ballowflyerspeedleveling) | bool = False | Flyer speed leveling allowed |
| [`bAllowSpeedLeveling`](#ballowspeedleveling) | bool = False | Speed leveling allowed |
| [`bAllowUnlimitedRespecs`](#ballowunlimitedrespecs) | bool = False | Unlimited respecs allowed |
| [`AlphaKillXPMultiplier`](#alphakillxpmultiplier) | float = 1 | ↑ XP gained |
| [`bAutoUnlockAllEngrams`](#bautounlockallengrams) | bool = False | On: auto unlock all engrams |
| [`BossKillXPMultiplier`](#bosskillxpmultiplier) | float = 1 | ↑ XP gained |
| [`CaveKillXPMultiplier`](#cavekillxpmultiplier) | float = 1 | ↑ XP gained |
| [`CraftXPMultiplier`](#craftxpmultiplier) | float = 1 | ↑ XP gained |
| [`EngramEntryAutoUnlocks`](#engramentryautounlocks) | list of [`EngramEntryAutoUnlock`](list-settings.md#engramentryautounlocks) = (empty) |  |
| [`ExplorerNoteXPMultiplier`](#explorernotexpmultiplier) | float = 1 | ↑ XP gained |
| [`GenericXPMultiplier`](#genericxpmultiplier) | float = 1 | ↑ XP gained |
| [`HarvestXPMultiplier`](#harvestxpmultiplier) | float = 1 | ↑ XP gained |
| [`KillXPMultiplier`](#killxpmultiplier) | float = 1 | ↑ XP gained |
| [`LevelExperienceRampOverrides`](#levelexperiencerampoverrides) | list of [`LevelExperienceRamp`](list-settings.md#levelexperiencerampoverrides) = (empty) |  |
| [`MaxDifficulty`](#maxdifficulty) | bool = False | Difficulty forced to 5.0 (levels up to 150) |
| [`bOnlyAllowSpecifiedEngrams`](#bonlyallowspecifiedengrams) | bool = False | Only allow specified engrams |
| [`OverrideEngramEntries`](#overrideengramentries) | list of [`EngramEntryOverride`](list-settings.md#overrideengramentries-overridenamedengramentries) = (empty) |  |
| [`OverrideMaxExperiencePointsDino`](#overridemaxexperiencepointsdino) | int = 0 | ↑ creature XP cap |
| [`OverrideMaxExperiencePointsPlayer`](#overridemaxexperiencepointsplayer) | int = 0 | ↑ player XP cap |
| [`OverrideNamedEngramEntries`](#overridenamedengramentries) | list of [`EngramEntryOverride`](list-settings.md#overrideengramentries-overridenamedengramentries) = (empty) |  |
| [`OverridePlayerLevelEngramPoints`](#overrideplayerlevelengrampoints) | list of numbers = (empty): One number per line, one line per level from level 1: `OverridePlayerLevelEngramPoints=5` on the first line gives 5 engram points for level 1, the next line sets level 2, and so on. |  |
| [`PerLevelStatsMultiplier_DinoTamed`](#perlevelstatsmultiplier_dinotamed) | float[12] = [0]=0.2, [8]=0.17; others 0 | ↑ stat gain per level |
| [`PerLevelStatsMultiplier_DinoTamed_Add`](#perlevelstatsmultiplier_dinotamed_add) | float[12] = [0]=0.14, [8]=0.14; others 0 | ↑ stat gain per level |
| [`PerLevelStatsMultiplier_DinoTamed_Affinity`](#perlevelstatsmultiplier_dinotamed_affinity) | float[12] = [0]=0.44, [8]=0.44; others 0 | ↑ stat gain per level |
| [`PerLevelStatsMultiplier_DinoWild`](#perlevelstatsmultiplier_dinowild) | float[12] = all 0 | ↑ stat gain per level |
| [`PerLevelStatsMultiplier_Player`](#perlevelstatsmultiplier_player) | float[12] = all 0 | ↑ stat gain per level |
| [`PlayerBaseStatMultipliers`](#playerbasestatmultipliers) | float[12] = all 0 | ↑ base stat |
| [`SpecialXPMultiplier`](#specialxpmultiplier) | float = 1 | ↑ XP gained |
| [`TamedKillXPMultiplier`](#tamedkillxpmultiplier) | float = 1 | ↑ XP gained |
| [`UnclaimedKillXPMultiplier`](#unclaimedkillxpmultiplier) | float = 1 | ↑ XP gained |
| [`bUseDinoLevelUpAnimations`](#busedinolevelupanimations) | bool = True | Use dino level up animations |
| [`bUseSingleplayerSettings`](#busesingleplayersettings) | bool = False | Single-player balance (tamed level-ups scaled up) |
| [`WildKillXPMultiplier`](#wildkillxpmultiplier) | float = 1 | ↑ XP gained |

## Key details

### `DifficultyOffset`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ wild levels
- Raised: Higher wild levels (toward the map maximum)
- Lowered: Lower wild levels; 0 = difficulty 1.0
- Note: Difficulty = lerp(map min, map max difficulty, this); 0 = difficulty 1.0. Ignored when OverrideOfficialDifficulty > 0.

### `OverrideOfficialDifficulty`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ wild levels
- Raised: Higher max wild level (30 × value)
- Lowered: Lower; 0 = use DifficultyOffset
- Note: If > 0, replaces the difficulty value outright (max wild level = 30 x difficulty); 0 = use DifficultyOffset.

### `XPMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP from everything
- Lowered: Less XP
- Note: Multiplies with the Game.ini multiplier for the XP type: Generic, Harvest, Craft, Special or ExplorerNote XPMultiplier, or for kills KillXPMultiplier × the kill-type multiplier.

### `bAllowFlyerSpeedLeveling`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Flyer speed leveling allowed
- False: Flyer speed leveling not allowed
- Note: A flyer's 'can level speed' flag is set only when this is on.

### `bAllowSpeedLeveling`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Speed leveling allowed
- False: Speed leveling not allowed
- Note: Guards levelling the movement-speed stat (index 9); off = speed cannot be levelled (players).

### `bAllowUnlimitedRespecs`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Unlimited respecs allowed
- False: Unlimited respecs not allowed
- Note: When off, each respec records a real-time timestamp (respec cooldown); on = no cooldown.

### `AlphaKillXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).

### `bAutoUnlockAllEngrams`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: auto unlock all engrams
- False: Off

### `BossKillXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).

### `CaveKillXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).

### `CraftXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: XP = base × this × XPMultiplier (GameUserSettings.ini).

### `EngramEntryAutoUnlocks`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`EngramEntryAutoUnlock`](list-settings.md#engramentryautounlocks) = (empty)

### `ExplorerNoteXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: XP = base × this × XPMultiplier (GameUserSettings.ini).

### `GenericXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: XP = base × this × XPMultiplier (GameUserSettings.ini).

### `HarvestXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: XP = base × this × XPMultiplier (GameUserSettings.ini).

### `KillXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: XP = base × this × the kill-type multiplier (Wild, Tamed, Alpha, Boss, Cave or Unclaimed KillXPMultiplier) × XPMultiplier (GameUserSettings.ini).

### `LevelExperienceRampOverrides`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`LevelExperienceRamp`](list-settings.md#levelexperiencerampoverrides) = (empty)

### `MaxDifficulty`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Difficulty forced to 5.0 (levels up to 150)
- False: Normal difficulty rules
- Note: When on, the difficulty value is forced to 5.0 (wild levels up to 150).

### `bOnlyAllowSpecifiedEngrams`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Only allow specified engrams
- False: Not restricted

### `OverrideEngramEntries`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`EngramEntryOverride`](list-settings.md#overrideengramentries-overridenamedengramentries) = (empty)

### `OverrideMaxExperiencePointsDino`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✗
- Raising changes: ↑ creature XP cap
- Raised: Tames can earn more total XP
- Lowered: Lower cap; 0 = game default

### `OverrideMaxExperiencePointsPlayer`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✗
- Raising changes: ↑ player XP cap
- Raised: Players can earn more total XP (higher max level reachable)
- Lowered: Lower XP cap; 0 = game default

### `OverrideNamedEngramEntries`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`EngramEntryOverride`](list-settings.md#overrideengramentries-overridenamedengramentries) = (empty)

### `OverridePlayerLevelEngramPoints`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of numbers = (empty): One number per line, one line per level from level 1: `OverridePlayerLevelEngramPoints=5` on the first line gives 5 engram points for level 1, the next line sets level 2, and so on.

### `PerLevelStatsMultiplier_DinoTamed`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float[12] = [0]=0.2, [8]=0.17; others 0
- Confirmed: ✔
- Raising changes: ↑ stat gain per level
- Raised: More stat per level point
- Lowered: Less stat per level point; 0 = 1.0
- Note: Per-stat level-up multiplier; 0 is treated as 1.0.

### `PerLevelStatsMultiplier_DinoTamed_Add`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float[12] = [0]=0.14, [8]=0.14; others 0
- Confirmed: ✔
- Raising changes: ↑ stat gain per level
- Raised: More stat per level point
- Lowered: Less stat per level point; 0 = 1.0
- Note: Per-stat level-up multiplier; 0 is treated as 1.0.

### `PerLevelStatsMultiplier_DinoTamed_Affinity`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float[12] = [0]=0.44, [8]=0.44; others 0
- Confirmed: ✔
- Raising changes: ↑ stat gain per level
- Raised: More stat per level point
- Lowered: Less stat per level point; 0 = 1.0
- Note: Per-stat level-up multiplier; 0 is treated as 1.0.

### `PerLevelStatsMultiplier_DinoWild`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float[12] = all 0
- Confirmed: ✔
- Raising changes: ↑ stat gain per level
- Raised: More stat per level point
- Lowered: Less stat per level point; 0 = 1.0
- Note: Per-stat level-up multiplier; 0 is treated as 1.0.

### `PerLevelStatsMultiplier_Player`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float[12] = all 0
- Confirmed: ✔
- Raising changes: ↑ stat gain per level
- Raised: More stat per level point
- Lowered: Less stat per level point; 0 = 1.0
- Note: Per-stat level-up multiplier; 0 is treated as 1.0.

### `PlayerBaseStatMultipliers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float[12] = all 0
- Confirmed: ✔
- Raising changes: ↑ base stat
- Raised: Higher base value for that stat (index = stat); 0 = unchanged
- Lowered: Lower base value
- Note: Per stat: if > 0, the player's base stat value is multiplied by this.

### `SpecialXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: XP = base × this × XPMultiplier (GameUserSettings.ini).

### `TamedKillXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).

### `UnclaimedKillXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).

### `bUseDinoLevelUpAnimations`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Use dino level up animations
- False: Don't use dino level up animations
- Note: When on, creatures play the level-up animation.

### `bUseSingleplayerSettings`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Single-player balance (tamed level-ups scaled up)
- False: Normal balance
- Note: Single-player balance; also scales the tamed per-level defaults (×2.125 health, ×2.35 melee damage, ×3.57 for the _Add values, ×2.27 for the _Affinity values).

### `WildKillXPMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ XP gained
- Raised: More XP
- Lowered: Less XP
- Note: Selected by kill type: XP = base × this × KillXPMultiplier × XPMultiplier (GameUserSettings.ini).
