"""The OpenHands event-delivery alert: any refused webhook delivery in five minutes."""

from conftest import load_provisioning


def _rule():
    groups = load_provisioning("openhands-event-delivery.yml")["groups"]
    assert len(groups) == 1 and len(groups[0]["rules"]) == 1
    return groups[0]["rules"][0]


def test_it_counts_refused_deliveries_on_the_events_service_only():
    model = _rule()["data"][0]
    assert model["datasourceUid"] == "prometheus"
    expr = model["model"]["expr"]
    assert 'service="openhands-events@file"' in expr
    assert 'code=~"4..|5.."' in expr
    assert expr.endswith("[5m]))")


def test_one_refused_delivery_fires_at_once_and_quiet_is_ok():
    rule = _rule()
    assert rule["data"][1]["model"]["conditions"][0]["evaluator"] == {"type": "gt", "params": [0]}
    assert rule["for"] == "0s"
    assert rule["noDataState"] == "OK"
    assert rule["labels"] == {"severity": "warning"}
