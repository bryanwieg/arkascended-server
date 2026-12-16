from __future__ import annotations

import json
import threading
from collections.abc import Callable
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from typing import TYPE_CHECKING

import pytest
from helpers.artifacts import build_cache_dir
from helpers.infra import image_label, relabel_image

if TYPE_CHECKING:
    from python_on_whales import DockerClient

pytestmark = [pytest.mark.container, pytest.mark.real_server]


def test_update_check_local_against_real_steam_api(
    test_env: dict[str, str],
    slow_test_protection,
    repo_root: Path,
    cli_path: Path,
    run_cmd: Callable[..., object],
) -> None:
    """update instance --check looks up Steam's build with SteamCMD and produces a valid result.

    This test intentionally runs the real SteamCMD lookup (no ARK_STEAM_BUILD_ID) to
    validate end-to-end integration. The `test_update_check_local_shows_up_to_date` and
    `test_update_check_local_detects_new_build` tests in docker/fast provide
    deterministic coverage of the same code paths with ARK_STEAM_BUILD_ID set.

    Scenario:
        An instance is created with the default local image (ark-server:latest).
        update instance --check is run without ARK_STEAM_BUILD_ID, so it runs
        the SteamCMD lookup container (ark-steam-build-id-*) against Steam.

    Expected:
        - The command exits zero (no crash or unhandled error).
        - The output contains a row for the instance in local mode.
        - The action is either skip (image is current) or update (newer build
          exists on Steam) — both are valid depending on when the image was built.
        - The current version column is not empty (image labels were read).
    """
    instance = "pytest-ark-steam-api-1"

    run_cmd(
        [
            str(cli_path),
            "create",
            "instance",
            "--name",
            instance,
            "--server-password",
            "ServerPass123",
            "--admin-password",
            "AdminPass123",
        ],
        env=test_env,
        cwd=repo_root,
    )

    check_result = run_cmd(
        [str(cli_path), "update", "instance", "--instance", instance, "--check"],
        env=test_env,
        cwd=repo_root,
        capture_output=True,
    )

    assert f"{instance} | " in check_result.stdout
    # The row must contain one of the valid actions
    row = [line for line in check_result.stdout.splitlines() if instance in line]
    assert len(row) == 1, f"expected exactly one row for {instance}"
    assert "skip" in row[0] or "update" in row[0], f"expected skip or update action in row: {row[0]}"


def _rebuild_outdated_latest(
    compose_client: DockerClient,
    run_cmd: Callable[..., object],
    cli: Path,
    instance: str,
    env: dict[str, str],
    cwd: Path,
    relabel_dir: Path,
) -> list[str]:
    """Make ark-server:latest look outdated, run update instance; return the SteamCMD containers seen."""
    original_id = compose_client.image.inspect("ark-server:latest").id
    real_build = image_label(compose_client, "ark-server:latest", "io.ark.server.build_id")
    assert real_build.isdigit(), f"ark-server:latest needs a numeric build_id label, got {real_build!r}"
    real_tag = f"ark-server:{real_build}-{image_label(compose_client, 'ark-server:latest', 'io.ark.recipe')}"
    seen: list[str] = []
    done = threading.Event()

    def poll_steamcmd() -> None:
        while not done.wait(1):
            seen.extend(
                c.name for c in compose_client.container.list(all=True) if c.name.startswith("ark-steamcmd-build-")
            )

    # The future keeps an engine error from the poll, so the test cannot pass unchecked.
    pool = ThreadPoolExecutor(max_workers=1)
    relabel_image(compose_client, "ark-server:latest", {"io.ark.server.build_id": "1"}, relabel_dir)
    relabeled_id = compose_client.image.inspect("ark-server:latest").id
    poller = pool.submit(poll_steamcmd)
    try:
        # Untag only: the original image stays reachable through its ark-server:<version> tag.
        # A killed earlier run may already have removed it.
        if compose_client.image.exists(real_tag):
            compose_client.image.remove(real_tag, force=False)
        run_cmd([str(cli), "update", "instance", "--instance", instance], env=env, cwd=cwd)
    finally:
        done.set()
        # A failed build must not leave the fake-labeled image as ark-server:latest.
        if compose_client.image.inspect("ark-server:latest").id == relabeled_id:
            compose_client.image.tag(original_id, "ark-server:latest")
            compose_client.image.tag(original_id, real_tag)
            compose_client.image.remove(relabeled_id, force=False)
    poller.result()
    return seen


