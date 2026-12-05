"""The instance backup archives a copy of Saved taken while no save writes it."""

from __future__ import annotations

import importlib
import shutil
import sqlite3
import sys
from collections import namedtuple
from pathlib import Path

import pytest

pytestmark = [pytest.mark.unit]


@pytest.fixture(name="main_mod")
def main_mod_fixture(monkeypatch, tmp_path: Path):
    runtime_dir = str(Path(__file__).resolve().parents[3] / "container/scripts/runtime")
    if runtime_dir not in sys.path:
        sys.path.insert(0, runtime_dir)
    mod = importlib.import_module("ark_backup.main")
    saved = tmp_path / "Saved"
    (saved / "SavedArks" / "Map_WP").mkdir(parents=True)
    with sqlite3.connect(saved / "SavedArks" / "Map_WP" / "Map_WP.ark") as conn:
        conn.execute("CREATE TABLE t (x)")
    (saved / "Logs").mkdir()
    (saved / "Logs" / "ShooterGame.log").write_text("log")
    (saved / "clusters").mkdir()
    (saved / "clusters" / "transfer").write_text("cluster")
    monkeypatch.setattr(mod, "SAVED_DIR", saved)
    monkeypatch.setattr(mod, "wait_for_saves_settled", lambda *_: True)
    return mod


def test_copy_matches_the_saves_without_excluded_dirs(main_mod, tmp_path: Path) -> None:
    """A quiet copy holds the saves, leaves out Logs/ and clusters/, and passes the SQLite check."""
    copy = tmp_path / "copy"
    assert main_mod.copy_saved_dir(copy) is True
    assert (copy / "SavedArks" / "Map_WP" / "Map_WP.ark").is_file()
    assert not (copy / "Logs").exists()
    assert not (copy / "clusters").exists()
    assert main_mod.copied_saves_valid(copy) is True


def test_save_during_the_copy_is_waited_out_and_copied_again(main_mod, monkeypatch, tmp_path: Path) -> None:
    """An autosave landing mid-copy discards that copy; the copy after it settles holds the new save."""
    real_copytree = shutil.copytree
    calls = []

    def copytree_with_autosave(src, dst, *args, **kwargs):
        real_copytree(src, dst, *args, **kwargs)
        if Path(src) != main_mod.SAVED_DIR:
            return  # copytree's own recursion
        calls.append(dst)
        if len(calls) == 1:
            (main_mod.SAVED_DIR / "SavedArks" / "Map_WP" / "Map_WP_rotated.arkrbf").write_text("autosave")

    monkeypatch.setattr(main_mod.shutil, "copytree", copytree_with_autosave)
    copy = tmp_path / "copy"
    assert main_mod.copy_saved_dir(copy) is True
    assert len(calls) == 2
    assert (copy / "SavedArks" / "Map_WP" / "Map_WP_rotated.arkrbf").read_text() == "autosave"


def test_saves_that_keep_changing_fail_the_copy(main_mod, monkeypatch, tmp_path: Path) -> None:
    """A save landing in both copies fails instead of archiving a mixed copy."""
    real_copytree = shutil.copytree

    def copytree_always_changing(src, dst, *args, **kwargs):
        real_copytree(src, dst, *args, **kwargs)
        ark = main_mod.SAVED_DIR / "SavedArks" / "Map_WP" / "Map_WP.ark"
        ark.write_bytes(ark.read_bytes() + b"x")

    monkeypatch.setattr(main_mod.shutil, "copytree", copytree_always_changing)
    assert main_mod.copy_saved_dir(tmp_path / "copy") is False


def test_too_little_free_space_fails_before_copying(main_mod, monkeypatch, tmp_path: Path) -> None:
    """The copy is refused up front when it would not fit."""
    usage = namedtuple("usage", "total used free")
    monkeypatch.setattr(main_mod.shutil, "disk_usage", lambda _: usage(0, 0, 0))
    copy = tmp_path / "copy"
    assert main_mod.copy_saved_dir(copy) is False
    assert not copy.exists()


def test_corrupt_copied_save_is_not_archived(main_mod, tmp_path: Path) -> None:
    """A copied .ark that fails SQLite quick_check fails the copy check."""
    copy = tmp_path / "copy"
    assert main_mod.copy_saved_dir(copy) is True
    (copy / "SavedArks" / "Map_WP" / "Map_WP.ark").write_bytes(b"not a sqlite database" * 100)
    assert main_mod.copied_saves_valid(copy) is False
