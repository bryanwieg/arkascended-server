# Chat, UI & admin

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AdminLogging` [†](#note-gus-adminlogging) | ✔ | bool = False |  | switch | On: admin logging | Off |
| `AllowHideDamageSourceFromLogs` [†](#note-gus-allowhidedamagesourcefromlogs) | ✔ | bool = True | yes | switch | Hide damage source from logs allowed | Hide damage source from logs not allowed |
| `AllowHitMarkers` [†](#note-gus-allowhitmarkers) | ✔ | bool = True | yes | switch | Hit markers allowed | Hit markers not allowed |
| `AllowSharedConnections` [†](#note-gus-allowsharedconnections) | ✗ | bool = True |  | switch | Shared connections allowed | Shared connections not allowed |
| `AllowThirdPersonPlayer` [†](#note-gus-allowthirdpersonplayer) | ✔ | bool = True | yes | switch | Third person player allowed | Third person player not allowed |
| `AlwaysNotifyPlayerLeft` | ✗ | bool = False |  | switch | On: always notify player left | Off |
| `AutoSavePeriodMinutes` [†](#note-gus-autosaveperiodminutes) | ✔ | float = 15 | yes | ↑ time between saves | Saves less often (more progress lost on crash) | Saves more often |
| `ChatLogFileSplitIntervalSeconds` | ✗ | int = 45 |  | ↑ chat log file split interval seconds | Longer | Shorter |
| `ChatLogFlushIntervalSeconds` | ✗ | int = 15 |  | ↑ chat log flush interval seconds | Longer | Shorter |
| `ChatLogMaxAgeInDays` | ✗ | int = 5 |  | ↑ chat log max age in days | Longer | Shorter |
| `DontAlwaysNotifyPlayerJoined` [†](#note-gus-dontalwaysnotifyplayerjoined) | ✗ | bool = False |  | switch | Don't always notify player joined | Always notify player joined |
| `DontRestoreBackup` | ✗ | bool = False |  | switch | Don't restore backup | Restore backup |
| `bFilterChat` [†](#note-gus-bfilterchat) | ✔ | bool = False |  | switch | On: filter chat | Off |
| `GlobalVoiceChat` [†](#note-gus-globalvoicechat) | ✔ | bool = False |  | switch | Voice heard server-wide | Proximity voice chat |
| `LogChatMessages` | ✗ | bool = False |  | switch | On: log chat messages | Off |
| `ProximityChat` [†](#note-gus-proximitychat) | ✔ | bool = False |  | switch | On: proximity chat | Off |
| `ProximityChatInnerRadius` [†](#note-gus-proximitychatinnerradius) | ✔ | float = 500 |  | ↑ proximity chat inner radius | Larger area | Smaller area |
| `ProximityChatOuterRadius` [†](#note-gus-proximitychatouterradius) | ✔ | float = 5000 |  | ↑ proximity chat outer radius | Larger area | Smaller area |
| `RCONEnabled` | ✗ | bool = False |  | switch | On: RCON enabled | Off |
| `RCONPort` | ✗ | int = 27020 | yes | port | RCON listens on this TCP port (set from RCON_PORT) | — |
| `RCONServerGameLogBuffer` | ✔ lim | float = 600 | yes | ↑ log lines kept for RCON | More game-log lines available to RCON | Fewer |
| `ServerCrosshair` [†](#note-gus-servercrosshair) | ✔ | bool = True | yes | switch | On: server crosshair | Off |
| `ServerForceNoHUD` [†](#note-gus-serverforcenohud) | ✔ | bool = False |  | switch | On: server force no HUD | Off |
| `ShowFloatingDamageText` [†](#note-gus-showfloatingdamagetext) | ✔ | bool = False |  | switch | Floating damage text shown | Floating damage text hidden |
| `ShowMapPlayerLocation` [†](#note-gus-showmapplayerlocation) | ✔ | bool = True | yes | switch | Map player location shown | Map player location hidden |
| `UpdateAllowedCheatersInterval` | ✗ | float = 600 |  | ↑ update allowed cheaters interval | Longer | Shorter |
| `UseCharacterTracker` [†](#note-gus-usecharactertracker) | ✔ | bool = True |  | switch | Use character tracker | Don't use character tracker |

Notes:

- <a id="note-gus-adminlogging"></a>`AdminLogging`: When on, admin commands are logged.
- <a id="note-gus-allowhidedamagesourcefromlogs"></a>`AllowHideDamageSourceFromLogs`: When on, the damage source can be hidden.
- <a id="note-gus-allowhitmarkers"></a>`AllowHitMarkers`: When on, hit markers are sent to the attacker.
- <a id="note-gus-allowsharedconnections"></a>`AllowSharedConnections`: Load not confirmed.
- <a id="note-gus-allowthirdpersonplayer"></a>`AllowThirdPersonPlayer`: Off restricts players to first-person view.
- <a id="note-gus-autosaveperiodminutes"></a>`AutoSavePeriodMinutes`: World save when elapsed minutes reach this.
- <a id="note-gus-dontalwaysnotifyplayerjoined"></a>`DontAlwaysNotifyPlayerJoined`: Load not confirmed.
- <a id="note-gus-bfilterchat"></a>`bFilterChat`: When on, chat is filtered for bad words.
- <a id="note-gus-globalvoicechat"></a>`GlobalVoiceChat`: True = voice is heard server-wide, False = proximity voice.
- <a id="note-gus-proximitychat"></a>`ProximityChat`: When on, text chat is proximity-based.
- <a id="note-gus-proximitychatinnerradius"></a>`ProximityChatInnerRadius`: Voice range: full volume within this distance.
- <a id="note-gus-proximitychatouterradius"></a>`ProximityChatOuterRadius`: Voice range: inaudible beyond this distance.
- <a id="note-gus-servercrosshair"></a>`ServerCrosshair`: When on, the crosshair is drawn.
- <a id="note-gus-serverforcenohud"></a>`ServerForceNoHUD`: When on, players get no HUD.
- <a id="note-gus-showfloatingdamagetext"></a>`ShowFloatingDamageText`: When on, damage numbers are sent to the attacker.
- <a id="note-gus-showmapplayerlocation"></a>`ShowMapPlayerLocation`: When on, players see their own position on the map.
- <a id="note-gus-usecharactertracker"></a>`UseCharacterTracker`: Enables the character tracker (tracked creatures and waypoints). Can also be toggled at runtime by an admin command.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowChatFromDeadNonAdmins` [†](#note-game-ballowchatfromdeadnonadmins) | ✔ | bool = True | switch | Chat from dead non admins allowed | Chat from dead non admins not allowed |
| `CheatTeleportLocations` |  | list of [`CheatTeleportLocation`](list-settings.md#cheatteleportlocations) = (TeleportName="testpoi1",TeleportLocation=(X=42069.0,Y=42069.0,Z=42069.0)) |  |  |  |
| `bDisableBuffSavePlayerDataOnSaveWorld` [†](#note-game-bdisablebuffsaveplayerdataonsaveworld) | ✔ | bool = False | switch | Buff save player data on save world off | Buff save player data on save world on |
| `bDisablePhotoMode` [†](#note-game-bdisablephotomode) | ✔ | bool = False | switch | Photo mode off | Photo mode on |
| `bDoAutomatedModValidationModeration` [†](#note-game-bdoautomatedmodvalidationmoderation) | ✗ | bool = False | switch | On: do automated mod validation moderation | Off |
| `bFailedWaterDinoSpawnLogEnabled` [†](#note-game-bfailedwaterdinospawnlogenabled) | ✔ | bool = False | switch | On: failed water dino spawn log enabled | Off |
| `bGameplayLogEnabled` | ✗ | bool = False | switch | On: gameplay log enabled | Off |
| `ModValidationFailureWarnings` | ✗ | int = 1 | ↑ warnings before action | More warnings before mod-validation action | Fewer |
| `PhotoModeRangeLimit` [†](#note-game-photomoderangelimit) | ✔ | float = 3000 | ↑ photo mode range limit | Larger area | Smaller area |
| `RTSMaxRangeFromPlayerCharacterScale` [†](#note-game-rtsmaxrangefromplayercharacterscale) | ✔ | float = 1 | ↑ RTS max range from player character scale | Larger area | Smaller area |
| `RTSModeNumSelectableDinosScale` | ✗ | float = 1 | ↑ RTS mode num selectable dinos scale | More / stronger | Less / weaker |
| `bServerGameLogEnabled` [†](#note-game-bservergamelogenabled) | ✔ | bool = False | switch | On: server game log enabled | Off |
| `bShowCreativeMode` | ✗ | bool = False | switch | Creative mode shown | Creative mode hidden |

Notes:

- <a id="note-game-ballowchatfromdeadnonadmins"></a>`bAllowChatFromDeadNonAdmins`: When on, dead players (non-admins) may still chat.
- <a id="note-game-bdisablebuffsaveplayerdataonsaveworld"></a>`bDisableBuffSavePlayerDataOnSaveWorld`: Companion buffs: when on, buff data isn't saved with the player on world save.
- <a id="note-game-bdisablephotomode"></a>`bDisablePhotoMode`: When on, photo mode is off.
- <a id="note-game-bdoautomatedmodvalidationmoderation"></a>`bDoAutomatedModValidationModeration`: Not applied when set in Game.ini.
- <a id="note-game-bfailedwaterdinospawnlogenabled"></a>`bFailedWaterDinoSpawnLogEnabled`: When on, failed water-creature spawns are logged.
- <a id="note-game-photomoderangelimit"></a>`PhotoModeRangeLimit`: Photo mode drone / targeting: max range; 0 = unlimited.
- <a id="note-game-rtsmaxrangefromplayercharacterscale"></a>`RTSMaxRangeFromPlayerCharacterScale`: Divides the RTS command range falloff; 0 or less disables the range check.
- <a id="note-game-bservergamelogenabled"></a>`bServerGameLogEnabled`: When on, events are written to the server game log (also on with -servergamelog).
