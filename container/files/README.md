# Server files build

Downloads the ARK: Survival Ascended dedicated server (Steam app 2430930) with
SteamCMD into `$WORK_DIR/out`; it builds no image. The caller moves `out` into
the build context as `ark-files/` for the server files image build
([`dockerfile.files`](../dockerfile.files)), which copies from it; the runtime
[`dockerfile`](../dockerfile) builds on that image. Callers: [`.github/build-image.sh`](../../.github/build-image.sh)
runs `build.sh`; `update instance` (`app/pkg/ark/update/build.go`) runs
`download.sh` the same way from Go, and `steam-build-id.sh` to read the latest build ID. Cache and design: [image-build.md](../../docs/dev/reference/image-build.md#files-image).

| File | Role |
|------|------|
| `build.sh` | Builds `steamcmd.dockerfile` and runs `download.sh` in it, leaving `$WORK_DIR/out` for the caller (removed on failure). Host needs Docker or Podman. |
| `build.sh --build-id` | Only looks up and prints SteamCMD's public build ID, even when `ARK_STEAM_BUILD_ID` is set; exits 1 with the reason on stderr on failure. |
| `steam-build-id.sh` | Runs in the `arkascended-steamcmd` container; prints only the public build ID, or one reason line and exits 1. |
| `steamcmd.dockerfile` | Throwaway SteamCMD container (pinned Ubuntu 24.04, `HOME=/home/ark-user`). |
| `download.sh <work>` | Installs into `cache/ark-server` (skipped when it already has `ARK_STEAM_BUILD_ID` fully installed), then builds `out/`: `steam-client/` (kept in `cache/steam-client`) plus the server hardlinked (`cp -al`) and split into `layers/0..4`. Removes `steamclient64.dll` from `out/`. |
| `scripts/installer/ark-server-install.sh` | SteamCMD `app_update` with retry on "Missing configuration". |
| `scripts/installer/ark-split-layers.sh` | Spreads the pak files over `layers/1..4` so no layer hits GHCR's 10 GB limit. |

`build.sh` environment:

| Var | Default | Purpose |
|-----|---------|---------|
| `ARK_STEAM_BUILD_ID` | SteamCMD's public build | ARK's latest public build ID, the build to download; `download.sh` fails if Steam serves another. Unset: `steam-build-id.sh` looks it up. Set to all digits: used with no lookup (the download still runs SteamCMD). Any other value is rejected. |
| `ARK_BUILD_NO_CACHE` | none | Any value runs SteamCMD (with `validate`) even when `cache/` already has the build. |
| `CONTAINER_RUNTIME` | `docker` | `docker` or `podman`. |
| `WORK_DIR` | `container/files/work` | `cache/` (~12 GB SteamCMD install, kept) and `out/` (rebuilt each run; the caller moves or removes it). |
| `STEAMCMD_DOCKER_OPTS` | none | Extra `run` options for the SteamCMD container, e.g. `--security-opt seccomp=unconfined`. |
