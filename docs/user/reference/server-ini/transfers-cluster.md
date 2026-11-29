# Transfers & cluster

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`CrossARKAllowForeignDinoDownloads`](#crossarkallowforeigndinodownloads) | bool = False | On: cross ark allow foreign dino downloads |
| [`MaxTributeCharacters`](#maxtributecharacters) | int = 10 | ↑ max tribute characters |
| [`MaxTributeDinos`](#maxtributedinos) | int = 20 | ↑ max tribute dinos |
| [`MinimumDinoReuploadInterval`](#minimumdinoreuploadinterval) | float = 0 | ↑ minimum dino reupload interval |
| [`NoTributeDownloads`](#notributedownloads) | bool = False | No tribute downloads |
| [`PreventDownloadDinos`](#preventdownloaddinos) | bool = False | Download dinos blocked |
| [`PreventDownloadSurvivors`](#preventdownloadsurvivors) | bool = False | Download survivors blocked |
| [`PreventUploadDinos`](#preventuploaddinos) | bool = False | Upload dinos blocked |
| [`PreventUploadSurvivors`](#preventuploadsurvivors) | bool = False | Upload survivors blocked |
| [`TributeCharacterExpirationSeconds`](#tributecharacterexpirationseconds) | int = 0 | ↑ tribute character expiration seconds |
| [`TributeDinoExpirationSeconds`](#tributedinoexpirationseconds) | int = 86400 | ↑ tribute dino expiration seconds |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bDisableCustomFoldersInTributeInventories`](#bdisablecustomfoldersintributeinventories) | bool = False | Custom folders in tribute inventories off |
| [`PreventTransferForClassNames`](#preventtransferforclassnames) | list of names = (empty): One class name per line, for example `PreventTransferForClassNames="Rex_Character_BP_C"`: creatures or items of that class cannot be transferred between servers. |  |

## Key details

### `CrossARKAllowForeignDinoDownloads`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: cross ark allow foreign dino downloads
- False: Off
- Note: When on, creatures from other ARKs/maps may be downloaded.

### `MaxTributeCharacters`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 10
- Confirmed: ✔
- Raising changes: ↑ max tribute characters
- Raised: Higher limit
- Lowered: Lower limit
- Note: Passed to the upload-limit check for survivors.

### `MaxTributeDinos`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 20
- Confirmed: ✔
- Raising changes: ↑ max tribute dinos
- Raised: Higher limit
- Lowered: Lower limit
- Note: Passed to the upload-limit check for creatures.

### `MinimumDinoReuploadInterval`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔ lim
- Raising changes: ↑ minimum dino reupload interval
- Raised: Higher limit
- Lowered: Lower limit

### `NoTributeDownloads`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: No tribute downloads
- False: Tribute downloads allowed
- Note: Stored inverted (downloads allowed); downloads proceed only when this is off.

### `PreventDownloadDinos`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Download dinos blocked
- False: Download dinos allowed
- Note: When on, creature downloads are refused.

### `PreventDownloadSurvivors`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Download survivors blocked
- False: Download survivors allowed
- Note: When on, survivor downloads are refused.

### `PreventUploadDinos`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Upload dinos blocked
- False: Upload dinos allowed
- Note: When on, creature uploads are refused.

### `PreventUploadSurvivors`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Upload survivors blocked
- False: Upload survivors allowed
- Note: When on, survivor uploads are refused.

### `TributeCharacterExpirationSeconds`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 0
- Confirmed: ✔
- Raising changes: ↑ tribute character expiration seconds
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, uploaded survivors expire after this many seconds.

### `TributeDinoExpirationSeconds`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 86400
- Confirmed: ✔
- Raising changes: ↑ tribute dino expiration seconds
- Raised: Longer
- Lowered: Shorter
- Note: If > 0, uploaded creatures expire after this many seconds.

### `bDisableCustomFoldersInTributeInventories`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Custom folders in tribute inventories off
- False: Custom folders in tribute inventories on

### `PreventTransferForClassNames`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of names = (empty): One class name per line, for example `PreventTransferForClassNames="Rex_Character_BP_C"`: creatures or items of that class cannot be transferred between servers.
