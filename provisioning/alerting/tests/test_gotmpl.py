"""Execute the Go behavior tests for the provisioned Slack templates."""

from pathlib import Path
import shutil
import subprocess

import pytest


GOTMPL = Path(__file__).parent / "gotmpl"


def test_grafana_templates_render_with_go():
    go = shutil.which("go")
    if go is None:
        pytest.skip("Go is not installed")

    result = subprocess.run(
        [go, "test", "./..."],
        cwd=GOTMPL,
        capture_output=True,
        text=True,
        check=False,
    )

    assert result.returncode == 0, result.stdout + result.stderr
