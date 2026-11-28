# Transfers & cluster

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `CrossARKAllowForeignDinoDownloads` [†](#note-gus-crossarkallowforeigndinodownloads) | ✔ | bool = False |  | switch | On: cross ark allow foreign dino downloads | Off |
| `MaxTributeCharacters` [†](#note-gus-maxtributecharacters) | ✔ | int = 10 |  | ↑ max tribute characters | Higher limit | Lower limit |
| `MaxTributeDinos` [†](#note-gus-maxtributedinos) | ✔ | int = 20 |  | ↑ max tribute dinos | Higher limit | Lower limit |
| `MinimumDinoReuploadInterval` | ✔ lim | float = 0 |  | ↑ minimum dino reupload interval | Higher limit | Lower limit |
| `NoTributeDownloads` [†](#note-gus-notributedownloads) | ✔ | bool = False |  | switch | No tribute downloads | Tribute downloads allowed |
| `PreventDownloadDinos` [†](#note-gus-preventdownloaddinos) | ✔ | bool = False |  | switch | Download dinos blocked | Download dinos allowed |
| `PreventDownloadSurvivors` [†](#note-gus-preventdownloadsurvivors) | ✔ | bool = False |  | switch | Download survivors blocked | Download survivors allowed |
| `PreventUploadDinos` [†](#note-gus-preventuploaddinos) | ✔ | bool = False |  | switch | Upload dinos blocked | Upload dinos allowed |
| `PreventUploadSurvivors` [†](#note-gus-preventuploadsurvivors) | ✔ | bool = False |  | switch | Upload survivors blocked | Upload survivors allowed |
| `TributeCharacterExpirationSeconds` [†](#note-gus-tributecharacterexpirationseconds) | ✔ | int = 0 |  | ↑ tribute character expiration seconds | Longer | Shorter |
| `TributeDinoExpirationSeconds` [†](#note-gus-tributedinoexpirationseconds) | ✔ | int = 86400 |  | ↑ tribute dino expiration seconds | Longer | Shorter |

Notes:

- <a id="note-gus-crossarkallowforeigndinodownloads"></a>`CrossARKAllowForeignDinoDownloads`: When on, creatures from other ARKs/maps may be downloaded.
- <a id="note-gus-maxtributecharacters"></a>`MaxTributeCharacters`: Passed to the upload-limit check for survivors.
- <a id="note-gus-maxtributedinos"></a>`MaxTributeDinos`: Passed to the upload-limit check for creatures.
- <a id="note-gus-notributedownloads"></a>`NoTributeDownloads`: Stored inverted (downloads allowed); downloads proceed only when this is off.
- <a id="note-gus-preventdownloaddinos"></a>`PreventDownloadDinos`: When on, creature downloads are refused.
- <a id="note-gus-preventdownloadsurvivors"></a>`PreventDownloadSurvivors`: When on, survivor downloads are refused.
- <a id="note-gus-preventuploaddinos"></a>`PreventUploadDinos`: When on, creature uploads are refused.
- <a id="note-gus-preventuploadsurvivors"></a>`PreventUploadSurvivors`: When on, survivor uploads are refused.
- <a id="note-gus-tributecharacterexpirationseconds"></a>`TributeCharacterExpirationSeconds`: If > 0, uploaded survivors expire after this many seconds.
- <a id="note-gus-tributedinoexpirationseconds"></a>`TributeDinoExpirationSeconds`: If > 0, uploaded creatures expire after this many seconds.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bDisableCustomFoldersInTributeInventories` | ✗ | bool = False | switch | Custom folders in tribute inventories off | Custom folders in tribute inventories on |
| `PreventTransferForClassNames` |  | list of names = (empty): One class name per line, for example `PreventTransferForClassNames="Rex_Character_BP_C"`: creatures or items of that class cannot be transferred between servers. |  |  |  |
