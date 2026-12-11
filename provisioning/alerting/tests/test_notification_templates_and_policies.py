"""The shared Slack templates and notification policy are file-provisioned."""

import re

from conftest import ALERTING, load_provisioning


EXPECTED_TEMPLATES = {
    "homelab.num",
    "homelab.host",
    "homelab.line",
    "homelab.hosts",
    "homelab.link",
    "homelab.slack.title",
    "homelab.slack.text",
}


def test_notification_templates_parse_and_define_all_shared_templates():
    provisioning = load_provisioning("critical-slack-contact-point.yml")

    assert provisioning["apiVersion"] == 1
    assert len(provisioning["templates"]) == 1
    template = provisioning["templates"][0]["template"]
    assert "${" not in template
    names = re.findall(r'{{-?\s*define\s+"([^"]+)"', template)

    assert len(names) == len(EXPECTED_TEMPLATES)
    assert set(names) == EXPECTED_TEMPLATES


def test_critical_slack_receivers_reference_shared_title_and_text_templates():
    provisioning = load_provisioning("critical-slack-contact-point.yml")
    receivers = {
        receiver["uid"]: receiver
        for contact_point in provisioning["contactPoints"]
        for receiver in contact_point["receivers"]
    }

    for receiver_uid in ("critical-slack", "critical-slack-underuse"):
        settings = receivers[receiver_uid]["settings"]
        assert settings["title"] == '{{ template "homelab.slack.title" . }}'
        assert settings["text"] == '{{ template "homelab.slack.text" . }}'


def route_with_severity_matcher(routes, severity):
    matches = [
        (route, matcher)
        for route in routes
        for matcher in route["object_matchers"]
        if matcher[2] == severity
    ]
    assert len(matches) == 1, matches
    route, matcher = matches[0]
    assert matcher[0] == "severity"
    assert matcher[1] == "="
    assert matcher[2] == severity
    return route


def test_notification_policy_grouping_and_intervals():
    provisioning = load_provisioning("notification-policies.yml")
    root_policy = provisioning["policies"][0]
    routes = root_policy["routes"]

    assert len(routes) == 1
    critical_route = route_with_severity_matcher(routes, "critical")

    assert root_policy["receiver"] == "cribl-alerts"
    assert root_policy["group_by"] == ["alertname", "grafana_folder"]
    assert root_policy["group_wait"] == "30s"
    assert root_policy["group_interval"] == "1h"
    assert root_policy["repeat_interval"] == "24h"

    assert critical_route["receiver"] == "critical-slack"
    assert critical_route["object_matchers"] == [["severity", "=", "critical"]]
    assert critical_route["group_interval"] == "15m"
    assert critical_route["repeat_interval"] == "4h"
    assert "group_by" not in critical_route
    assert "group_wait" not in critical_route


def test_rules_that_previously_reached_critical_slack_still_reach_it():
    previously_routed_uids = {
        "router-429-rate-high",
        "serving-queue-waiting-high",
        "serving-queue-growing",
        "catalog-agent-run-silence",
        "postgres-service-not-running",
        "zfs-pool-used-ratio-critical",
        "zfs-dataset-headroom-critical",
        "zfs-pool-capacity-critical",
        "zfs-replica-headroom-critical",
    }
    rules = {
        rule["uid"]: rule
        for path in sorted(ALERTING.glob("*.yml"))
        for group in (load_provisioning(path.name).get("groups") or [])
        for rule in group["rules"]
    }

    assert previously_routed_uids <= rules.keys()
    for uid in sorted(previously_routed_uids):
        rule = rules[uid]
        severity = (rule.get("labels") or {}).get("severity")
        settings = rule.get("notification_settings") or {}
        if severity == "critical":
            continue

        assert settings.get("receiver") == "critical-slack", uid
        assert settings.get("group_by") == ["alertname", "grafana_folder"], uid
        assert settings.get("repeat_interval") == "4h", uid


def test_critical_rules_do_not_override_the_critical_slack_policy():
    for path in sorted(ALERTING.glob("*.yml")):
        provisioning = load_provisioning(path.name)
        for group in provisioning.get("groups", []) or []:
            for rule in group["rules"]:
                if (rule.get("labels") or {}).get("severity") != "critical":
                    continue
                settings = rule.get("notification_settings") or {}
                assert settings.get("receiver") != "critical-slack", (
                    f"{path.name}: {rule['uid']} must inherit notification-policies.yml"
                )
