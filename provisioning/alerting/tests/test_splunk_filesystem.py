"""Validate the Splunk filesystem low-space alert provisioning."""

import re

from conftest import load_provisioning


def test_splunk_filesystem_alert_uses_requested_thresholds_and_labels():
    document = load_provisioning("splunk-filesystem.yml")
    assert document["apiVersion"] == 1
    group, = document["groups"]
    assert group["name"] == "splunk-filesystem"
    assert group["folder"] == "Alerting"
    rule, = group["rules"]

    assert rule["uid"] == "splunk-filesystem-low-space"
    assert rule["title"] == "Splunk filesystem low on space"
    assert rule["labels"]["severity"] == "warning"
    assert rule["for"] == "15m"

    percent, available, condition = rule["data"]
    assert percent["refId"] == "A"
    assert percent["datasourceUid"] == "victoriametrics"
    assert available["refId"] == "B"
    assert available["datasourceUid"] == "victoriametrics"
    assert condition["refId"] == "C"
    assert condition["datasourceUid"] == "__expr__"
    assert condition["model"]["type"] == "math"
    assert rule["condition"] == "C"

    percent_expr = percent["model"]["expr"]
    available_expr = available["model"]["expr"]
    mountpoint_pattern = r'mountpoint=~"([^"]*)"'
    percent_mountpoints = re.findall(mountpoint_pattern, percent_expr)
    expected_mountpoints = (
        "^(/|/opt/splunk/var|/opt/splunk/var/lib/splunk|/opt/splunk/cold)$"
    )
    assert percent_mountpoints == [expected_mountpoints] * 2
    assert re.findall(mountpoint_pattern, available_expr) == [percent_mountpoints[0]]

    assert 'fstype!~"tmpfs|overlay|squashfs"' in percent_expr
    assert 'fstype!~"tmpfs|overlay|squashfs"' in available_expr
    assert "min by (guest, pve_node, mountpoint)" in percent_expr
    assert "min by (guest, pve_node, mountpoint)" in available_expr
    assert "100 * node_filesystem_avail_bytes" in percent_expr
    assert "node_filesystem_size_bytes" in percent_expr
    assert 'job="guest_node_exporter"' in percent_expr
    assert 'job="guest_node_exporter"' in available_expr
    assert "and on(guest) group by (guest)" in percent_expr
    assert "and on(guest) group by (guest)" in available_expr
    for expr in (percent_expr, available_expr):
        assert re.findall(r'mountpoint="[^"]*"', expr) == [
            'mountpoint="/opt/splunk/cold"'
        ]

    math_expr = condition["model"]["expression"]
    assert math_expr == "$A < 10 || $B < 21474836480"

    annotations = rule["annotations"]
    assert annotations["summary"] == "{{ $labels.mountpoint }} free space is low"
    assert annotations["short"] == "{{ $labels.mountpoint }}"
    assert annotations["__dashboardUid__"] == "homelab-overview"
    assert annotations["__panelId__"] == "21"
