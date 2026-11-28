# Server, mods & URLs

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `ActiveEvent` |  | string = (empty) |  |  |  |  |
| `ActiveMapMod` |  | string = (empty) |  |  |  |  |
| `ActiveMods` |  | string = (empty) |  |  |  |  |
| `ActiveTotalConversion` |  | string = (empty) |  |  |  |  |
| `AdminListURL` |  | string = (empty) |  |  |  |  |
| `AutoRestartIntervalSeconds` [†](#note-gus-autorestartintervalseconds) | ✗ | float = 0 |  | ↑ auto restart interval seconds | Longer | Shorter |
| `BadWordListURL` |  | string = (empty) |  |  |  |  |
| `BadWordWhiteListURL` |  | string = (empty) |  |  |  |  |
| `BanListURL` |  | string = (empty) |  |  |  |  |
| `BGOverridePath` |  | string = (empty) |  |  |  |  |
| `ClassLiveTunableConfigUrl` |  | string = (empty) |  |  |  |  |
| `CosmeticWhitelistOverride` |  | string = (empty) |  |  |  |  |
| `CustomDynamicConfigUrl` |  | string = (empty) |  |  |  |  |
| `CustomDynamicUndermeshConfigUrl` |  | string = (empty) |  |  |  |  |
| `CustomLiveTuningUrl` |  | string = (empty) |  |  |  |  |
| `NetModBanlistOverride` |  | string = (empty) |  |  |  |  |
| `ServerAdminPassword` |  | string = (empty) |  |  |  |  |
| `ServerPassword` |  | string = (empty) |  |  |  |  |
| `SpectatorPassword` |  | string = (empty) |  |  |  |  |
| `WorldModifier` |  | string = (empty) |  |  |  |  |

Notes:

- <a id="note-gus-autorestartintervalseconds"></a>`AutoRestartIntervalSeconds`: Counts down from server start (seconds).

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `LiveTuningFileName` |  | string = — |  |  |  |
