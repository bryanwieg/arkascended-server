#!/usr/bin/env bash
# Print ARK's (app 2430930) public build ID as SteamCMD reports it.
# Usage, in the arkascended-steamcmd image with container/files at /src:ro:
#   bash /src/steam-build-id.sh
# It runs: steamcmd +login anonymous +app_info_update 1 +app_info_print 2430930 +quit
# and reads depots.branches.public.buildid.
# Output contract: on success exit 0 and print exactly "<digits>\n"; on failure
# exit 1 and print one reason line as the whole output. ark-cli, build.sh and
# build-image.sh read only that line, so they never parse VDF.
set -euo pipefail

app=2430930
status=0
# SteamCMD's own output is kept off stdout: the ID line must be the whole output.
info="$(steamcmd +login anonymous +app_info_update 1 +app_info_print "$app" +quit 2>&1)" || status=$?
if ((status != 0)); then
  echo "SteamCMD app_info_print failed: exit code $status" >&2
  exit 1
fi

# The VDF is mixed with SteamCMD's log lines and ANSI codes. Follow the key path from
# the app's root block: "public" also names each depot's manifests block, and other
# branches (public_test_realm) have their own buildid.
build_id="$(
  printf '%s\n' "$info" | awk -v want="$app/depots/branches/public" '
    {
      gsub(/\033\[[0-9;]*[A-Za-z]|\r/, "")
      sub(/^[ \t]+/, "")
      sub(/[ \t]+$/, "")
    }
    /^"[^"]*"$/ { pending = substr($0, 2, length($0) - 2); next }
    /^\{$/ { path[++depth] = pending; pending = ""; next }
    /^\}$/ { if (depth > 0) depth--; next }
    /^"[^"]*"[ \t]+"[^"]*"$/ {
      split($0, kv, "\"")
      at = ""
      for (i = 1; i <= depth; i++) at = at (i > 1 ? "/" : "") path[i]
      if (at == want && kv[2] == "buildid") { print kv[4]; exit }
    }
  '
)"
if [[ ! "$build_id" =~ ^[0-9]+$ ]]; then
  echo "SteamCMD printed no public build ID for app $app" >&2
  exit 1
fi
echo "$build_id"
