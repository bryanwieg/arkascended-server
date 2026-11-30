#!/usr/bin/env bash
# Download the ARK server with SteamCMD and lay it out for the dockerfile:
#   <work>/cache/ark-server  persistent SteamCMD install; later runs download only changed files
#   <work>/cache/depotcache  SteamCMD's depot manifests; an update needs the installed build's
#                            (Steam refuses old manifests to anonymous logins: "state is 0x6")
#   <work>/cache/steam-client SteamCMD's client files from the last download; seeded
#                            into its home so SteamCMD doesn't download itself again
#   <work>/out/steam-client  those client files (Proton needs them at runtime)
#   <work>/out/layers/0..4   the server, split by ark-split-layers.sh
# out/ holds hardlinks into cache/, so it costs no extra disk. Hardlinks can't cross
# mount points, so cache/ and out/ sit under one mount (<work>).
# build.sh runs this inside the steamcmd.dockerfile container.
# Set ARK_STEAM_BUILD_ID to fail if Steam serves another build. When cache/ already has
# that build fully installed, SteamCMD is skipped (a validate reads all ~12 GB and
# downloads nothing); ARK_BUILD_NO_CACHE (any value) forces it.
set -euo pipefail

work="$(realpath -m "${1:-work}")"
scripts="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/scripts/installer"
cache="$work/cache/ark-server"
out="$work/out"

client="$work/cache/steam-client"
manifest="$cache/steamapps/appmanifest_2430930.acf"
acf() { awk -F'"' -v key="$1" '$2 == key {print $4; exit}' "$manifest" 2>/dev/null; }
# StateFlags 4: fully installed, so an interrupted or failed update is never skipped.
if [[ -z "${ARK_BUILD_NO_CACHE:-}" && "${ARK_STEAM_BUILD_ID:-}" =~ ^[0-9]+$ && -d "$client" ]] &&
  [[ "$(acf buildid)" == "$ARK_STEAM_BUILD_ID" && "$(acf StateFlags)" == 4 ]]; then
  echo "The SteamCMD cache already has ARK build $ARK_STEAM_BUILD_ID; skipping the SteamCMD download."
else
  # SteamCMD's client files land in $HOME/.local/share/Steam. steamcmd.dockerfile
  # sets HOME to the runtime image's home, so recorded paths match it.
  mkdir -p "$cache" "$HOME/.local/share/Steam"
  # SteamCMD updates its own client in there; starting from the last run's copy
  # skips that download (~40 MB) unless Steam has published a newer client.
  [[ -d "$client" ]] && cp -a "$client/." "$HOME/.local/share/Steam/"
  depots="$work/cache/depotcache"
  steam_depots="$HOME/.local/share/Steam/depotcache"
  mkdir -p "$depots" "$steam_depots"
  cp -a "$depots/." "$steam_depots/"
  # ark-cli reads the install script's one-line failure reason from here.
  export ARK_FAILURE_FILE="$work/failure"
  rm -f "$ARK_FAILURE_FILE"
  ARK_INSTALL_DIR="$cache" bash "$scripts/ark-server-install.sh"
  # Keep the manifests (the image still gets its own copy below); swap in whole so a failed copy keeps the old set.
  rm -rf "$depots.new"
  cp -a "$steam_depots" "$depots.new"
  rm -rf "$depots"
  mv "$depots.new" "$depots"
  # Keep the client files for a skipped run; swapped in whole like the manifests.
  rm -rf "$client.new"
  cp -a "$HOME/.local/share/Steam" "$client.new"
  rm -rf "$client"
  mv "$client.new" "$client"
fi

rm -rf "$out"
mkdir -p "$out"
cp -al "$client" "$out/steam-client"
cp -al "$cache" "$out/ark-server"
# Removing the link in out/ leaves the cached file for the next validate.
rm -f "$out/ark-server/ShooterGame/Binaries/Win64/steamclient64.dll"
bash "$scripts/ark-split-layers.sh" "$out/ark-server" "$out/layers" 4
