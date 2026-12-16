"""steam-build-id.sh reads ARK's public build ID from SteamCMD's app_info_print output."""

from __future__ import annotations

import os
import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[3]
SCRIPT = ROOT / "container/files/steam-build-id.sh"
APP_INFO = (ROOT / "tests/fixtures/steamcmd/app_info_2430930.txt").read_text()
# VDF keys have no fixed order: another branch's buildid may come before public's.
OTHER_BRANCH_FIRST = """\
"2430930"
{
\t"depots"
\t{
\t\t"branches"
\t\t{
\t\t\t"public_test_realm"
\t\t\t{
\t\t\t\t"buildid"\t\t"26164521"
\t\t\t}
\t\t\t"public"
\t\t\t{
\t\t\t\t"buildid"\t\t"27425485"
\t\t\t}
\t\t}
\t}
}
"""


@pytest.mark.parametrize(
    ("app_info", "steamcmd_status", "returncode", "stdout"),
    [
        pytest.param(APP_INFO, 0, 0, "27425485\n", id="real-output"),
        pytest.param(OTHER_BRANCH_FIRST, 0, 0, "27425485\n", id="other-branch-first"),
        pytest.param(APP_INFO, 8, 1, "", id="steamcmd-failed"),
    ],
)
def test_script_prints_only_the_public_build_id(tmp_path, app_info, steamcmd_status, returncode, stdout):
    (tmp_path / "app_info.txt").write_text(app_info)
    steamcmd = tmp_path / "steamcmd"
    steamcmd.write_text(f'#!/bin/sh\ncat "{tmp_path}/app_info.txt"\nexit {steamcmd_status}\n')
    steamcmd.chmod(0o755)

    result = subprocess.run(
        ["bash", str(SCRIPT)],
        env={**os.environ, "PATH": f"{tmp_path}{os.pathsep}{os.environ['PATH']}"},
        capture_output=True,
        text=True,
        timeout=30,
        check=False,
    )

    assert result.returncode == returncode, result.stderr
    assert result.stdout == stdout
