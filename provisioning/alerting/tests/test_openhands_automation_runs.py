"""The OpenHands automation-run alert: any run that finished FAILED in 30 minutes."""

from conftest import load_provisioning


def _rule():
    groups = load_provisioning("openhands-automation-runs.yml")["groups"]
    assert len(groups) == 1 and len(groups[0]["rules"]) == 1
    return groups[0]["rules"][0]


def test_it_sums_failed_run_callbacks_only():
    model = _rule()["data"][0]
    assert model["datasourceUid"] == "victoriametrics"
    assert model["model"]["expr"] == (
        'sum(sum_over_time(automation_run_callbacks{run_status="FAILED"}[30m]))'
    )


def test_one_failed_run_fires_at_once_and_quiet_is_ok():
    rule = _rule()
    assert rule["uid"] == "openhands-automation-run-failed"
    assert rule["data"][1]["model"]["conditions"][0]["evaluator"] == {"type": "gt", "params": [0]}
    assert rule["for"] == "0s"
    assert rule["noDataState"] == "OK"
    assert rule["labels"] == {"severity": "warning"}
