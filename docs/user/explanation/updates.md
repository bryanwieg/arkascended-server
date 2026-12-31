# How Updates Work

ARK images are built on the host from Steam's current public build. No ARK
image is published or pulled; only the build recipe and the ARK-free base image
come from `ghcr.io`. Server files live inside the immutable image; only
`ShooterGame/Saved` and clusters are volumes, so rollback is a tag switch.

## Building an image

`ark-cli` builds `ark-server:<steam build id>-<recipe id>` (also tagged
`ark-server:<version>` and `ark-server:latest`). The build recipe is
pulled from `ghcr.io/bryanwieg/ark-server-recipe`: the newest one of your
`ark-cli`'s major version, so the host and the scheduler build the same image.
If the pull fails, the newest usable copy on the host is used. The recipe ID is
the recipe's hash, so changed container scripts build a new image even when ARK
hasn't updated.

- The first `start instance` builds the image if it does not exist yet and
  pins compose to `ark-server:<build-id>-<recipe-id>`. If that image already
  exists, no build happens.
- The server files are built first into their own image,
  `ark-server-files:<steam build id>-<files recipe id>`, and the server image is
  built on it. A rebuild for a new recipe on the same ARK build reuses that
  image, so it downloads nothing and copies no server files; only a new ARK
  build, a changed server-files recipe or base image, or `ARK_BUILD_NO_CACHE`
  rebuilds it.
- SteamCMD runs in a throwaway container. Its install is cached in
  `<compose dir>/.ark-manage/build/work/cache` (about 12 GB, kept), with
  SteamCMD's depot manifests, so later updates download only changed files.
- Before a build, free space in `.ark-manage` must be at least
  `ARK_BUILD_REQUIRED_FREE_GB` (default 70) GiB, minus the size of the SteamCMD cache already in `.ark-manage/build/work/cache`. A lock stops two builds from
  running at once.

The first build takes 15-25 minutes; later ones download only changed files and
are usually much shorter. An image that already exists is reused. Host, disk and network requirements:
[README](../../../README.md#prerequisites).

## Updating

`update instance` compares the instance's `io.ark.server.build_id` image label
with Steam's current public build, and its `io.ark.recipe` label with the
pulled recipe. Either difference is an update. Images built before recipe labels
existed count as a recipe change once. An image built from a newer recipe than
the pulled one is updated only for a new ARK build, with its own recipe. When that
recipe needs a newer `ark-cli`, the row is `blocked`: run `ark-cli update cli`, or
install the new major version by hand if the recipe is of one.

1. `--check` only prints the comparison table. Its `target` column shows
   Steam's build (`build <id>`): the ARK version is only known from the built
   image's `io.ark.server.version` label.
2. Without `--rollout` (same as `--restart`), it builds the new image, prints
   the table with the new version and one line per instance,
   `<instance>: <current version> -> <new version> (build <id>)`, and
   leaves compose unchanged. It prints
   `Built ark-server:<id>. Switch with: ark-cli update instance --instance <name> --rollout`.
3. With `--rollout`, for each recipe version, then each instance in name order: stop (the stop saves the
   world), create a `pre-update` backup, switch compose to the new tag, then
   start and wait until ready. Players online get a countdown
   (`SHUTDOWN_WARNING_MINUTES`, default 5) naming the update (`updating to 98.9`); see
   [Configuration](../reference/configuration.md). Each step prints one line
   (`asa1: stopping …`, `asa1: backup saved to …`, `asa1: ready`), without `-v`.

Each image is built before the instances that need it are touched, so a failed build
leaves those unchanged. Its error names the cause in one line and, when no instance
was switched yet, ends with `no instances were changed`, e.g.
`Error: server files build failed: SteamCMD download failed: state is 0x6; no instances were changed`.

## Automatic rollback

If the new image fails to start, `ark-cli` switches compose back, restores the
pre-update backup, starts the old image and records the attempt. It prints
`Update of <name> to <new> failed; rolled back to <old>: <reason>`, skips the
remaining instances and exits with code 1.

The pre-update backup is `<instance>-pre-update-<YYYYMMDD-HHMMSS>.tar.gz` in the instance's
backup directory.

## Alerts

The result of the last update attempt is stored per instance in
`<compose dir>/.ark-manage/state/updates/<instance>.json` and shown by
`check instance` as `last_update:` (and `last_update_message:`). It does not
change the exit code.

Set `ARK_UPDATE_WEBHOOK_URL` to be notified: on `build_failed`, `rolled_back`
or `rollback_failed`, `ark-cli` posts a Discord-format JSON message to that
URL. See [Configuration variables](../reference/configuration.md).

## Scheduled updates

An `update` schedule (see [Schedule updates](../how-to/schedule-backups.md#schedule-updates))
runs `update instance --rollout` inside the scheduler container, for running
targets only: stopped ones are skipped, and a run with every target stopped
records `skipped` and builds nothing. The first failure or rollback ends the
run, except for an instance that is `blocked`. The scheduler posts to `ARK_UPDATE_WEBHOOK_URL` when `enable scheduler`
was run with it set; its alerts name the scheduler container, not the host.

## Old images are removed

After `update instance`, and after every `start instance` or `restart instance`,
the CLI keeps each instance's current image, plus the `ark-server-files` image
of each kept image's ARK build, which the next build for that ARK build starts
from. During `--rollout`, the image an instance ran before (the rollback image)
is kept too, until the new image is ready; the cleanup at the end of the
rollout then removes it. Older `ark-server` images are removed; older
`ark-server-files` and base images only after `update instance`. After each build, and in this cleanup
after start and update, ark-cli removes its own build cache: the copies of the
server files and of the build upload (the build context), and the records that keep
layers of removed images on disk. A build that needs disk space does this before it
checks the free space. Other build cache on
the host is left alone, except that a large unused upload of another project's
build may go too if it was made during an ARK build or in the hour before that
build created its server-files image.

- An image a container still uses, running or stopped, keeps all its tags. This
  includes containers of other compose projects on the same host, whose images
  this project's cleanup can't otherwise tell apart from old ones.
- Only ARK images are touched; other services' images in the compose file are
  left alone, as are images pinned by digest.
- Removed images are listed (`Removed old image …`). If removal fails, the
  command prints a warning but still succeeds.

Steps: [Update your server](../how-to/update-server.md). Build pipeline:
[image build reference](../../dev/reference/image-build.md).
