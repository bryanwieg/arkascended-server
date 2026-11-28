# Transfers & cluster

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `CrossARKAllowForeignDinoDownloads` † | ✔ | bool = False |  | switch | On: cross ark allow foreign dino downloads | Off |
| `MaxTributeCharacters` † | ✔ | int = 10 |  | ↑ max tribute characters | Higher limit | Lower limit |
| `MaxTributeDinos` † | ✔ | int = 20 |  | ↑ max tribute dinos | Higher limit | Lower limit |
| `MinimumDinoReuploadInterval` | ✔ lim | float = 0 |  | ↑ minimum dino reupload interval | Higher limit | Lower limit |
| `NoTributeDownloads` † | ✔ | bool = False |  | switch | No tribute downloads | Tribute downloads allowed |
| `PreventDownloadDinos` † | ✔ | bool = False |  | switch | Download dinos blocked | Download dinos allowed |
| `PreventDownloadSurvivors` † | ✔ | bool = False |  | switch | Download survivors blocked | Download survivors allowed |
| `PreventUploadDinos` † | ✔ | bool = False |  | switch | Upload dinos blocked | Upload dinos allowed |
| `PreventUploadSurvivors` † | ✔ | bool = False |  | switch | Upload survivors blocked | Upload survivors allowed |
| `TributeCharacterExpirationSeconds` † | ✔ | int = 0 |  | ↑ tribute character expiration seconds | Longer | Shorter |
| `TributeDinoExpirationSeconds` † | ✔ | int = 86400 |  | ↑ tribute dino expiration seconds | Longer | Shorter |

Notes:

- `CrossARKAllowForeignDinoDownloads`: When on, creatures from other ARKs/maps may be downloaded.
- `MaxTributeCharacters`: Passed to the upload-limit check for survivors.
- `MaxTributeDinos`: Passed to the upload-limit check for creatures.
- `NoTributeDownloads`: Stored inverted (downloads allowed); downloads proceed only when this is off.
- `PreventDownloadDinos`: When on, creature downloads are refused.
- `PreventDownloadSurvivors`: When on, survivor downloads are refused.
- `PreventUploadDinos`: When on, creature uploads are refused.
- `PreventUploadSurvivors`: When on, survivor uploads are refused.
- `TributeCharacterExpirationSeconds`: If > 0, uploaded survivors expire after this many seconds.
- `TributeDinoExpirationSeconds`: If > 0, uploaded creatures expire after this many seconds.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bDisableCustomFoldersInTributeInventories` | ✗ | bool = False | switch | Custom folders in tribute inventories off | Custom folders in tribute inventories on |
| `PreventTransferForClassNames` |  | list of names = (empty): One class name per line, for example `PreventTransferForClassNames="Rex_Character_BP_C"`: creatures or items of that class cannot be transferred between servers. |  |  |  |
