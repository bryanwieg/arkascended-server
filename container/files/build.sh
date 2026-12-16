#!/usr/bin/env bash
# Download the ARK server files with only Docker (or Podman) installed: SteamCMD
# runs in a throwaway container (download.sh) and writes $WORK_DIR/out
# (steam-client, layers/0..4). The caller owns out afterwards; it is removed on failure.
#
# Usage: ./build.sh [--build-id]
#   --build-id            only print Steam's current public ARK build ID, as SteamCMD
#                         reports it (steam-build-id.sh), and exit
# Env:
#   ARK_STEAM_BUILD_ID    build to download; default: the --build-id lookup
#   STEAMCMD_DOCKER_OPTS  extra options for the SteamCMD container, e.g.
#                         "--security-opt seccomp=unconfined" where Docker's default
#                         seccomp profile blocks SteamCMD (GitHub-hosted runners)
#   CONTAINER_RUNTIME     docker (default) or podman
#   ARK_DEPOTCACHE_SEED_IMAGE  image to take SteamCMD's depot manifests from when work/cache
#                         has none yet (caches from before they were kept); default
#                         ark-server:latest, skipped when it doesn't exist
#   ARK_BUILD_NO_CACHE    any value runs SteamCMD even when work/cache has the build
#   WORK_DIR              work folder; default ./work. work/cache keeps the SteamCMD
#                         install (about 12 GB) so later builds download only changed
#                         files; work/out is rebuilt each run
set -euo pipefail

if [[ $# -gt 1 || ( $# -eq 1 && "$1" != --build-id ) ]]; then
  echo "usage: $0 [--build-id]" >&2
  exit 2
fi
root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
rt="${CONTAINER_RUNTIME:-docker}"
work="$(realpath -m "${WORK_DIR:-$root/work}")"

# Download files must end up owned by the caller. Rootless engines map container
# root to the caller; rootful ones need the caller's IDs passed in.
user=(--user "$(id -u):$(id -g)")
if [[ "$rt" == podman ]]; then
  [[ "$(podman info --format '{{.Host.Security.Rootless}}')" == true ]] && user=()
elif docker info --format '{{.SecurityOptions}}' | grep -q rootless; then
  user=()
fi

"$rt" build -q -f "$root/steamcmd.dockerfile" -t arkascended-steamcmd "$root/scripts" >/dev/null
# shellcheck disable=SC2086 # STEAMCMD_DOCKER_OPTS holds separate options
lookup_build_id() {
  "$rt" run --rm ${STEAMCMD_DOCKER_OPTS:-} "${user[@]}" -v "$root:/src:ro" \
    arkascended-steamcmd bash /src/steam-build-id.sh || exit 1
}
if [[ $# -eq 1 ]]; then
  lookup_build_id
  exit 0
fi
build_id="${ARK_STEAM_BUILD_ID:-}"
if [[ -z "$build_id" ]]; then
  build_id="$(lookup_build_id)" || exit 1
fi
if [[ ! "$build_id" =~ ^[0-9]+$ ]]; then
  echo "invalid ARK build ID: '$build_id'" >&2
  exit 1
fi
mkdir -p "$work/cache"
# A cache from before depotcache was kept: seed it from the last image, which has the
# installed build's manifest. Without it SteamCMD can only update with the 0x6 fallback.
seed="${ARK_DEPOTCACHE_SEED_IMAGE:-ark-server:latest}"
if [[ ! -d "$work/cache/depotcache" ]] && "$rt" image inspect "$seed" >/dev/null 2>&1; then
  seed_id="$("$rt" create "$seed")"
  if "$rt" cp "$seed_id:/home/ark-user/.local/share/Steam/depotcache" "$work/cache/depotcache"; then
    echo "Seeded the SteamCMD depot cache from $seed."
  else
    echo "Warning: could not copy the depot cache from $seed; this update may need the full validate." >&2
  fi
  "$rt" rm "$seed_id" >/dev/null
fi
# shellcheck disable=SC2086 # STEAMCMD_DOCKER_OPTS holds separate options
if ! "$rt" run --rm ${STEAMCMD_DOCKER_OPTS:-} "${user[@]}" \
  -e ARK_STEAM_BUILD_ID="$build_id" \
  -e ARK_BUILD_NO_CACHE="${ARK_BUILD_NO_CACHE:-}" \
  -v "$root:/src:ro" -v "$work:/work" \
  arkascended-steamcmd bash /src/download.sh /work; then
  rm -rf "$work/out"
  exit 1
fi
echo "Downloaded ARK build $build_id to $work/out"
