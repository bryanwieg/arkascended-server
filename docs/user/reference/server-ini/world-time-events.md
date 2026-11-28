# World, time & events

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `DayCycleSpeedScale` † | ✔ | float = 1 |  | ↑ day/night cycle speed | Days pass faster | Days pass slower |
| `DayTimeSpeedScale` † | ✔ | float = 1 |  | ↑ daytime speed | Daytime passes faster (shorter days) | Longer days |
| `DisableWeatherFog` | ✗ | bool = False |  | switch | Weather fog off | Weather fog on |
| `ElementalIslandShutdownFrequencyMultiplier` | ✗ | float = 1 | yes | ↑ elemental island shutdown frequency | More / stronger | Less / weaker |
| `ExtinctionEventTimeInterval` † | ✔ ÷ | float = 0 |  | ↑ extinction event time interval | Longer | Shorter |
| `NightTimeSpeedScale` † | ✔ | float = 1 |  | ↑ night speed | Night passes faster (shorter nights) | Longer nights |
| `OverrideStartTime` † | ✔ | bool = False |  | switch | Server starts at StartTimeHour | Map default start time |
| `StartTimeHour` † | ✔ | int = -1 | yes | ↑ starting hour | Server starts later in the day (with OverrideStartTime) | Earlier |

Notes:

- `DayCycleSpeedScale`: Time speed = the map's own day-cycle factor × this × the day or night factor.
- `DayTimeSpeedScale`: Daytime speed = map's DayTimeSpeedScale × this (× DayCycleSpeedScale). Maps such as The Center set their own factor.
- `ExtinctionEventTimeInterval`: Managed by the game together with NextExtinctionEventUTC; don't set by hand.
- `NightTimeSpeedScale`: Night speed = map's NightTimeSpeedScale × this (× DayCycleSpeedScale). Maps such as Scorched Earth set their own factor.
- `OverrideStartTime`: When on, StartTimeHour is used as the starting hour; when off it is ignored.
- `StartTimeHour`: Only applies when OverrideStartTime is on; otherwise the map's start time is used.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bDisableWorldBuffs` | ✗ | bool = False | switch | World buffs off | World buffs on |
| `bEnableWorldBuffScaling` † | ✔ | bool = False | switch | World buff scaling on | World buff scaling off |
| `ExtinctionEventTimeInterval` (also GUS) † | ✔ ÷ | float = 0 | ↑ extinction event time interval | Longer | Shorter |
| `NextExtinctionEventUTC` † | ✗ | int = 0 | timestamp | Next Extinction event time (UTC, set by the game) | — |
| `ValgueroMemorialEntries` |  | string = — |  |  |  |
| `WorldBuffScalingEfficacy` † | ✔ | float = 0 | ↑ world buff strength | World buffs scale more strongly | Weaker |

Notes:

- `bEnableWorldBuffScaling`: When on, world buff scaling (WorldBuffScalingEfficacy) is applied. On supply crates, off means the world buff value is added unscaled (see SupplyCrateLootQualityMultiplier).
- `ExtinctionEventTimeInterval`: Managed by the game together with NextExtinctionEventUTC; don't set by hand.
- `NextExtinctionEventUTC`: Don't set by hand: a time in the past starts an extinction event at once and shuts the server down.
- `WorldBuffScalingEfficacy`: Used when bEnableWorldBuffScaling is on: supply crate quality × (1 + buff × this) for active world buffs that apply to the crate.
