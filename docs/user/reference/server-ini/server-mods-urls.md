# Server, mods & URLs

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`ActiveEvent`](#activeevent) | string = (empty) |  |
| [`ActiveMapMod`](#activemapmod) | string = (empty) |  |
| [`ActiveMods`](#activemods) | string = (empty) |  |
| [`ActiveTotalConversion`](#activetotalconversion) | string = (empty) |  |
| [`AdminListURL`](#adminlisturl) | string = (empty) |  |
| [`AutoRestartIntervalSeconds`](#autorestartintervalseconds) | float = 0 | ↑ auto restart interval seconds |
| [`BadWordListURL`](#badwordlisturl) | string = (empty) |  |
| [`BadWordWhiteListURL`](#badwordwhitelisturl) | string = (empty) |  |
| [`BanListURL`](#banlisturl) | string = (empty) |  |
| [`BGOverridePath`](#bgoverridepath) | string = (empty) |  |
| [`ClassLiveTunableConfigUrl`](#classlivetunableconfigurl) | string = (empty) |  |
| [`CosmeticWhitelistOverride`](#cosmeticwhitelistoverride) | string = (empty) |  |
| [`CustomDynamicConfigUrl`](#customdynamicconfigurl) | string = (empty) |  |
| [`CustomDynamicUndermeshConfigUrl`](#customdynamicundermeshconfigurl) | string = (empty) |  |
| [`CustomLiveTuningUrl`](#customlivetuningurl) | string = (empty) |  |
| [`NetModBanlistOverride`](#netmodbanlistoverride) | string = (empty) |  |
| [`ServerAdminPassword`](#serveradminpassword) | string = (empty) |  |
| [`ServerPassword`](#serverpassword) | string = (empty) |  |
| [`SpectatorPassword`](#spectatorpassword) | string = (empty) |  |
| [`WorldModifier`](#worldmodifier) | string = (empty) |  |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`LiveTuningFileName`](#livetuningfilename) | string = — |  |

## Key details

### `ActiveEvent`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `ActiveMapMod`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `ActiveMods`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `ActiveTotalConversion`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `AdminListURL`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `AutoRestartIntervalSeconds`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✗
- Raising changes: ↑ auto restart interval seconds
- Raised: Longer
- Lowered: Shorter
- Note: Counts down from server start (seconds).

### `BadWordListURL`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `BadWordWhiteListURL`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `BanListURL`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `BGOverridePath`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `ClassLiveTunableConfigUrl`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `CosmeticWhitelistOverride`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `CustomDynamicConfigUrl`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `CustomDynamicUndermeshConfigUrl`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `CustomLiveTuningUrl`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `NetModBanlistOverride`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `ServerAdminPassword`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `ServerPassword`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `SpectatorPassword`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `WorldModifier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: string = (empty)

### `LiveTuningFileName`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: string = —
