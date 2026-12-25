from __future__ import annotations

import re
from collections.abc import Callable
from pathlib import Path

import pytest
import yaml
from helpers.compose import pick_free_port
from helpers.web_client import daemon_host, scheduler_health
from python_on_whales import DockerClient

pytestmark = pytest.mark.container

INSTANCE = "pytest-ark-sched-svc"
SCHEDULER = "ark-scheduler"


def _create_instance(cli: Callable[..., object]) -> None:
    cli(
        "create",
        "instance",
        "--name",
        INSTANCE,
        "--server-password",
        "ServerPass123",
        "--admin-password",
        "AdminPass123",
    )


def _service_block(text: str, name: str) -> str:
    """The service's lines in the compose text, from its key to the next top-level or service key."""
    match = re.search(rf"^  {re.escape(name)}:\n(?:(?:   .*)?\n)*", text, re.MULTILINE)
    assert match, f"service {name} not found in compose file"
    return match.group(0).rstrip()


def _scheduler_service(env: dict[str, str]) -> dict | None:
    return yaml.safe_load(Path(env["COMPOSE_FILE"]).read_text())["services"].get(SCHEDULER)


def test_enable_scheduler_adds_and_starts_service(
    env: dict[str, str], cli: Callable[..., object], compose_client: DockerClient, scheduler_image: str
) -> None:
    """enable scheduler adds one labelled ark-scheduler service on the prebuilt image and starts it.

    Scenario:
        An instance is created (never started), then enable scheduler --image is run from the compose dir.

    Expected:
        - Exactly one ark-scheduler service with label ark.role: scheduler, publishing 8099:8099/tcp.
        - The instance's service block is byte-identical to before.
        - The service names exactly the --image ref, and its container is running.
        - list instances does not show ark-scheduler.
    """
    _create_instance(cli)
    compose_file = Path(env["COMPOSE_FILE"])
    instance_before = _service_block(compose_file.read_text(), INSTANCE)

    cli("enable", "scheduler", "--image", scheduler_image)

    text = compose_file.read_text()
    assert len(re.findall(rf"^  {SCHEDULER}:", text, re.MULTILINE)) == 1, text
    assert _service_block(text, INSTANCE) == instance_before
    service = _scheduler_service(env)
    assert service["labels"]["ark.role"] == "scheduler"
    assert service["ports"] == ["8099:8099/tcp"]
    assert service["image"] == scheduler_image
    containers = compose_client.compose.ps(services=[SCHEDULER])
    assert [c.state.running for c in containers] == [True], containers

    listed = cli("list", "instances")
    assert SCHEDULER not in listed.stdout + listed.stderr


def test_enable_scheduler_again_keeps_image_and_port(
    env: dict[str, str],
    cli: Callable[..., object],
    wait_for: Callable[[str, int, Callable[[], bool]], None],
    scheduler_image: str,
) -> None:
    """A second enable scheduler with the same --image builds nothing and keeps the custom health port.

    Scenario:
        enable scheduler --image <ref> --health-port <free port>, then the same without --health-port.

    Expected:
        - The second run builds no image and leaves one ark-scheduler block on the --image ref.
        - The custom port is still published, and GET /health on it answers (200 or 503).
    """
    _create_instance(cli)
    port = pick_free_port()
    cli("enable", "scheduler", "--image", scheduler_image, "--health-port", str(port))

    again = cli("enable", "scheduler", "--image", scheduler_image)

    out = again.stdout + again.stderr
    assert "Built scheduler image" not in out, out
    text = Path(env["COMPOSE_FILE"]).read_text()
    assert len(re.findall(rf"^  {SCHEDULER}:", text, re.MULTILINE)) == 1, text
    assert _scheduler_service(env)["image"] == scheduler_image
    assert _scheduler_service(env)["ports"] == [f"{port}:8099/tcp"]
    status: list[int | None] = []

    def _answers() -> bool:
        status.append(scheduler_health(env, port)[0])
        return status[-1] in (200, 503)

    wait_for(f"/health on {daemon_host(env)}:{port}", 60, _answers)


def test_disable_scheduler_removes_service(
    env: dict[str, str], cli: Callable[..., object], compose_client: DockerClient, scheduler_image: str
) -> None:
    """disable scheduler removes the service block and its container; a second run is a no-op.

    Scenario:
        enable scheduler --image, then disable scheduler twice.

    Expected:
        - The ark-scheduler block and container are gone after the first disable.
        - The second disable prints "Scheduler is not enabled".
    """
    _create_instance(cli)
    cli("enable", "scheduler", "--image", scheduler_image)
    # By label: once the block is gone, compose no longer knows the service.
    filters = [
        ("label", f"com.docker.compose.project.working_dir={Path(env['COMPOSE_FILE']).parent}"),
        ("label", f"com.docker.compose.service={SCHEDULER}"),
    ]
    assert len(compose_client.container.list(all=True, filters=filters)) == 1

    cli("disable", "scheduler")

    assert _scheduler_service(env) is None
    assert compose_client.container.list(all=True, filters=filters) == []
    again = cli("disable", "scheduler")
    assert "Scheduler is not enabled" in again.stdout + again.stderr


def test_create_schedule_warns_without_scheduler(cli: Callable[..., object]) -> None:
    """create schedule backup warns when the scheduler service is not enabled.

    Scenario:
        An instance and a backup schedule are created without enabling the scheduler.

    Expected:
        - The output warns that the scheduler service is not enabled.
    """
    _create_instance(cli)

    result = cli(
        "create",
        "schedule",
        "backup",
        "--instance",
        INSTANCE,
        "--name",
        "pytest-sched-svc",
        "--cron",
        "0 3 * * *",
        "--format",
        "tar.gz",
    )

    assert "scheduler service is not enabled" in result.stdout + result.stderr


def test_enable_scheduler_warns_about_old_schedules_file(
    cli: Callable[..., object], compose_dir: Path, scheduler_image: str
) -> None:
    """A leftover .ark-manage/schedules.yaml is not read, and enable scheduler warns about it.

    Scenario:
        An instance exists and .ark-manage/schedules.yaml holds one schedule. list schedules
        and enable scheduler --image are run.

    Expected:
        - list schedules prints `No schedules configured.`.
        - enable scheduler warns that the file is no longer read and to recreate its schedules.
    """
    _create_instance(cli)
    old = compose_dir / ".ark-manage" / "schedules.yaml"
    old.parent.mkdir(parents=True, exist_ok=True)
    old.write_text(
        "version: 1\nschedules:\n"
        f"  - name: old-nightly\n    type: backup\n    instance: {INSTANCE}\n    enabled: true\n"
        '    cron: "0 3 * * *"\n'
    )

    assert "No schedules configured." in cli("list", "schedules").stdout

    result = cli("enable", "scheduler", "--image", scheduler_image)
    assert (
        "Warning: .ark-manage/schedules.yaml is no longer read; schedules live in docker-compose.yaml under "
        "x-ark-schedules. Recreate them with 'ark-cli create schedule' and delete the file."
    ) in result.stdout + result.stderr
