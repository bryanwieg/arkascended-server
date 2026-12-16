# Update Your Server

Background: [How updates work](../explanation/updates.md).

`--instance` defaults to `all`.

```sh
ark-cli update instance --check                          # compare only, change nothing
ark-cli update instance --instance my-server             # build the new image; compose unchanged
ark-cli update instance --instance my-server --rollout   # build if needed, then switch
```

`--rollout` and `--restart` are the same flag. Per instance, in name order:
stop (saves), `pre-update` backup, switch image, start, wait for ready. On
failure the instance is rolled back and restored, the remaining instances are
skipped, and the exit code is 1.

The build needs `ARK_BUILD_REQUIRED_FREE_GB` (default 70) GiB free, minus the size of the SteamCMD cache already in `.ark-manage/build/work/cache`.

The latest ARK build ID is SteamCMD's public build, or
[`ARK_STEAM_BUILD_ID`](../reference/configuration.md) when set.

To update on a schedule, see [Schedule updates](schedule-backups.md#schedule-updates).

## After an update

- `ark-cli check instance --instance my-server` shows `last_update:`.
- Set `ARK_UPDATE_WEBHOOK_URL` for failure alerts
  ([Configuration variables](../reference/configuration.md)).
- `ark-cli -v update instance ...` logs the SteamCMD build ID lookup, label
  comparison and build output.
