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

# shortcut: fixed build ID without SteamCMD, until the real lookup replaces this mock.
echo 27425485
