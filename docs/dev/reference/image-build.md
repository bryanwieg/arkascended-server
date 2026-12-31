# Image Build Pipeline

The ARK image is built on the user's host and never published; only its recipe and
its ARK-free base are (see [base image](#base-image)). The recipe is the `container/` tree
(`base.dockerfile`, `dockerfile.files`, `dockerfile`, `dockerfile.labels`, `.dockerignore`, `scripts/`,
`files/`), loaded by `container/recipe.go` (package `arkcontainer`) and
extracted to `<compose dir>/.ark-manage/build/context` at build time.

`ResolveRecipe` (`app/pkg/ark/update/recipe.go`) picks the recipe once per command
run: the `ARK_RECIPE` folder when set, else `/recipe` in the image
`ghcr.io/bryanwieg/ark-server-recipe:<ark-cli's major>`. When that image's label
`io.ark.recipe.min-cli` (from `container/min-cli.txt`) is above the running
`ark-cli`, it uses the recipe released with that `ark-cli`; when a pull fails, the
newest usable local copy. Raise `min-cli.txt` only when a recipe change needs a
newer `ark-cli`.

Images involved:

| Image | Source | Contents |
| --- | --- | --- |
| Base `ghcr.io/bryanwieg/ark-server-base:<tag>` | `container/base.dockerfile` | packages, locale, `ark-user`, GE-Proton, staged XAudio redist. Same for every ARK build and host. |
| Server files `ark-files/` in the build context (temporary, not an image) | `container/files/` | SteamCMD client files and the server split into `layers/0..4`. See [server files](#server-files). |
| Files `ark-server-files:<build-id>-<files recipe ID>` | `container/dockerfile.files` (`FROM ${BASE_IMAGE}`) | The base plus Steam client files to `~/.local/share/Steam` (`STEAM_COMPAT_CLIENT_INSTALL_PATH`), five server layers (layer 0: everything but paks; 1-4: the ~11 GB of pak files), XAudio copied into the server. Kept per ARK build. See [files image](#files-image). |
| `ark-server:base` | `container/dockerfile` (`FROM ${FILES_IMAGE}`) | The files image plus scripts, default INI, version files. Runs as `ark-user`. |
| `ark-server:<build-id>-<recipe-id>`, `:<version>`, `:latest` | `container/dockerfile.labels` | `ark-server:base` plus labels. |

## CLI-native build

`ark-cli` builds through the Docker API (`app/pkg/ark/sdkbackend/engine.go`), no
external scripts:

- Requests BuildKit explicitly (`build.BuilderBuildKit`); the API default is the
  legacy builder, which rejects `COPY --chmod` and `RUN --mount`.
- Tars the context client-side, so it applies `container/.dockerignore` itself.
- Build errors arrive inside an HTTP 200 stream; the CLI decodes the stream and
  reports them with the tail of the build output.

Triggers:

- `ark-cli start instance`: compose image is `ark-server`/`ark-server:latest` and no
  `:latest` exists, or the pinned `ark-server:<tag>` is missing and equals Steam's
  current build with this recipe. Any other missing tag asks for
  `update instance --rollout`.
- `ark-cli update instance`: Steam has a newer build, or the image's `io.ark.recipe`
  differs from the resolved recipe's ID (see [update check](#update-check)).

`BuildLocalImage` (`app/pkg/ark/update/build.go`) returns at once if
`ark-server:<build-id>-<recipe-id>` exists. Otherwise it takes the `image-build`
lock in `.ark-manage/locks` (rechecks the image inside it). Unless the files image
is reused (step 1), it then prunes ARK's build-cache records (step 5), so a host filled
by them recovers, and requires `ARK_BUILD_REQUIRED_FREE_GB` (default 70) GiB
free in `.ark-manage`, minus the size of the SteamCMD cache already in `.ark-manage/build/work/cache`.

Recipe ID (`Recipe.ID()`): first 12 hex chars of a SHA-256 over every
recipe file, path and contents (`__pycache__` skipped). *Why:* without it a
recipe with changed scripts would reuse the image for the same ARK build. A
separate tag, not a rebuilt `ark-server:<build-id>`, keeps the old image for
rollback.

Steps:

0. **Base image:** `Recipe.BaseImageRef()`; local copy, else pull, else build
   from `base.dockerfile` (see [base image](#base-image)).
1. **Files image:** if `ark-server-files:<build-id>-<files recipe ID>` exists
   (and `ARK_BUILD_NO_CACHE` is unset), it is reused: nothing is downloaded and the
   free-disk check is skipped. Otherwise `downloadServerFiles` downloads the Steam
   build in a throwaway SteamCMD container through the engine API, into
   `work/out`, which is moved into the build context as `ark-files/`; a build of
   `container/dockerfile.files` with `BASE_IMAGE` copies `ark-files/steam-client`
   and `ark-files/layers/N` onto the base and tags the files image. `ark-files/`
   is deleted right after, so later builds don't upload it.
2. **Stage 1:** BuildKit build of `container/dockerfile` with `FILES_IMAGE` →
   `ark-server:base`; its context is the recipe only.
3. **Read version:** the CLI creates (does not start) a container from
   `ark-server:base` and copies out `/home/ark-user/ARK_SERVER_VERSION` and
   `/home/ark-user/ARK_SERVER_BUILDID` (written by
   `scripts/installer/ark-image-labels.sh`). Fails if the build ID differs from
   what Steam reported. A files image built in this run is removed then, so it
   is never reused under that tag.
4. **Stage 2:** build of `container/dockerfile.labels` with build args `BASE_IMAGE`,
   `ARK_SERVER_VERSION`, `ARK_BUILD_ID`, `ARK_RECIPE_ID`, `ARK_RECIPE_VERSION`. Labels:
   `org.opencontainers.image.version`, `org.opencontainers.image.description`
   (`Build ID: <id>`), `io.ark.server.version`, `io.ark.server.build_id`,
   `io.ark.recipe`, `io.ark.recipe.version` (`dev` for `ARK_RECIPE`). Tags:
   - `ark-server:<build-id>-<recipe-id>` (e.g. `22359937-a3db839e5516`)
   - `ark-server:<version>` (e.g. `84.19`)
   - `ark-server:latest`
5. **Cleanup:** `work/out` and `ark-files/` are removed, also when the build fails.
   Every attempt past step 1, failed or not, ends by pruning ARK's build-cache
   records (`pruneArkBuildCache`, `images.go`; registered before the files build
   starts). ARK's records are:
   - every record whose step text contains `ark-files/` (every server-file `COPY`,
     in `dockerfile.files` and in older `ark-cli`'s stage-1 dockerfile);
   - every unused build-context record (step text starting with
     `http url http://build-context-` or equal to `copy /context /`) of at least
     1 GiB created in the hour before a local `ark-server-files` image's creation
     time (`ImageCreated`) or, during a build, since that attempt started;
   - every unused `from local` record, except those a step of another project's build
     is built on (a step whose text names neither `ark-user` nor `ark-files/`; the steps
     of `base.dockerfile` count as such);
   - every record built on one of those.

   The records come from `ContainerEngine.BuildCacheRecords` and are removed one
   by one with `PruneBuildCacheRecord`, children first (the daemon keeps a record
   while one built on it exists). *Why:* the files image holds the server files,
   so BuildKit's ~12 GB copy of them and the ~12.5 GB context upload are never
   reused; a files build that fails after its upload leaves no files image to
   anchor the window, so the attempt's start anchors it too. BuildKit makes a `from
   local` record for each layer of a local image a build starts `FROM`; with Docker's
   classic image store (`overlay2`) it keeps that layer on disk after the image is
   removed, and reports its size as 0. Other projects' cache
   on the daemon is left alone, except a large unused context upload inside the
   window (see [design decisions](../explanation/design-decisions.md)). A failed
   prune only logs a warning.

Image cleanup after start/update (`RemoveOldImages`, `images.go`) first prunes
ARK's build-cache records as above (anchored on the local files images only),
before any early return, and reports a failure as an error. It then keeps each
instance's compose image and its `previous_image` (set only during a rollout); removes other `ark-server`
tags, after an update (start resolves no recipe) also every `ark-server-files` tag
except the current files recipe's for a kept
image's ARK build (so the tags older `ark-cli` versions left, `:<build-id>` and
`:latest`, go too) and base tags other than the current one, then dangling images
(`PruneDangling`, which removes dangling images only, not build cache). Never removes a tag of an image any
container uses (`ImagesInUse`, any project, running or stopped).

### Base image

`ghcr.io/bryanwieg/ark-server-base:<tag>`, `<tag>` = first 12 hex chars of
sha256(`container/base.dockerfile`). `ark-cli` hashes the resolved recipe's copy,
`.github/build-image.sh` the repo's, so each recipe maps to one base and no version
is kept by hand. Since the file alone defines the tag, `base.dockerfile` never
copies from the build context (`container/recipe_test.go` enforces it).

Both resolve it the same way: local copy, else pull from GHCR, else local build
tagged with the same name. GHCR only saves that build, which reaches GitHub,
Launchpad, NuGet and the Ubuntu mirrors.

CI publishes the base from `main` after the smoke tests pass, only if GHCR lacks
the tag. `.github/workflows/base-refresh.yml` bumps the `# refresh: YYYY-MM` line
monthly via PR; the new hash rebuilds the base with current Ubuntu packages. See
[ci.md](ci.md).

### Server files

SteamCMD runs outside BuildKit. `downloadServerFiles` (`app/pkg/ark/update/build.go`)
does it through the engine API, with no bash or container CLI on the host:

1. builds `arkascended-steamcmd` from `steamcmd.dockerfile`;
2. seeds `work/cache/depotcache` from `ARK_DEPOTCACHE_SEED_IMAGE` if missing
   (`CopyFromImage`);
3. runs `download.sh` in a container `ark-steamcmd-build-<hash of state dir>`
   (`RunContainer`; as the CLI's UID:GID on rootful engines), streaming its output
   to `update.Service.Output`;
4. moves `work/out` into the context as `ark-files/` for the files image build
   only.

`container/files/build.sh` does the same for CI and manual builds only
(`.github/build-image.sh`); `ark-cli` never calls it, and `STEAMCMD_DOCKER_OPTS`
applies only there. Work folder `<compose dir>/.ark-manage/build/work`:

- `work/cache`: persistent SteamCMD install (~12 GB); later updates download only
  changed files. When its app manifest already has the target build fully
  installed (`buildid` matches, `StateFlags` 4), `download.sh` skips SteamCMD
  and builds `work/out` from the cache. *Why:* a rebuild for a new image recipe
  (same ARK build) would otherwise spend minutes on a `validate` that reads every
  file and downloads nothing. `ARK_BUILD_NO_CACHE` forces the SteamCMD run.
- `work/cache/steam-client`: SteamCMD's client files from the last download,
  which the image ships (Proton needs them). A skipped run has no SteamCMD home
  of its own, so it uses these; a cache without them runs SteamCMD once. A
  SteamCMD run starts from them too, so SteamCMD only checks for a newer client
  instead of downloading itself (~40 MB) in each new container.
- `work/cache/depotcache`: SteamCMD's depot manifests, copied into the throwaway
  container's Steam home before the download and back after. An update needs the
  installed build's manifest; Steam refuses superseded manifests to anonymous
  logins, which ends in `state is 0x6`. A cache without it is seeded once from
  `ARK_DEPOTCACHE_SEED_IMAGE` (default `ark-server:latest`), whose Steam client
  files include it. If SteamCMD still ends in `0x6`, `ark-server-install.sh`
  prints a `Warning:`, sets the app manifest aside and retries once: SteamCMD
  then installs over the files on disk, and `validate` downloads only what
  differs. If that fails too, the manifest is put back and the build fails.
  A warning on every update means the depot manifests aren't being kept.
- `work/out`: hardlinks into the cache (`cp -al`, no extra disk), split into
  `layers/0..4` by `ark-split-layers.sh`; deleted after each build.
- `<context>/ark-files`: `work/out` moved here (a rename, same filesystem) for
  the files image build, then deleted.

### Files image

`ark-server-files:<build-id>-<files recipe ID>` (`update.LocalFilesImageRef`, in
repository `update.FilesImageRepo`) is the base plus one ARK build's server files.
Files recipe ID (`Recipe.FilesID()`): first 12 hex chars of a SHA-256
over the recipe's `base.dockerfile`, `dockerfile.files` and every file under
`files/` (path and contents, as `ID` hashes them). Runtime scripts and
`dockerfile` are not in it, so a script change reuses the files image and rebuilds
only stage 1 and 2; a new ARK build, a new base or a changed download recipe
(e.g. `download.sh`, the layer split, the SteamCMD image) builds a new one.

*Why:* BuildKit's cache of the server-file `COPY` layers is not a reliable store
(it is evicted and pruned), and a cache miss meant copying ~12 GB again; a tagged
image is kept until cleanup removes it. CI's `build-image.sh` tags it
`<IMAGE_NAME>-files:<build-id>` without the files recipe ID, since CI builds it
once and never reuses it.

Why outside BuildKit: the download used to be a build stage with cache mounts,
which BuildKit evicted (default limits), so updates fell back to full downloads.
Also, on GitHub-hosted runners Docker's default seccomp profile blocks SteamCMD;
CI passes `STEAMCMD_DOCKER_OPTS="--security-opt seccomp=unconfined"` to `build.sh`.

### Layer and cache layout

Each part reruns only when its own inputs change:

- **`base.dockerfile` build-only stages pin by digest** (`BUILD_BASE_IMAGE`), so a
  new Ubuntu release can't invalidate cached Proton/XAudio downloads. Bump the
  digest deliberately. The base's final stage uses the `ubuntu:24.04` tag to get
  security updates on each rebuild. A new base tag rebuilds every runtime layer.
- **Proton and XAudio have separate fetch stages**, so a Proton bump downloads only
  Proton.
- **Layer order, rarely to often changing:**
  1. packages, locale, user (base)
  2. Proton, staged XAudio redist (base)
  3. Steam client files
  4. ARK server layers
  5. XAudio copied into the server, so it wins over any copy ARK ships
  6. `ark-image-labels.sh` and runtime scripts
  7. default `GameUserSettings.ini` (from `ini_defaults`)
  8. version files and labels

  `ARG PROTON_VERSION` is declared just before the Proton layer, so a Proton bump
  doesn't rerun the package install. A script change rebuilds only the small layers
  at the end.
- **`ini_defaults` stage** (from the runtime stage) runs
  `scripts/installer/generate-default-ini.py`: starts ARK, sends SIGTERM once the
  partial INI appears, keeps the complete file ARK writes on shutdown, strips the
  random `SessionName`. Only that file is copied to
  `/home/ark-user/config-defaults/GameUserSettings.ini`; the Proton prefix and logs
  from the run don't ship. Fails the build if no complete file appears. Reruns
  whenever the runtime stage changes, scripts included.

**CI:** `image.yml` builds from Steam on a hosted runner and runs the smoke tests;
on `main` it publishes only the base (see [ci.md](ci.md)).

### Build environment variables

- `ARK_BUILD_NO_CACHE`: any non-empty value rebuilds the files image even if it
  exists, disables the cache for the files and stage-1 builds and runs SteamCMD
  (with `validate`) even when `work/cache` already has the build. Used by integration tests to force a real build.
  Not needed for ARK updates; a new ARK build gets a new files image anyway.
- `ARK_BUILD_REQUIRED_FREE_GB` (default `70`): minimum free GiB in `.ark-manage`, minus the size of the SteamCMD cache already in `.ark-manage/build/work/cache`.
  Must be a positive integer. A rebuild with an existing SteamCMD install used
  56 GiB of disk on the engine's filesystem at its peak and took about 9 minutes;
  with the 11.5 GiB SteamCMD install a host's first build also downloads, the
  peak is 67 GiB.

## CI/manual build script

`.github/build-image.sh` does the same build (base, SteamCMD download moved into the context as `ark-files/`, the files image, both stages) with
`docker buildx build --load` or `podman build`. Used by CI and manual rebuilds; the
CLI never calls it. It tags and labels like the CLI (`:<build-id>-<recipe-id>`,
`:<version>`, `:latest`, `io.ark.recipe`), taking the recipe ID from
`go run ./container/cmd/recipe-id container`, so it needs Go. The last output line is
`BASE_IMAGE=<ref>` for CI to publish. Before the download it takes the build ID
from `container/files/build.sh --build-id` and passes it on as
`ARK_STEAM_BUILD_ID`, so a value already set in its environment has no effect.

Knobs (all optional):

| Variable | Default |
| --- | --- |
| `CONTAINER_RUNTIME` | `docker` (or `podman`) |
| `IMAGE_NAME` | `ark-server` |
| `CONTEXT_PATH` | `container/` |
| `FILES_DOCKERFILE_PATH` | `container/dockerfile.files` |
| `DOCKERFILE_PATH` | `container/dockerfile` |
| `LABELS_DOCKERFILE_PATH` | `container/dockerfile.labels` |
| `BASE_TAG` | `<IMAGE_NAME>:base` |
| `FINAL_TAG` | `<IMAGE_NAME>:latest` |
| `ARK_BUILD_WORK_DIR` | `.ark-tmp/build-work` (SteamCMD work folder) |
| `ARK_BUILD_DELETE_CACHE` | unset; `1` deletes the work folder once the files are in the build context |
| `BUILD_REQUIRED_FREE_GB` | `50`; podman only, exits 77 if less is free |
| `STEAMCMD_DOCKER_OPTS` | unset; passed to the SteamCMD container |

## Update check

`update instance` compares the image's `io.ark.server.build_id` label with Steam's
public build ID and its
`io.ark.recipe` with the resolved recipe's ID. Either differing means an update:
the CLI builds the new image. An image whose `io.ark.recipe.version` is newer than
the resolved recipe's is updated only for a new ARK build, with that newer recipe
(`blocked` when it needs a newer `ark-cli`). *Why:* two `ark-cli` versions (host and scheduler)
would otherwise rebuild each other's image in turn. With `--rollout` it then stops, takes a `pre-update`
backup, switches compose to the new tag, starts and waits; on failure it switches
compose back, restores the backup and starts the old image.

State per instance: `<compose dir>/.ark-manage/state/updates/<instance>.json`
(`previous_image`, the rollback image while a rollout runs, cleared once the new
image is ready; `last_attempt` with `result` = `succeeded`, `rolled_back`,
`rollback_failed` or `build_failed`). Failures are posted to
`ARK_UPDATE_WEBHOOK_URL` if set.

The build ID comes from `container/files/steam-build-id.sh`, which the CLI runs
in an `arkascended-steamcmd` container (`ark-steam-build-id-*`, 5-minute limit).
It prints only the public branch's build ID, or one reason line and exits 1.
`container/files/build.sh --build-id` runs the same script on the host. When the
lookup fails, the instance's row is `warn` with
`steam build id check failed: <reason>` and nothing is built for it.

### Update environment variables

- `ARK_STEAM_BUILD_ID`: ARK's latest public build ID. Unset: SteamCMD's public
  build, from the lookup above. Set to all digits: used as the latest build with
  no lookup (the download still runs SteamCMD). Any other value fails the check
  with a message naming the variable. `-v` logs the lookup. Integration tests set
  it.
- `ARK_UPDATE_WEBHOOK_URL`: webhook for failed updates; must be http(s), else alerts
  are disabled.
