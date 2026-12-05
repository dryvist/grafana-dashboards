# Changelog

## [1.55.0](https://github.com/dryvist/grafana-dashboards/compare/v1.54.0...v1.55.0) (2026-12-05)


### Features

* **alerting:** alert when an expected Hermes agent stops reporting ([#224](https://github.com/dryvist/grafana-dashboards/issues/224)) ([357c787](https://github.com/dryvist/grafana-dashboards/commit/357c787dba0b7548450ec0bfa422e76cc83d5e65))

## [1.54.0](https://github.com/dryvist/grafana-dashboards/compare/v1.53.0...v1.54.0) (2026-12-05)


### Features

* **llm:** read Qwen4 and llama.cpp series ([#218](https://github.com/dryvist/grafana-dashboards/issues/218)) ([762e8d9](https://github.com/dryvist/grafana-dashboards/commit/762e8d99cf3669405f669059341c4a84c3e77630))

## [1.53.0](https://github.com/dryvist/grafana-dashboards/compare/v1.52.2...v1.53.0) (2026-12-05)


### Features

* **alerting:** compact critical Slack alert text ([dea0ac1](https://github.com/dryvist/grafana-dashboards/commit/dea0ac15aa39ee195b3fa1f6ce562e2fdf538633))
* **alerting:** compact critical Slack alert text ([#219](https://github.com/dryvist/grafana-dashboards/issues/219)) ([40501df](https://github.com/dryvist/grafana-dashboards/commit/40501df1c8dbb57cc36a325f19a13064f3c08169))


### Bug Fixes

* **alerting:** route serving KPIs as warnings ([adf32ab](https://github.com/dryvist/grafana-dashboards/commit/adf32ab23279dab6bbad036f1475e5e57f397879))
* **alerting:** serving KPIs as warnings; apply keepFiringFor ([#220](https://github.com/dryvist/grafana-dashboards/issues/220)) ([654fc0e](https://github.com/dryvist/grafana-dashboards/commit/654fc0e92fe63765189f4588579603998fbf9e3c))
* **alerting:** use the provisioning field name keepFiringFor ([bb0a954](https://github.com/dryvist/grafana-dashboards/commit/bb0a9543ccfdb595d45138ee4dcaab6af99d3c97))

## [1.52.2](https://github.com/dryvist/grafana-dashboards/compare/v1.52.1...v1.52.2) (2026-12-01)


### Bug Fixes

* **alerting:** query VictoriaMetrics for the OpenHands failed-run rule ([#214](https://github.com/dryvist/grafana-dashboards/issues/214)) ([631b14f](https://github.com/dryvist/grafana-dashboards/commit/631b14f665885fb5a355eb12f8f84f88d250d19a))

## [1.52.1](https://github.com/dryvist/grafana-dashboards/compare/v1.52.0...v1.52.1) (2026-12-01)


### Bug Fixes

* **alerting:** widen the OpenHands failed-run window to 30 minutes ([#212](https://github.com/dryvist/grafana-dashboards/issues/212)) ([a2f01bc](https://github.com/dryvist/grafana-dashboards/commit/a2f01bc65af7b2bf62a57e8ca77096a790f8539a))

## [1.52.0](https://github.com/dryvist/grafana-dashboards/compare/v1.51.0...v1.52.0) (2026-12-01)


### Features

* **alerting:** page when an OpenHands automation run fails ([#210](https://github.com/dryvist/grafana-dashboards/issues/210)) ([84ee700](https://github.com/dryvist/grafana-dashboards/commit/84ee700b20cb84c26a4eca49ccf8efb57234458b))

## [1.51.0](https://github.com/dryvist/grafana-dashboards/compare/v1.50.0...v1.51.0) (2026-12-01)


### Features

* **alerting:** page when OpenHands refuses a webhook delivery ([#208](https://github.com/dryvist/grafana-dashboards/issues/208)) ([fbab2c6](https://github.com/dryvist/grafana-dashboards/commit/fbab2c648dd045f34ff43034148c131949a32aae))

## [1.50.0](https://github.com/dryvist/grafana-dashboards/compare/v1.49.1...v1.50.0) (2026-11-25)


### Features

* **alerting:** one alert per cause for ZFS quota headroom and stale replicas ([#201](https://github.com/dryvist/grafana-dashboards/issues/201)) ([c1efc29](https://github.com/dryvist/grafana-dashboards/commit/c1efc29726bce0e89559ee65d65745ef925241f3))

## [1.49.1](https://github.com/dryvist/grafana-dashboards/compare/v1.49.0...v1.49.1) (2026-11-23)


### Bug Fixes

* **alerting:** hold every critical alert to a 4-hour repeat floor ([d256f2a](https://github.com/dryvist/grafana-dashboards/commit/d256f2a9bc5e5c769a4387fdd2e03489c4d361b1))
* **alerting:** hold every critical alert to a 4-hour repeat floor ([#198](https://github.com/dryvist/grafana-dashboards/issues/198)) ([355c0da](https://github.com/dryvist/grafana-dashboards/commit/355c0dad54ece6392d939d71a8c514972096daf4))

## [1.49.0](https://github.com/dryvist/grafana-dashboards/compare/v1.48.0...v1.49.0) (2026-11-23)


### Features

* add a model residency and memory dashboard ([#191](https://github.com/dryvist/grafana-dashboards/issues/191)) ([a7b8d17](https://github.com/dryvist/grafana-dashboards/commit/a7b8d172bf4cb5982947800c6682d75e7ccf235f))

## [1.48.0](https://github.com/dryvist/grafana-dashboards/compare/v1.47.1...v1.48.0) (2026-11-22)


### Features

* **alerting:** alert on a failed PostgreSQL or pgBackRest systemd unit ([#186](https://github.com/dryvist/grafana-dashboards/issues/186)) ([cf27183](https://github.com/dryvist/grafana-dashboards/commit/cf2718358370464732c61e2881dd5732a6671899))

## [1.47.1](https://github.com/dryvist/grafana-dashboards/compare/v1.47.0...v1.47.1) (2026-11-20)


### Bug Fixes

* **alerting:** give every datasource query a nonzero relative time range ([#179](https://github.com/dryvist/grafana-dashboards/issues/179)) ([67d5fe5](https://github.com/dryvist/grafana-dashboards/commit/67d5fe5b71cfef62c39d4abfedeeaedb9a44047d))

## [1.47.0](https://github.com/dryvist/grafana-dashboards/compare/v1.46.1...v1.47.0) (2026-11-20)


### Features

* **local-llm-scoreboard:** add a prompt cache hit rate panel and a low cache warning ([#175](https://github.com/dryvist/grafana-dashboards/issues/175)) ([079f520](https://github.com/dryvist/grafana-dashboards/commit/079f5205c9755c1d74dce0881d5bceae91ce513a))

## [1.46.1](https://github.com/dryvist/grafana-dashboards/compare/v1.46.0...v1.46.1) (2026-11-20)


### Bug Fixes

* **alerting:** send tracker exporter alerts to the warning digest tier ([#174](https://github.com/dryvist/grafana-dashboards/issues/174)) ([3376871](https://github.com/dryvist/grafana-dashboards/commit/33768716b8cf391f8b6c3621cf8c348d5a3488da))

## [1.46.0](https://github.com/dryvist/grafana-dashboards/compare/v1.45.1...v1.46.0) (2026-11-20)


### Features

* **alerting:** alert when the tracker SQL exporter stops reporting ([#164](https://github.com/dryvist/grafana-dashboards/issues/164)) ([68350ac](https://github.com/dryvist/grafana-dashboards/commit/68350acb98a0f628f36635d581018bdbdcd6da34))

## [1.45.1](https://github.com/dryvist/grafana-dashboards/compare/v1.45.0...v1.45.1) (2026-11-20)


### Bug Fixes

* **alerting:** page on a sustained blocked-process count above 20 ([#170](https://github.com/dryvist/grafana-dashboards/issues/170)) ([9102d30](https://github.com/dryvist/grafana-dashboards/commit/9102d30461bf13437189659cb139f2167f0cde05))

## [1.45.0](https://github.com/dryvist/grafana-dashboards/compare/v1.44.0...v1.45.0) (2026-11-20)


### Features

* **alerting:** page when a runner guest has blocked processes for 15 minutes ([#168](https://github.com/dryvist/grafana-dashboards/issues/168)) ([e966ac6](https://github.com/dryvist/grafana-dashboards/commit/e966ac61cd3ff925db3890caa5a83e942d034588))

## [1.44.0](https://github.com/dryvist/grafana-dashboards/compare/v1.43.0...v1.44.0) (2026-11-20)


### Features

* **hermes-cron:** count runs from the hermes_cron_run_outcome gauge ([#165](https://github.com/dryvist/grafana-dashboards/issues/165)) ([63237ab](https://github.com/dryvist/grafana-dashboards/commit/63237aba2c962f29d5dd8d37bc7d959cf5859bdb))

## [1.43.0](https://github.com/dryvist/grafana-dashboards/compare/v1.42.0...v1.43.0) (2026-11-20)


### Features

* **dashboards:** add the Hermes cron jobs dashboard and alert ([#162](https://github.com/dryvist/grafana-dashboards/issues/162)) ([f128761](https://github.com/dryvist/grafana-dashboards/commit/f128761a324609206328afed06fa71c4951c67fe))

## [1.42.0](https://github.com/dryvist/grafana-dashboards/compare/v1.41.0...v1.42.0) (2026-11-17)


### Features

* **alerting:** alert on stale or failed pgBackRest backups per stanza ([#158](https://github.com/dryvist/grafana-dashboards/issues/158)) ([b6b68ec](https://github.com/dryvist/grafana-dashboards/commit/b6b68ec38185083f7bf4acb555061547a22daec2))

## [1.41.0](https://github.com/dryvist/grafana-dashboards/compare/v1.40.0...v1.41.0) (2026-11-16)


### Features

* **alerting:** alert when Claude usage passes its daily line ([#155](https://github.com/dryvist/grafana-dashboards/issues/155)) ([bfb57c1](https://github.com/dryvist/grafana-dashboards/commit/bfb57c143ec55a45313054b056315315985cc0ae))

## [1.40.0](https://github.com/dryvist/grafana-dashboards/compare/v1.39.1...v1.40.0) (2026-11-12)


### Features

* **alerting:** link KPI-absent alert rules to dashboards ([#147](https://github.com/dryvist/grafana-dashboards/issues/147)) ([e117913](https://github.com/dryvist/grafana-dashboards/commit/e117913a05afa22ece44ff0c6f570117f6cfcbeb))

## [1.39.1](https://github.com/dryvist/grafana-dashboards/compare/v1.39.0...v1.39.1) (2026-11-12)


### Bug Fixes

* **alerting:** treat no data as OK on the router 429 rate rule ([#145](https://github.com/dryvist/grafana-dashboards/issues/145)) ([c70f4d8](https://github.com/dryvist/grafana-dashboards/commit/c70f4d8044a28555f1c393f5ac20fe03e19ee43c))

## [1.39.0](https://github.com/dryvist/grafana-dashboards/compare/v1.38.1...v1.39.0) (2026-11-12)


### Features

* **alerting:** repeat the slot underuse alert hourly and link its dashboard ([#142](https://github.com/dryvist/grafana-dashboards/issues/142)) ([afa524f](https://github.com/dryvist/grafana-dashboards/commit/afa524f43e244cfae18230561046f8fe33bb9876))

## [1.38.1](https://github.com/dryvist/grafana-dashboards/compare/v1.38.0...v1.38.1) (2026-11-12)


### Bug Fixes

* **alerting:** name slot drift and memory headroom in ratio alert description ([#140](https://github.com/dryvist/grafana-dashboards/issues/140)) ([11cd07f](https://github.com/dryvist/grafana-dashboards/commit/11cd07f880a0facea80ad0b6180aeb5f8cc5b5b6))

## [1.38.0](https://github.com/dryvist/grafana-dashboards/compare/v1.37.0...v1.38.0) (2026-11-11)


### Features

* **alerting:** alert when an accelerator KPI ratio exceeds 1.0 ([#134](https://github.com/dryvist/grafana-dashboards/issues/134)) ([cb4b247](https://github.com/dryvist/grafana-dashboards/commit/cb4b247de50513c255988a34ecfc40e72936db20))

## [1.37.0](https://github.com/dryvist/grafana-dashboards/compare/v1.36.0...v1.37.0) (2026-11-11)


### Features

* **alerting:** alert on ZFS replica dataset headroom ([#133](https://github.com/dryvist/grafana-dashboards/issues/133)) ([0459cfa](https://github.com/dryvist/grafana-dashboards/commit/0459cfa6068a7418a13cc2050473b547d4a1d7cb))

## [1.36.0](https://github.com/dryvist/grafana-dashboards/compare/v1.35.0...v1.36.0) (2026-11-11)


### Features

* **agent:** autonomous zcode run j-49947c87e5e6970e ([#124](https://github.com/dryvist/grafana-dashboards/issues/124)) ([19efcee](https://github.com/dryvist/grafana-dashboards/commit/19efcee60077822c740b4dfddc2fcb4dcf012c94))
* **agent:** zcode run j-49947c87e5e6970e ([19efcee](https://github.com/dryvist/grafana-dashboards/commit/19efcee60077822c740b4dfddc2fcb4dcf012c94))

## [1.35.0](https://github.com/dryvist/grafana-dashboards/compare/v1.34.0...v1.35.0) (2026-11-11)


### Features

* **dashboards:** add local inference load proof dashboard ([#135](https://github.com/dryvist/grafana-dashboards/issues/135)) ([38f968f](https://github.com/dryvist/grafana-dashboards/commit/38f968f36d392f28e78757911f77baa83407700b))

## [1.34.0](https://github.com/dryvist/grafana-dashboards/compare/v1.33.0...v1.34.0) (2026-11-11)


### Features

* **agent:** autonomous zcode run j-a2ba4d8db894253c ([#129](https://github.com/dryvist/grafana-dashboards/issues/129)) ([8c207be](https://github.com/dryvist/grafana-dashboards/commit/8c207be7b5361206cfdd6fce23e2bfb1d07284a6))
* **agent:** zcode run j-a2ba4d8db894253c ([8c207be](https://github.com/dryvist/grafana-dashboards/commit/8c207be7b5361206cfdd6fce23e2bfb1d07284a6))

## [1.33.0](https://github.com/dryvist/grafana-dashboards/compare/v1.32.2...v1.33.0) (2026-11-09)


### Features

* use slot duty cycle for underuse alerts and the local LLM scoreboard ([#117](https://github.com/dryvist/grafana-dashboards/issues/117)) ([96629bc](https://github.com/dryvist/grafana-dashboards/commit/96629bc80fbec77a6a6c3cc118c3ed7ace02f28a))

## [1.32.2](https://github.com/dryvist/grafana-dashboards/compare/v1.32.1...v1.32.2) (2026-11-09)


### Bug Fixes

* **alerting:** delete the retired accelerator underuse rules from Grafana ([#115](https://github.com/dryvist/grafana-dashboards/issues/115)) ([a8945ec](https://github.com/dryvist/grafana-dashboards/commit/a8945ec5e4d5f21457c57613be6019a10ad12d20))

## [1.32.1](https://github.com/dryvist/grafana-dashboards/compare/v1.32.0...v1.32.1) (2026-11-09)


### Bug Fixes

* **alerts:** alert on the token-utilization KPI instead of two duplicate busy-percent families ([#107](https://github.com/dryvist/grafana-dashboards/issues/107)) ([60f8cd4](https://github.com/dryvist/grafana-dashboards/commit/60f8cd45ec826ee79bbf63c75da0cbf548416660))

## [1.32.0](https://github.com/dryvist/grafana-dashboards/compare/v1.31.0...v1.32.0) (2026-11-09)


### Features

* **dashboards:** add local LLM KPI trends dashboard ([#106](https://github.com/dryvist/grafana-dashboards/issues/106)) ([6e6d921](https://github.com/dryvist/grafana-dashboards/commit/6e6d9219355be203fd3fe47d4ea7437fb1c66ef0))

## [1.31.0](https://github.com/dryvist/grafana-dashboards/compare/v1.30.0...v1.31.0) (2026-11-09)


### Features

* **alerting:** alert when the catalog agents have no runs for six hours ([#100](https://github.com/dryvist/grafana-dashboards/issues/100)) ([2db7cde](https://github.com/dryvist/grafana-dashboards/commit/2db7cde5ead5e527d73d9643a4c9548770fde760))

## [1.30.0](https://github.com/dryvist/grafana-dashboards/compare/v1.29.0...v1.30.0) (2026-11-09)


### Features

* **alerting:** alert when router health checks spend paid or subscription quota ([#102](https://github.com/dryvist/grafana-dashboards/issues/102)) ([68e3924](https://github.com/dryvist/grafana-dashboards/commit/68e39245fbc2c9cca1c74127160a77505b127564))

## [1.29.0](https://github.com/dryvist/grafana-dashboards/compare/v1.28.0...v1.29.0) (2026-11-09)


### Features

* **dashboards:** add local LLM scoreboard dashboard ([#97](https://github.com/dryvist/grafana-dashboards/issues/97)) ([5dd9737](https://github.com/dryvist/grafana-dashboards/commit/5dd97378b9659096a022c8ff254ecf1c41ec0183))

## [1.28.0](https://github.com/dryvist/grafana-dashboards/compare/v1.27.0...v1.28.0) (2026-11-09)


### Features

* **dashboards:** add agent completion KPI panels ([#95](https://github.com/dryvist/grafana-dashboards/issues/95)) ([8438a42](https://github.com/dryvist/grafana-dashboards/commit/8438a4219ad2fa8aff852ea5996de4a94b9afa39))

## [1.27.0](https://github.com/dryvist/grafana-dashboards/compare/v1.26.5...v1.27.0) (2026-11-08)


### Features

* **alerting:** alert local accelerator underuse per lane ([#92](https://github.com/dryvist/grafana-dashboards/issues/92)) ([d4d737d](https://github.com/dryvist/grafana-dashboards/commit/d4d737d29e344dfb9d6c9d0dbe598bf8f82c8c85))
* **alerting:** alert local accelerator underuse per serving lane ([19889ff](https://github.com/dryvist/grafana-dashboards/commit/19889ff45b3804ddc72508d438de271dc28e84ea))

## [1.26.5](https://github.com/dryvist/grafana-dashboards/compare/v1.26.4...v1.26.5) (2026-11-08)


### Bug Fixes

* **alerting:** name the panel in the spend alert dashboard links ([#89](https://github.com/dryvist/grafana-dashboards/issues/89)) ([b1ccd85](https://github.com/dryvist/grafana-dashboards/commit/b1ccd8521a9aa91906d4fde1ba77a48d17ffe1df))

## [1.26.4](https://github.com/dryvist/grafana-dashboards/compare/v1.26.3...v1.26.4) (2026-11-07)


### Bug Fixes

* **dashboards:** exclude the router health check from per-model queries ([#87](https://github.com/dryvist/grafana-dashboards/issues/87)) ([1461e5d](https://github.com/dryvist/grafana-dashboards/commit/1461e5da02da066122980a9efdad31d525988ef2))

## [1.26.3](https://github.com/dryvist/grafana-dashboards/compare/v1.26.2...v1.26.3) (2026-11-07)


### Bug Fixes

* **dashboards:** query claude_code_active_time_total for active time ([#85](https://github.com/dryvist/grafana-dashboards/issues/85)) ([de28dfa](https://github.com/dryvist/grafana-dashboards/commit/de28dfa439ed49e2a2e15454b9b5e6470421f22c))
* **dashboards:** read Claude Code active time by its live name ([de28dfa](https://github.com/dryvist/grafana-dashboards/commit/de28dfa439ed49e2a2e15454b9b5e6470421f22c))

## [1.26.2](https://github.com/dryvist/grafana-dashboards/compare/v1.26.1...v1.26.2) (2026-11-07)


### Bug Fixes

* **dashboards:** read Claude Code cost and token metrics by their live names ([#82](https://github.com/dryvist/grafana-dashboards/issues/82)) ([9da9501](https://github.com/dryvist/grafana-dashboards/commit/9da9501fdcfb29d727172c00787b26811f9f3e5a))

## [1.26.1](https://github.com/dryvist/grafana-dashboards/compare/v1.26.0...v1.26.1) (2026-11-07)


### Bug Fixes

* **dashboards:** clamp per-series spend at zero across counter resets ([#78](https://github.com/dryvist/grafana-dashboards/issues/78)) ([b933193](https://github.com/dryvist/grafana-dashboards/commit/b93319329b192fa7a2e2f597040e6721f16296c2))

## [1.26.0](https://github.com/dryvist/grafana-dashboards/compare/v1.25.0...v1.26.0) (2026-11-07)


### Features

* **alerting:** alert on serving-lane queue depth and growth ([#76](https://github.com/dryvist/grafana-dashboards/issues/76)) ([c729c23](https://github.com/dryvist/grafana-dashboards/commit/c729c239c695a65ccd397f99e465cfa3825f6a2d))

## [1.25.0](https://github.com/dryvist/grafana-dashboards/compare/v1.24.0...v1.25.0) (2026-11-07)


### Features

* **dashboards:** add the five-tag agent run view ([#74](https://github.com/dryvist/grafana-dashboards/issues/74)) ([0282bc3](https://github.com/dryvist/grafana-dashboards/commit/0282bc3e3232aaa5ffed972c1906fcfb86c29f13))

## [1.24.0](https://github.com/dryvist/grafana-dashboards/compare/v1.23.0...v1.24.0) (2026-11-07)


### Features

* **dashboards:** add telemetry health dashboard ([#72](https://github.com/dryvist/grafana-dashboards/issues/72)) ([f0e109e](https://github.com/dryvist/grafana-dashboards/commit/f0e109e428b4ebd930bd9e56fb082a93c1eb8f3e))

## [1.23.0](https://github.com/dryvist/grafana-dashboards/compare/v1.22.0...v1.23.0) (2026-11-07)


### Features

* **dashboards:** add honesty row to GPU hardware dashboard ([#52](https://github.com/dryvist/grafana-dashboards/issues/52)) ([9370d8f](https://github.com/dryvist/grafana-dashboards/commit/9370d8f8cc2b5cea64bc9ed1330a575dcd9e5854))

## [1.22.0](https://github.com/dryvist/grafana-dashboards/compare/v1.21.0...v1.22.0) (2026-11-07)


### Features

* **dashboards:** add token flow and Polystat GPU wall dashboards ([#69](https://github.com/dryvist/grafana-dashboards/issues/69)) ([ad628c9](https://github.com/dryvist/grafana-dashboards/commit/ad628c95b04514690466de6e0d64e99942da23c7))

## [1.21.0](https://github.com/dryvist/grafana-dashboards/compare/v1.20.0...v1.21.0) (2026-11-06)


### Features

* **alerting:** provision native agent platform alerts ([#58](https://github.com/dryvist/grafana-dashboards/issues/58)) ([c197af3](https://github.com/dryvist/grafana-dashboards/commit/c197af376479c31b811e956976280b376e6e0a9a))

## [1.20.0](https://github.com/dryvist/grafana-dashboards/compare/v1.19.1...v1.20.0) (2026-11-06)


### Features

* **dashboards:** add LLM serving benchmarks dashboard ([#66](https://github.com/dryvist/grafana-dashboards/issues/66)) ([02f234a](https://github.com/dryvist/grafana-dashboards/commit/02f234afc95adeb3d604ee84cc7bd889206ee25d))

## [1.19.1](https://github.com/dryvist/grafana-dashboards/compare/v1.19.0...v1.19.1) (2026-11-06)


### Bug Fixes

* **dashboards:** update daily spend, trace RED and spend alert queries ([#64](https://github.com/dryvist/grafana-dashboards/issues/64)) ([2491c5d](https://github.com/dryvist/grafana-dashboards/commit/2491c5deed5fbf3e0ad332ba278486e51d2005fa))

## [1.19.0](https://github.com/dryvist/grafana-dashboards/compare/v1.18.0...v1.19.0) (2026-11-06)


### Features

* **dashboards:** add AI cents meter dashboard ([#61](https://github.com/dryvist/grafana-dashboards/issues/61)) ([9e12e17](https://github.com/dryvist/grafana-dashboards/commit/9e12e177907653b97d3e5a8366b366d5bec2970a))
* **dashboards:** add model quality, speed and cost dashboard ([#62](https://github.com/dryvist/grafana-dashboards/issues/62)) ([f8986c0](https://github.com/dryvist/grafana-dashboards/commit/f8986c04e926869bba979e5ee878798ffea353c9))

## [1.18.0](https://github.com/dryvist/grafana-dashboards/compare/v1.17.0...v1.18.0) (2026-11-06)


### Features

* **dashboards:** add AI agent traffic dashboard ([#55](https://github.com/dryvist/grafana-dashboards/issues/55)) ([b512e23](https://github.com/dryvist/grafana-dashboards/commit/b512e23f7a3a54dd62fb392a26937e6440f27cdc))

## [1.17.0](https://github.com/dryvist/grafana-dashboards/compare/v1.16.0...v1.17.0) (2026-11-06)


### Features

* **dashboards:** add Codex and executor tier row to subagents dashboard ([#51](https://github.com/dryvist/grafana-dashboards/issues/51)) ([0bf409d](https://github.com/dryvist/grafana-dashboards/commit/0bf409d2efdcb390d8e39653eb73cf32318f61dc))

## [1.16.0](https://github.com/dryvist/grafana-dashboards/compare/v1.15.0...v1.16.0) (2026-11-06)


### Features

* **alerting:** add pay-per-token month-to-date spend alerts ([#56](https://github.com/dryvist/grafana-dashboards/issues/56)) ([68ce100](https://github.com/dryvist/grafana-dashboards/commit/68ce1004bff15b286c9ad3d78c6c76a72338aadb))

## [1.15.0](https://github.com/dryvist/grafana-dashboards/compare/v1.14.0...v1.15.0) (2026-11-04)


### Features

* **alerting:** add critical Slack contact point and policy file ([#47](https://github.com/dryvist/grafana-dashboards/issues/47)) ([c6644db](https://github.com/dryvist/grafana-dashboards/commit/c6644dba74f5cf4b389a51604175e225fa8d387a))

## [1.14.0](https://github.com/dryvist/grafana-dashboards/compare/v1.13.0...v1.14.0) (2026-11-03)


### Features

* **alerting:** add accelerator under-utilization alert as a provisioning file ([#44](https://github.com/dryvist/grafana-dashboards/issues/44)) ([73480d0](https://github.com/dryvist/grafana-dashboards/commit/73480d06b075c8e1b8404cd89025b9b88678ec36))

## [1.13.0](https://github.com/dryvist/grafana-dashboards/compare/v1.12.0...v1.13.0) (2026-11-02)


### Features

* **macos-ui-stalls:** add hardware headroom panels ([#42](https://github.com/dryvist/grafana-dashboards/issues/42)) ([eb51c47](https://github.com/dryvist/grafana-dashboards/commit/eb51c47d8869c06a91c5e74afb54cde540fc73f7))

## [1.12.0](https://github.com/dryvist/grafana-dashboards/compare/v1.11.0...v1.12.0) (2026-10-28)


### Features

* add macOS UI stall dashboard ([#40](https://github.com/dryvist/grafana-dashboards/issues/40)) ([c9aa57a](https://github.com/dryvist/grafana-dashboards/commit/c9aa57a4f7b9e75e3474026e4eba4d71798de537))

## [1.11.0](https://github.com/dryvist/grafana-dashboards/compare/v1.10.0...v1.11.0) (2026-10-27)


### Features

* **dashboards:** add storage capacity and homelab overview dashboards ([#38](https://github.com/dryvist/grafana-dashboards/issues/38)) ([f2c40b6](https://github.com/dryvist/grafana-dashboards/commit/f2c40b634f44a40dc614ff7e5d482cb173e9fdaa))

## [1.10.0](https://github.com/dryvist/grafana-dashboards/compare/v1.9.0...v1.10.0) (2026-10-25)


### Features

* **gpu-hardware:** add 7-day accelerator utilization and interactive TTFT ([#36](https://github.com/dryvist/grafana-dashboards/issues/36)) ([03c13bb](https://github.com/dryvist/grafana-dashboards/commit/03c13bb249d7d24b2d975ab20f378721a3feac2f))

## [1.9.0](https://github.com/dryvist/grafana-dashboards/compare/v1.8.2...v1.9.0) (2026-10-24)


### Features

* **dashboards:** add a Busy % row to GPU hardware ([#34](https://github.com/dryvist/grafana-dashboards/issues/34)) ([a20a32e](https://github.com/dryvist/grafana-dashboards/commit/a20a32e0ad55411dcf7845ba7adfb1bf48e12334))

## [1.8.2](https://github.com/dryvist/grafana-dashboards/compare/v1.8.1...v1.8.2) (2026-10-17)


### Bug Fixes

* **devshell:** use the system git instead of a pinned git ([83cc5d2](https://github.com/dryvist/grafana-dashboards/commit/83cc5d2f387db7de00f4a1c1406eec77e8a43106))
* **devshell:** use the system git instead of a pinned git ([#32](https://github.com/dryvist/grafana-dashboards/issues/32)) ([448048b](https://github.com/dryvist/grafana-dashboards/commit/448048bb67a0f1baad6e22de7c9730904657b973))

## [1.8.1](https://github.com/dryvist/grafana-dashboards/compare/v1.8.0...v1.8.1) (2026-10-17)


### Bug Fixes

* **dashboards:** list GitHub CI organizations from the metric labels ([#28](https://github.com/dryvist/grafana-dashboards/issues/28)) ([53d33be](https://github.com/dryvist/grafana-dashboards/commit/53d33be817d4edf76a86db417970578e6848a917))

## [1.8.0](https://github.com/dryvist/grafana-dashboards/compare/v1.7.1...v1.8.0) (2026-10-17)


### Features

* **dashboards:** add CI queue, duration and stalled-PR panels ([#26](https://github.com/dryvist/grafana-dashboards/issues/26)) ([e04361d](https://github.com/dryvist/grafana-dashboards/commit/e04361d5c058d2e5d10d84bcef5f3a46e0c81596))

## [1.7.1](https://github.com/dryvist/grafana-dashboards/compare/v1.7.0...v1.7.1) (2026-10-16)


### Bug Fixes

* **dashboard:** use unified GPU engine scrape job ([#24](https://github.com/dryvist/grafana-dashboards/issues/24)) ([0bd5e91](https://github.com/dryvist/grafana-dashboards/commit/0bd5e916d04bba546ec7e570db897a014b083740))

## [1.7.0](https://github.com/dryvist/grafana-dashboards/compare/v1.6.0...v1.7.0) (2026-10-14)


### Features

* **grafana:** chart auto router requests and downgrade share ([#22](https://github.com/dryvist/grafana-dashboards/issues/22)) ([c4e0cdf](https://github.com/dryvist/grafana-dashboards/commit/c4e0cdff3ada6db41d39a6dd6ad62962669b5a70))

## [1.6.0](https://github.com/dryvist/grafana-dashboards/compare/v1.5.0...v1.6.0) (2026-10-06)


### Features

* **dashboards:** add top disk writers dashboard ([7679069](https://github.com/dryvist/grafana-dashboards/commit/767906902c7bac67b3fa07bf623968f9e6fc7f32))
* **dashboards:** add top disk writers dashboard ([22d29d4](https://github.com/dryvist/grafana-dashboards/commit/22d29d4ef69daaaa6b3e6ee79fbc80006b0c834b))

## [1.5.0](https://github.com/dryvist/grafana-dashboards/compare/v1.4.0...v1.5.0) (2026-10-05)


### Features

* add GPU hardware dashboard ([#11](https://github.com/dryvist/grafana-dashboards/issues/11)) ([a2e0067](https://github.com/dryvist/grafana-dashboards/commit/a2e0067a33c8618d7094f27c3357a5fd7d9bc049))

## [1.4.0](https://github.com/dryvist/grafana-dashboards/compare/v1.3.0...v1.4.0) (2026-10-05)


### Features

* **observability:** add tiered daily token counters ([#9](https://github.com/dryvist/grafana-dashboards/issues/9)) ([6d78a60](https://github.com/dryvist/grafana-dashboards/commit/6d78a609720dcf1c221d8d4a517f270efed63497))

## [1.3.0](https://github.com/dryvist/grafana-dashboards/compare/v1.2.0...v1.3.0) (2026-10-04)


### Features

* router and Hermes panels, single dashboard source ([#7](https://github.com/dryvist/grafana-dashboards/issues/7)) ([cce2476](https://github.com/dryvist/grafana-dashboards/commit/cce2476f989e766edb8c2ee15646b6a7693cbca7))

## [1.2.0](https://github.com/dryvist/grafana-dashboards/compare/v1.1.0...v1.2.0) (2026-10-03)


### Features

* add daily AI token offload dashboard ([#5](https://github.com/dryvist/grafana-dashboards/issues/5)) ([6f37a03](https://github.com/dryvist/grafana-dashboards/commit/6f37a03fddfdc52c73c9e6afa10c30bcc002131b))

## [1.1.0](https://github.com/dryvist/grafana-dashboards/compare/v1.0.0...v1.1.0) (2026-09-28)


### Features

* AI usage overview dashboard ([#2](https://github.com/dryvist/grafana-dashboards/issues/2)) ([bd56ac2](https://github.com/dryvist/grafana-dashboards/commit/bd56ac296bffc44b3458ece3309e864fdb923bc8))

## 1.0.0 (2026-09-28)


### Features

* add five Claude Grafana dashboards as Grafana-native JSON ([9f73632](https://github.com/dryvist/grafana-dashboards/commit/9f7363287a903c7b969945df552753169ba25a71))
* **dashboards:** vendor the upstream Hindsight Grafana dashboards ([#1](https://github.com/dryvist/grafana-dashboards/issues/1)) ([69842f5](https://github.com/dryvist/grafana-dashboards/commit/69842f53df6e02b16f4eedc68d39d60a28c3bf98))
