"""Runs scripts/test_tasks.py of the current folder, written on Linux, on Windows too.

Only the process of the tests is adapted: the tracker they try runs in its own, as it is.
"""
import os
import runpy
import shutil
import stat
import sys
import time
import unittest
from pathlib import Path

rmtree, symlink = shutil.rmtree, os.symlink


def remove(path, *args, **kwargs):
    """Windows does not delete a read-only file, such as the objects of Git, nor one an antivirus is reading."""
    for attempt in range(10):
        for folder, _, names in os.walk(path):
            for name in (os.path.join(folder, n) for n in names):
                if not os.path.islink(name):
                    os.chmod(name, stat.S_IRUSR | stat.S_IWUSR)
        try:
            return rmtree(path, *args, **kwargs)
        except PermissionError:
            if attempt == 9:
                raise
            time.sleep(0.2)


def link(*args, **kwargs):
    try:
        return symlink(*args, **kwargs)
    except OSError as error:
        if getattr(error, "winerror", None) == 1314:  # neither Developer Mode nor administrator
            raise unittest.SkipTest("symlinks unavailable") from error
        raise


def write_text(self, data, encoding=None, errors=None):
    """A test compares the hash of a text with that of the file it wrote: no CRLF."""
    with self.open("w", encoding=encoding, errors=errors, newline="\n") as handle:
        return handle.write(data)


shutil.rmtree, os.symlink, Path.write_text = remove, link, write_text
sys.argv[0] = os.path.join("scripts", "test_tasks.py")
runpy.run_path(sys.argv[0], run_name="__main__")
