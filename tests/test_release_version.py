"""Outcome test for the release version rules (.github/release-version.py)."""

from __future__ import annotations

import os
import subprocess
import sys
from collections.abc import Callable
from pathlib import Path

import pytest

pytestmark = pytest.mark.unit

SCRIPT = Path(__file__).resolve().parents[1] / ".github" / "release-version.py"


def run(*args: str, cwd: Path | None = None) -> subprocess.CompletedProcess[str]:
    return subprocess.run([sys.executable, str(SCRIPT), *args], cwd=cwd, capture_output=True, text=True, check=False)


def next_version(title: str, tag: str = "cli-v0.11.0") -> str:
    result = run("next", "--title", title, "--latest-tag", tag)
    assert result.returncode == 0, result.stderr
    return result.stdout.strip()


def check(tmp_path: Path, title: str, body: str, tag: str = "cli-v0.11.0") -> subprocess.CompletedProcess[str]:
    body_file = tmp_path / "body.md"
    body_file.write_text(body)
    return run("check", "--title", title, "--body-file", str(body_file), "--latest-tag", tag)


def _assert_release_descriptions(tmp_path: Path) -> None:
    good = {
        ("feat: x", "Summary.\n\nRelease: 0.12.0\n"),
        ("fix: x", "Release: 0.11.1"),
        ("ci: x", "No release here."),
        ("feat(web): x", ""),
        ("feat!: x", "Release: 1.0.0"),
        ("fix(cli)!: x", "Release: 0.12.0"),
    }
    for title, body in good:
        result = check(tmp_path, title, body)
        assert result.returncode == 0, (title, result.stderr)
    bad = {
        ("feat: x", "Release: 0.11.1", "cli-v0.11.0", "Release: 0.12.0"),
        ("feat: x", "", "cli-v0.11.0", "Release: 0.12.0"),
        ("ci: x", "Release: 0.11.1", "cli-v0.11.0", "no Release: line"),
        ("Add a thing", "", "cli-v0.11.0", "Conventional Commit"),
        ("fix: x", "Release: 0.11.1\nRelease: 0.11.1", "cli-v0.11.0", "at most one"),
        ("fix: x", "Release: v0.11.1", "cli-v0.11.0", "malformed"),
        ("feat: x", "Release: 1.0.0", "cli-v0.11.0", "Release: 0.12.0"),
        ("feat!: x", "Release: 2.0.0", "cli-v0.11.0", "Release: 0.12.0"),
        ("feat!: x", "", "cli-v0.11.0", "Release: 0.12.0"),
        ("feat(web)!: x", "Release: 1.0.0", "cli-v0.11.0", "no Release: line"),
        ("feat!: x", "Release: 1.0.0", "cli-v1.4.2", "Release: 2.0.0"),
    }
    for title, body, tag, reason in bad:
        result = check(tmp_path, title, body, tag)
        assert result.returncode == 1, (title, body, tag)
        assert reason in result.stderr, (title, body, tag, result.stderr)

    (tmp_path / "body.md").write_text("Release: 1.2\n")
    assert run("parse", "--body-file", str(tmp_path / "body.md")).returncode == 1
    (tmp_path / "body.md").write_text("Release: 0.12.0\n")
    assert run("parse", "--body-file", str(tmp_path / "body.md")).stdout == "0.12.0\n"


def _assert_git_tag_commands(repo: Path, run_cmd: Callable[..., subprocess.CompletedProcess[str]]) -> None:
    env = os.environ.copy()
    run_cmd(["git", "init", "-q"], cwd=repo, env=env)
    assert run("latest", cwd=repo).returncode == 1
    run_cmd(
        ["git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "c"],
        cwd=repo,
        env=env,
    )
    for tag in ("cli-v0.9.0", "cli-v0.11.0", "cli-v0.10.0"):
        run_cmd(["git", "tag", tag], cwd=repo, env=env)
    assert run("latest", cwd=repo).stdout == "cli-v0.11.0\n"

    for tag in ("cli-v1.0.0", "cli-v1.0.1", "cli-v1.9.0", "cli-v1.10.0", "cli-v2.0.0"):
        run_cmd(["git", "tag", tag], cwd=repo, env=env)
    expected = {
        "cli-v1.0.0": "1.0.0\n",
        "cli-v1.0.1": "1.0.1\n1.0\n",
        "cli-v1.9.0": "1.9.0\n1.9\n",
        "cli-v1.10.0": "1.10.0\n1.10\n1\n",
    }
    for tag, names in expected.items():
        assert run("image-tags", "--tag", tag, cwd=repo).stdout == names, tag
    result = run("image-tags", "--tag", "v1.0.0", cwd=repo)
    assert (result.returncode, result.stdout) == (1, "")
    assert "'v1.0.0' is not cli-vX.Y.Z" in result.stderr


def _assert_next_versions() -> None:
    assert next_version("feat: x") == "0.12.0"
    assert next_version("feat(cli): x") == "0.12.0"
    for kind in ("fix", "perf", "revert", "deps", "build"):
        assert next_version(f"{kind}: x") == "0.11.1", kind
    assert next_version("build(deps): x") == "0.11.1"
    assert next_version("fix(cli)!: x") == "0.12.0"
    assert next_version("feat!: x", "cli-v1.4.2") == "2.0.0"
    for title in ("ci: x", "chore(deps): x", "docs: x", "feat(web): x", "Add a thing"):
        assert next_version(title) == "", title


def test_release_version_rules(tmp_path: Path, run_cmd: Callable[..., subprocess.CompletedProcess[str]]) -> None:
    _assert_next_versions()
    _assert_release_descriptions(tmp_path)
    repo = tmp_path / "repo"
    repo.mkdir()
    _assert_git_tag_commands(repo, run_cmd)
