# grafana-dashboards

Grafana-native dashboard JSON (plus an example file-provisioning provider) for
the homelab Grafana stack.

This repository holds **content**. Deployment stays in
[`dryvist/ansible-proxmox-apps`](https://github.com/dryvist/ansible-proxmox-apps)
(`roles/grafana_stack`), which fetches these files at a pinned git SHA.

Grafana's unit here is a **dashboard** (exported JSON with a stable `uid`), not
an App plugin and not a pack.

## Installation

Clone this repository, or reference a pinned commit SHA of it from a
consumer's automation (`roles/grafana_stack` in `ansible-proxmox-apps` does
this today).

## Usage

Load a file from `dashboards/` into Grafana's file-based dashboard
provisioner, or import it through Grafana's UI/HTTP API. The `provisioning/`
directory holds an example provider config for the file-based path.

Alert rules live in `provisioning/alerting/` as Grafana unified-alerting
provisioning files. A consumer copies those files into Grafana's
`provisioning/alerting` directory from the same pinned release.

`critical-slack-contact-point.yml` configures the critical Slack receivers with
shared formatting from `templates.yml`, including short hostnames and recovered
hosts. `notification-policies.yml` routes critical alerts by rule with a
four-hour repeat, while warning and info alerts remain one webhook event per
instance.

`critical-slack-contact-point.yml` configures the critical Slack receivers with
shared formatting from `templates.yml`, including short hostnames and recovered
hosts. `notification-policies.yml` routes critical alerts by rule with a
four-hour repeat, while warning and info alerts remain one webhook event per
instance.

## Dashboards

| File | `uid` (must equal the filename stem) |
| --- | --- |
| `dashboards/ai-agent-traffic.json` | `ai-agent-traffic` |
| `dashboards/ai-cents-meter.json` | `ai-cents-meter` |
| `dashboards/ai-token-offload.json` | `ai-token-offload` |
| `dashboards/ai-token-flow.json` | `ai-token-flow` |
| `dashboards/ai-usage.json` | `ai-usage` |
| `dashboards/claude-code-metrics.json` | `claude-code-metrics` |
| `dashboards/claude-cache-economics.json` | `claude-cache-economics` |
| `dashboards/claude-context-bloat.json` | `claude-context-bloat` |
| `dashboards/claude-subagents-tools.json` | `claude-subagents-tools` |
| `dashboards/claude-subscription-burn.json` | `claude-subscription-burn` |
| `dashboards/disk-io-top-writers.json` | `disk-io-top-writers` |
| `dashboards/hindsight-api-service.json` | `hindsight-api-service` |
| `dashboards/hindsight-llm.json` | `hindsight-llm` |
| `dashboards/hindsight-operations.json` | `hindsight-operations` |
| `dashboards/github-ci-runners.json` | `github-ci-runners` |
| `dashboards/gpu-hardware.json` | `gpu-hardware` |
| `dashboards/gpu-wall-polystat.json` | `gpu-wall-polystat` |
| [LiteLLM metrics][all-metrics] | `litellm-all-prometheus-metrics` |
| `dashboards/litellm-genai-otel.json` | `litellm-genai-otel` |
| `dashboards/litellm-prod-v2.json` | `litellm-prod-v2` |
| `dashboards/llm-serving-4080.json` | `llm-serving-4080` |
| `dashboards/model-residency-memory.json` | `model-residency-memory` |
| [llm-serving-benchmarks.json][bench] | `llm-serving-benchmarks` |
| [Local inference load proof][load-proof] | `local-inference-load-proof` |
| `dashboards/local-llm-kpi-trends.json` | `local-llm-kpi-trends` |
| `dashboards/local-llm-scoreboard.json` | `local-llm-scoreboard` |
| `dashboards/local-llm-utilisation.json` | `local-llm-utilisation` |
| `dashboards/homelab-overview.json` | `homelab-overview` |
| `dashboards/storage-capacity.json` | `storage-capacity` |
| `dashboards/macos-ui-stalls.json` | `macos-ui-stalls` |
| [Model picker][model-picker] | `model-quality-speed-cost` |
| [Hermes cron jobs][hermes-cron-jobs] | `hermes-cron-jobs` |
| `dashboards/pgbackrest-backups.json` ([dashboard guide][pgbackrest-backups]) | `pgbackrest-backups` |
| `dashboards/postgres-resilience.json` | `postgres-resilience` |
| `dashboards/telemetry-health.json` | `telemetry-health` |

[model-picker]: dashboards/model-quality-speed-cost.json
[all-metrics]: dashboards/litellm-all-prometheus-metrics.json
[hermes-cron-jobs]: docs/hermes-cron-jobs.md
[pgbackrest-backups]: docs/pgbackrest-backups.md

[bench]: dashboards/llm-serving-benchmarks.json
[load-proof]: dashboards/local-inference-load-proof.json

Local inference load proof combines slot duty per accelerator, request and
failure totals by consuming key, agent queue share at or under 1 second with
request counts, and engine queue depth. Select a 15m, 1h, 4h (default), or 24h
window. Accelerator and tier choices come from metric labels. Key totals include
all router traffic; engine queues follow the dashboard time range.

Community dashboards (Node Exporter, Blackbox, Traefik) are still fetched from
grafana.com by ID and revision inside the Ansible role. They do not live here.

The three `hindsight-*` dashboards are vendored unmodified from
`vectorize-io/hindsight`'s own repository (`monitoring/grafana/dashboards/`,
pinned tag `v0.10.1`) — that project does not publish a grafana.com ID, so
they live here instead of in the Ansible role's by-ID fetch list.

## Validate

`scripts/validate_dashboards.sh` checks every file's JSON validity and its
`uid`-equals-filename convention; CI (`Validate Dashboards`) runs it on every
pull request. Run it locally with:

```bash
scripts/validate_dashboards.sh
```

## License

Apache License, Version 2.0 (see `LICENSE`). The vendored `hindsight-*`
dashboards keep their original MIT license — see `NOTICE`.
