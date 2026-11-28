# World, time & events

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`DayCycleSpeedScale`](#daycyclespeedscale) | float = 1 | ↑ day/night cycle speed |
| [`DayTimeSpeedScale`](#daytimespeedscale) | float = 1 | ↑ daytime speed |
| [`DisableWeatherFog`](#disableweatherfog) | bool = False | Weather fog off |
| [`ElementalIslandShutdownFrequencyMultiplier`](#elementalislandshutdownfrequencymultiplier) | float = 1 | ↑ elemental island shutdown frequency |
| [`ExtinctionEventTimeInterval`](#extinctioneventtimeinterval) | float = 0 | ↑ extinction event time interval |
| [`NightTimeSpeedScale`](#nighttimespeedscale) | float = 1 | ↑ night speed |
| [`OverrideStartTime`](#overridestarttime) | bool = False | Server starts at StartTimeHour |
| [`StartTimeHour`](#starttimehour) | int = -1 | ↑ starting hour |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bDisableWorldBuffs`](#bdisableworldbuffs) | bool = False | World buffs off |
| [`bEnableWorldBuffScaling`](#benableworldbuffscaling) | bool = False | World buff scaling on |
| [`ExtinctionEventTimeInterval`](#extinctioneventtimeinterval-gameini) (also GUS) | float = 0 | ↑ extinction event time interval |
| [`NextExtinctionEventUTC`](#nextextinctioneventutc) | int = 0 | timestamp |
| [`ValgueroMemorialEntries`](#valgueromemorialentries) | string = — |  |
| [`WorldBuffScalingEfficacy`](#worldbuffscalingefficacy) | float = 0 | ↑ world buff strength |

## Key details

### `DayCycleSpeedScale`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ day/night cycle speed
- Raised: Days pass faster
- Lowered: Days pass slower
- Note: Time speed = the map's own day-cycle factor × this × the day or night factor.

### `DayTimeSpeedScale`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ daytime speed
- Raised: Daytime passes faster (shorter days)
- Lowered: Longer days
- Note: Daytime speed = map's DayTimeSpeedScale × this (× DayCycleSpeedScale). Maps such as The Center set their own factor.

### `DisableWeatherFog`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Weather fog off
- False: Weather fog on

### `ElementalIslandShutdownFrequencyMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1 (written by ARK)
- Confirmed: ✗
- Raising changes: ↑ elemental island shutdown frequency
- Raised: More / stronger
- Lowered: Less / weaker

### `ExtinctionEventTimeInterval`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔ ÷
- Raising changes: ↑ extinction event time interval
- Raised: Longer
- Lowered: Shorter
- Note: Managed by the game together with NextExtinctionEventUTC; don't set by hand.

### `NightTimeSpeedScale`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ night speed
- Raised: Night passes faster (shorter nights)
- Lowered: Longer nights
- Note: Night speed = map's NightTimeSpeedScale × this (× DayCycleSpeedScale). Maps such as Scorched Earth set their own factor.

### `OverrideStartTime`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Server starts at StartTimeHour
- False: Map default start time
- Note: When on, StartTimeHour is used as the starting hour; when off it is ignored.

### `StartTimeHour`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = -1 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ starting hour
- Raised: Server starts later in the day (with OverrideStartTime)
- Lowered: Earlier
- Note: Only applies when OverrideStartTime is on; otherwise the map's start time is used.

### `bDisableWorldBuffs`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: World buffs off
- False: World buffs on

### `bEnableWorldBuffScaling`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: World buff scaling on
- False: World buff scaling off
- Note: When on, world buff scaling (WorldBuffScalingEfficacy) is applied. On supply crates, off means the world buff value is added unscaled (see SupplyCrateLootQualityMultiplier).

### `ExtinctionEventTimeInterval` (Game.ini)

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: float = 0
- Confirmed: ✔ ÷
- Raising changes: ↑ extinction event time interval
- Raised: Longer
- Lowered: Shorter
- Note: Managed by the game together with NextExtinctionEventUTC; don't set by hand.

### `NextExtinctionEventUTC`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✗
- Raising changes: timestamp
- Raised: Next Extinction event time (UTC, set by the game)
- Lowered: —
- Note: Don't set by hand: a time in the past starts an extinction event at once and shuts the server down.

### `ValgueroMemorialEntries`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: string = —

### `WorldBuffScalingEfficacy`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ world buff strength
- Raised: World buffs scale more strongly
- Lowered: Weaker
- Note: Used when bEnableWorldBuffScaling is on: supply crate quality × (1 + buff × this) for active world buffs that apply to the crate.
