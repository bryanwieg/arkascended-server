# Chat, UI & admin

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`AdminLogging`](#adminlogging) | bool = False | On: admin logging |
| [`AllowHideDamageSourceFromLogs`](#allowhidedamagesourcefromlogs) | bool = True | Hide damage source from logs allowed |
| [`AllowHitMarkers`](#allowhitmarkers) | bool = True | Hit markers allowed |
| [`AllowSharedConnections`](#allowsharedconnections) | bool = True | Shared connections allowed |
| [`AllowThirdPersonPlayer`](#allowthirdpersonplayer) | bool = True | Third person player allowed |
| [`AlwaysNotifyPlayerLeft`](#alwaysnotifyplayerleft) | bool = False | On: always notify player left |
| [`AutoSavePeriodMinutes`](#autosaveperiodminutes) | float = 15 | ↑ time between saves |
| [`ChatLogFileSplitIntervalSeconds`](#chatlogfilesplitintervalseconds) | int = 45 | ↑ chat log file split interval seconds |
| [`ChatLogFlushIntervalSeconds`](#chatlogflushintervalseconds) | int = 15 | ↑ chat log flush interval seconds |
| [`ChatLogMaxAgeInDays`](#chatlogmaxageindays) | int = 5 | ↑ chat log max age in days |
| [`DontAlwaysNotifyPlayerJoined`](#dontalwaysnotifyplayerjoined) | bool = False | Don't always notify player joined |
| [`DontRestoreBackup`](#dontrestorebackup) | bool = False | Don't restore backup |
| [`bFilterChat`](#bfilterchat) | bool = False | On: filter chat |
| [`GlobalVoiceChat`](#globalvoicechat) | bool = False | Voice heard server-wide |
| [`LogChatMessages`](#logchatmessages) | bool = False | On: log chat messages |
| [`ProximityChat`](#proximitychat) | bool = False | On: proximity chat |
| [`ProximityChatInnerRadius`](#proximitychatinnerradius) | float = 500 | ↑ proximity chat inner radius |
| [`ProximityChatOuterRadius`](#proximitychatouterradius) | float = 5000 | ↑ proximity chat outer radius |
| [`RCONEnabled`](#rconenabled) | bool = False | On: RCON enabled |
| [`RCONPort`](#rconport) | int = 27020 | port |
| [`RCONServerGameLogBuffer`](#rconservergamelogbuffer) | float = 600 | ↑ log lines kept for RCON |
| [`ServerCrosshair`](#servercrosshair) | bool = True | On: server crosshair |
| [`ServerForceNoHUD`](#serverforcenohud) | bool = False | On: server force no HUD |
| [`ShowFloatingDamageText`](#showfloatingdamagetext) | bool = False | Floating damage text shown |
| [`ShowMapPlayerLocation`](#showmapplayerlocation) | bool = True | Map player location shown |
| [`UpdateAllowedCheatersInterval`](#updateallowedcheatersinterval) | float = 600 | ↑ update allowed cheaters interval |
| [`UseCharacterTracker`](#usecharactertracker) | bool = True | Use character tracker |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bAllowChatFromDeadNonAdmins`](#ballowchatfromdeadnonadmins) | bool = True | Chat from dead non admins allowed |
| [`CheatTeleportLocations`](#cheatteleportlocations) | list of [`CheatTeleportLocation`](list-settings.md#cheatteleportlocations) = (TeleportName="testpoi1",TeleportLocation=(X=42069.0,Y=42069.0,Z=42069.0)) |  |
| [`bDisableBuffSavePlayerDataOnSaveWorld`](#bdisablebuffsaveplayerdataonsaveworld) | bool = False | Buff save player data on save world off |
| [`bDisablePhotoMode`](#bdisablephotomode) | bool = False | Photo mode off |
| [`bDoAutomatedModValidationModeration`](#bdoautomatedmodvalidationmoderation) | bool = False | On: do automated mod validation moderation |
| [`bFailedWaterDinoSpawnLogEnabled`](#bfailedwaterdinospawnlogenabled) | bool = False | On: failed water dino spawn log enabled |
| [`bGameplayLogEnabled`](#bgameplaylogenabled) | bool = False | On: gameplay log enabled |
| [`ModValidationFailureWarnings`](#modvalidationfailurewarnings) | int = 1 | ↑ warnings before action |
| [`PhotoModeRangeLimit`](#photomoderangelimit) | float = 3000 | ↑ photo mode range limit |
| [`RTSMaxRangeFromPlayerCharacterScale`](#rtsmaxrangefromplayercharacterscale) | float = 1 | ↑ RTS max range from player character scale |
| [`RTSModeNumSelectableDinosScale`](#rtsmodenumselectabledinosscale) | float = 1 | ↑ RTS mode num selectable dinos scale |
| [`bServerGameLogEnabled`](#bservergamelogenabled) | bool = False | On: server game log enabled |
| [`bShowCreativeMode`](#bshowcreativemode) | bool = False | Creative mode shown |

## Key details

### `AdminLogging`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: admin logging
- False: Off
- Note: When on, admin commands are logged.

### `AllowHideDamageSourceFromLogs`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: Hide damage source from logs allowed
- False: Hide damage source from logs not allowed
- Note: When on, the damage source can be hidden.

### `AllowHitMarkers`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: Hit markers allowed
- False: Hit markers not allowed
- Note: When on, hit markers are sent to the attacker.

### `AllowSharedConnections`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True
- Confirmed: ✗
- True: Shared connections allowed
- False: Shared connections not allowed
- Note: Load not confirmed.

### `AllowThirdPersonPlayer`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: Third person player allowed
- False: Third person player not allowed
- Note: Off restricts players to first-person view.

### `AlwaysNotifyPlayerLeft`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: always notify player left
- False: Off

### `AutoSavePeriodMinutes`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 15 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ time between saves
- Raised: Saves less often (more progress lost on crash)
- Lowered: Saves more often
- Note: World save when elapsed minutes reach this.

### `ChatLogFileSplitIntervalSeconds`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 45
- Confirmed: ✗
- Raising changes: ↑ chat log file split interval seconds
- Raised: Longer
- Lowered: Shorter

### `ChatLogFlushIntervalSeconds`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 15
- Confirmed: ✗
- Raising changes: ↑ chat log flush interval seconds
- Raised: Longer
- Lowered: Shorter

### `ChatLogMaxAgeInDays`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 5
- Confirmed: ✗
- Raising changes: ↑ chat log max age in days
- Raised: Longer
- Lowered: Shorter

### `DontAlwaysNotifyPlayerJoined`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Don't always notify player joined
- False: Always notify player joined
- Note: Load not confirmed.

### `DontRestoreBackup`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Don't restore backup
- False: Restore backup

### `bFilterChat`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: filter chat
- False: Off
- Note: When on, chat is filtered for bad words.

### `GlobalVoiceChat`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Voice heard server-wide
- False: Proximity voice chat
- Note: True = voice is heard server-wide, False = proximity voice.

### `LogChatMessages`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: log chat messages
- False: Off

### `ProximityChat`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: proximity chat
- False: Off
- Note: When on, text chat is proximity-based.

### `ProximityChatInnerRadius`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 500
- Confirmed: ✔
- Raising changes: ↑ proximity chat inner radius
- Raised: Larger area
- Lowered: Smaller area
- Note: Voice range: full volume within this distance.

### `ProximityChatOuterRadius`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 5000
- Confirmed: ✔
- Raising changes: ↑ proximity chat outer radius
- Raised: Larger area
- Lowered: Smaller area
- Note: Voice range: inaudible beyond this distance.

### `RCONEnabled`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: RCON enabled
- False: Off

### `RCONPort`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 27020 (written by ARK)
- Confirmed: ✗
- Raising changes: port
- Raised: RCON listens on this TCP port (set from RCON_PORT)
- Lowered: —

### `RCONServerGameLogBuffer`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 600 (written by ARK)
- Confirmed: ✔ lim
- Raising changes: ↑ log lines kept for RCON
- Raised: More game-log lines available to RCON
- Lowered: Fewer

### `ServerCrosshair`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: On: server crosshair
- False: Off
- Note: When on, the crosshair is drawn.

### `ServerForceNoHUD`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: server force no HUD
- False: Off
- Note: When on, players get no HUD.

### `ShowFloatingDamageText`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Floating damage text shown
- False: Floating damage text hidden
- Note: When on, damage numbers are sent to the attacker.

### `ShowMapPlayerLocation`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True (written by ARK)
- Confirmed: ✔
- True: Map player location shown
- False: Map player location hidden
- Note: When on, players see their own position on the map.

### `UpdateAllowedCheatersInterval`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 600
- Confirmed: ✗
- Raising changes: ↑ update allowed cheaters interval
- Raised: Longer
- Lowered: Shorter

### `UseCharacterTracker`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Use character tracker
- False: Don't use character tracker
- Note: Enables the character tracker (tracked creatures and waypoints). Can also be toggled at runtime by an admin command.

### `bAllowChatFromDeadNonAdmins`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Chat from dead non admins allowed
- False: Chat from dead non admins not allowed
- Note: When on, dead players (non-admins) may still chat.

### `CheatTeleportLocations`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of [`CheatTeleportLocation`](list-settings.md#cheatteleportlocations) = (TeleportName="testpoi1",TeleportLocation=(X=42069.0,Y=42069.0,Z=42069.0))

### `bDisableBuffSavePlayerDataOnSaveWorld`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Buff save player data on save world off
- False: Buff save player data on save world on
- Note: Companion buffs: when on, buff data isn't saved with the player on world save.

### `bDisablePhotoMode`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Photo mode off
- False: Photo mode on
- Note: When on, photo mode is off.

### `bDoAutomatedModValidationModeration`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: do automated mod validation moderation
- False: Off
- Note: Not applied when set in Game.ini.

### `bFailedWaterDinoSpawnLogEnabled`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: failed water dino spawn log enabled
- False: Off
- Note: When on, failed water-creature spawns are logged.

### `bGameplayLogEnabled`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: On: gameplay log enabled
- False: Off

### `ModValidationFailureWarnings`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 1
- Confirmed: ✗
- Raising changes: ↑ warnings before action
- Raised: More warnings before mod-validation action
- Lowered: Fewer

### `PhotoModeRangeLimit`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 3000
- Confirmed: ✔
- Raising changes: ↑ photo mode range limit
- Raised: Larger area
- Lowered: Smaller area
- Note: Photo mode drone / targeting: max range; 0 = unlimited.

### `RTSMaxRangeFromPlayerCharacterScale`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔
- Raising changes: ↑ RTS max range from player character scale
- Raised: Larger area
- Lowered: Smaller area
- Note: Divides the RTS command range falloff; 0 or less disables the range check.

### `RTSModeNumSelectableDinosScale`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✗
- Raising changes: ↑ RTS mode num selectable dinos scale
- Raised: More / stronger
- Lowered: Less / weaker

### `bServerGameLogEnabled`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: server game log enabled
- False: Off
- Note: When on, events are written to the server game log (also on with -servergamelog).

### `bShowCreativeMode`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Creative mode shown
- False: Creative mode hidden