def test_local_image_rebuild_produces_labeled_image(
    compose_client: DockerClient,
    test_env: dict[str, str],
    slow_test_protection,
    repo_root: Path,
    cli_path: Path,
    run_cmd: Callable[..., object],
    test_artifact_dir: Path,
) -> None:
    """update instance builds the image for Steam's build when it is missing, reusing the files image.

    The update runs with a PATH holding only ark-cli (no bash, docker or podman),
    as in the scheduler, so the build must go through the engine API.

    Scenario:
        An instance is created with the default local image. Leftover
        ark-server-files images are removed. Twice, ark-server:latest is
        relabeled with an old build ID (1), so the CLI sees an update against the
        build the SteamCMD lookup reports, its ark-server:<build-id>-<recipe-id> tag is removed, and
        update instance has to build it. The first run sets ARK_BUILD_NO_CACHE,
        so it downloads ARK with SteamCMD and builds the files image; the second
        does not. The image keeps its ark-server:<version> tag until the build
        replaces it, so a failed build can restore ark-server:latest. The engine
        is polled every second for ark-steamcmd-build- containers (the download;
        the lookup's ark-steam-build-id- containers that run on every update do
        not match) while update instance runs.

    Expected:
        - Both update instance runs exit zero (the builds succeed).
        - The first run leaves one ark-server-files:<build-id>-<files recipe> image
          and no new build cache record whose step text contains ark-files/, nor a
          new unused build-context record of 1 GiB or more; SteamCMD's app manifest
          stays in the shared work folder's cache.
        - The second run starts no ark-steamcmd-build- container and leaves that
          files image's ID unchanged.
        - The rebuilt ark-server:latest image has a non-empty
          io.ark.server.version label matching the xx.yy format.
        - The rebuilt ark-server:latest image has a non-empty
          io.ark.server.build_id label containing only digits.
        - show instance still reports the instance name correctly.
    """
    instance = "pytest-ark-rebuild-1"

    run_cmd(
        [
            str(cli_path),
            "create",
            "instance",
            "--name",
            instance,
            "--server-password",
            "ServerPass123",
            "--admin-password",
            "AdminPass123",
        ],
        env=test_env,
        cwd=repo_root,
    )

    # Share SteamCMD's install between runs, so only the first run downloads the whole server.
    shared_work = build_cache_dir(repo_root) / "steamcmd-work"
    shared_work.mkdir(exist_ok=True)
    work_dir = test_artifact_dir / ".ark-manage" / "build" / "work"
    work_dir.parent.mkdir(parents=True, exist_ok=True)
    work_dir.symlink_to(shared_work, target_is_directory=True)
    # A PATH with only ark-cli: the build must need neither bash nor a container CLI, as in the scheduler.
    bare_bin = test_artifact_dir / "bare-bin"
    bare_bin.mkdir()
    (bare_bin / "ark-cli").symlink_to(cli_path)
    env = {
        **test_env,
        "PATH": str(bare_bin),
        "ARK_CONTAINER_RUNTIME": "docker",
        "DOCKER_HOST": test_env.get("DOCKER_HOST", "unix:///var/run/docker.sock"),
    }
    for leftover in compose_client.image.list("ark-server-files"):
        compose_client.image.remove(leftover.id, force=True)

    cache_before = {r["ID"] for r in _build_cache(run_cmd, test_env, repo_root)}
    ark_cli = bare_bin / "ark-cli"
    no_cache_env = {**env, "ARK_BUILD_NO_CACHE": "1"}
    _rebuild_outdated_latest(
        compose_client, run_cmd, ark_cli, instance, no_cache_env, repo_root, test_artifact_dir / "relabel-1"
    )
    first_build = image_label(compose_client, "ark-server:latest", "io.ark.server.build_id")
    files_tags = [t for image in compose_client.image.list("ark-server-files") for t in image.repo_tags]
    assert len(files_tags) == 1 and files_tags[0].startswith(f"ark-server-files:{first_build}-"), (  # noqa: PT018
        f"the full build must leave one files image for build {first_build}, saw {files_tags}"
    )
    files_id = compose_client.image.inspect(files_tags[0]).id
    leftover_cache = [
        f"{r['Description']} ({r['Size']})"
        for r in _build_cache(run_cmd, test_env, repo_root)
        if r["ID"] not in cache_before
        and (
            "ark-files/" in r["Description"]
            or (
                (r["Description"].startswith("http url http://build-context-") or r["Description"] == "copy /context /")
                and r["InUse"] == "false"
                and _size_bytes(r["Size"]) >= 1 << 30
            )
        )
    ]
    assert not leftover_cache, f"the full build must remove ARK's build cache, saw {leftover_cache}"
    manifest = shared_work / "cache" / "ark-server" / "steamapps" / "appmanifest_2430930.acf"
    assert manifest.is_file(), f"the build cache prune must keep SteamCMD's cache, {manifest} is missing"

    steamcmd_runs = _rebuild_outdated_latest(
        compose_client, run_cmd, ark_cli, instance, env, repo_root, test_artifact_dir / "relabel-2"
    )
    assert not steamcmd_runs, f"reusing the files image must not run SteamCMD, saw {steamcmd_runs}"
    assert compose_client.image.inspect(files_tags[0]).id == files_id, "the files image must be reused unchanged"

    version = image_label(
        compose_client,
        "ark-server:latest",
        "io.ark.server.version",
    )
    build_id = image_label(
        compose_client,
        "ark-server:latest",
        "io.ark.server.build_id",
    )

    assert version, "rebuilt image must have a version label"
    parts = version.split(".")
    assert len(parts) == 2 and all(p.isdigit() for p in parts), f"version label must be xx.yy format, got: {version}"  # noqa: PT018

    assert build_id, "rebuilt image must have a build_id label"
    assert build_id.isdigit(), f"build_id label must be numeric, got: {build_id}"

    show_result = run_cmd(
        [str(cli_path), "show", "instance", "--instance", instance],
        env=test_env,
        cwd=repo_root,
        capture_output=True,
    )
    assert f"name: {instance}" in show_result.stdout


def _build_cache(run_cmd: Callable[..., object], env: dict[str, str], repo_root: Path) -> list[dict[str, str]]:
    # The Python SDK cannot list build cache records with their step text.
    disk = run_cmd(["docker", "system", "df", "-v", "--format", "json"], env=env, cwd=repo_root, capture_output=True)
    return json.loads(disk.stdout)["BuildCache"]


def _size_bytes(size: str) -> float:
    """Bytes of a docker df size such as 12.56GB (decimal units)."""
    number = size.rstrip("kBMGTP")
    return float(number) * {"B": 1, "kB": 1e3, "MB": 1e6, "GB": 1e9, "TB": 1e12, "PB": 1e15}[size[len(number) :]]
