package gotmpl

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"text/template"

	"gopkg.in/yaml.v3"
)

type provisioningFile struct {
	Templates []struct {
		Name     string `yaml:"name"`
		Template string `yaml:"template"`
	} `yaml:"templates"`
}

type alert struct {
	Labels       map[string]string
	Annotations  map[string]string
	Values       map[string]any
	DashboardURL string
	GeneratorURL string
}

type alertList struct {
	Firing   []alert
	Resolved []alert
}

type notification struct {
	Alerts       alertList
	CommonLabels map[string]string
}

func loadTemplates(t *testing.T) *template.Template {
	t.Helper()

	path := filepath.Join("..", "..", "critical-slack-contact-point.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read contact point provisioning: %v", err)
	}

	var provisioning provisioningFile
	if err := yaml.Unmarshal(data, &provisioning); err != nil {
		t.Fatalf("parse contact point YAML: %v", err)
	}
	if len(provisioning.Templates) != 1 {
		t.Fatalf("got %d templates, want 1", len(provisioning.Templates))
	}
	if provisioning.Templates[0].Name != "homelab" {
		t.Fatalf("got template set %q, want homelab", provisioning.Templates[0].Name)
	}

	funcs := template.FuncMap{
		"match": func(pattern, value string) (bool, error) {
			return regexp.MatchString(pattern, value)
		},
		"reReplaceAll": func(pattern, replacement, value string) string {
			return regexp.MustCompile(pattern).ReplaceAllString(value, replacement)
		},
		"toLower": strings.ToLower,
		"toUpper": strings.ToUpper,
	}

	parsed, err := template.New("homelab").Funcs(funcs).Parse(provisioning.Templates[0].Template)
	if err != nil {
		t.Fatalf("parse Grafana template text: %v", err)
	}
	return parsed
}

func render(t *testing.T, templates *template.Template, name string, data any) string {
	t.Helper()
	var output bytes.Buffer
	if err := templates.ExecuteTemplate(&output, name, data); err != nil {
		t.Fatalf("render %s: %v", name, err)
	}
	return output.String()
}

func TestNumberFormatting(t *testing.T) {
	templates := loadTemplates(t)
	cases := []struct {
		value float64
		want  string
	}{
		{1.04, "1.0"},
		{29.4, "29"},
		{123, "123"},
		{999.4, "999"},
		{6712, "6.7k"},
		{67120, "67k"},
		{89000, "89k"},
		{101000, "100k"},
		{1234000, "1.2m"},
		{12000000, "12m"},
		{1.2e12, "1.2t"},
		{4.5e13, "45t"},
	}

	for _, test := range cases {
		got := render(t, templates, "homelab.num", test.value)
		t.Logf("homelab.num(%g) = %q", test.value, got)
		if got != test.want {
			t.Errorf("homelab.num(%g) = %q, want %q", test.value, got, test.want)
		}
	}
}

func TestHostFormatting(t *testing.T) {
	templates := loadTemplates(t)
	cases := []struct {
		name   string
		labels map[string]string
		want   string
	}{
		{
			name: "domain instance and Proxmox node",
			labels: map[string]string{
				"instance": "guest-1.example.test:9100",
				"pve_node": "pve-a",
			},
			want: "guest-1 (pve-a)",
		},
		{
			name: "IPv4 instance with port",
			labels: map[string]string{
				"instance": "192.0.2.5:9100",
			},
			want: "192.0.2.5",
		},
		{
			name: "guest label",
			labels: map[string]string{
				"guest": "guest-1",
			},
			want: "guest-1",
		},
	}

	for _, test := range cases {
		got := render(t, templates, "homelab.host", alert{Labels: test.labels})
		t.Logf("homelab.host(%s) = %q", test.name, got)
		if got != test.want {
			t.Errorf("homelab.host(%s) = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestSlackTitleAndTextUseCompactGroupedAlerts(t *testing.T) {
	templates := loadTemplates(t)
	singleFiring := alert{
		Labels: map[string]string{"guest": "guest-1"},
		Annotations: map[string]string{
			"summary":    "Disk pressure",
			"runbook_url": "https://example.test/runbook",
		},
		Values: map[string]any{"A": 123.4},
	}

	threeFiring := []alert{
		{
			Labels:       map[string]string{"guest": "guest-1", "pve_node": "pve-a"},
			DashboardURL: "https://example.test/dashboard",
		},
		{Labels: map[string]string{"guest": "guest-2"}},
		{Labels: map[string]string{"guest": "guest-3"}},
	}

	twentyFiveFiring := make([]alert, 25)
	twentyFiveResolved := make([]alert, 25)
	wantTwentyFiveHosts := make([]string, 25)
	for i := range twentyFiveFiring {
		guest := fmt.Sprintf("guest-%02d", i+1)
		twentyFiveFiring[i] = alert{Labels: map[string]string{"guest": guest}}
		twentyFiveResolved[i] = alert{Labels: map[string]string{"guest": guest}}
		wantTwentyFiveHosts[i] = guest
	}

	cases := []struct {
		name      string
		message   notification
		wantTitle string
		wantText  string
	}{
		{
			name: "one firing alert keeps the detailed line",
			message: notification{
				Alerts:       alertList{Firing: []alert{singleFiring}},
				CommonLabels: map[string]string{"alertname": "Disk pressure"},
			},
			wantTitle: "🔴 Disk pressure · 1",
			wantText:  "• guest-1 — Disk pressure (123)\n<https://example.test/runbook|Open>",
		},
		{
			name: "three firing alerts use a comma list and show the node",
			message: notification{
				Alerts:       alertList{Firing: threeFiring},
				CommonLabels: map[string]string{"alertname": "CPU pressure"},
			},
			wantTitle: "🔴 CPU pressure · 3",
			wantText:  "guest-1 (pve-a), guest-2, guest-3\n<https://example.test/dashboard|Open>",
		},
		{
			name: "twenty five firing alerts show twenty hosts and the remainder",
			message: notification{
				Alerts:       alertList{Firing: twentyFiveFiring},
				CommonLabels: map[string]string{"alertname": "Disk pressure"},
			},
			wantTitle: "🔴 Disk pressure · 25",
			wantText:  strings.Join(wantTwentyFiveHosts[:20], ", ") + " +5 more",
		},
		{
			name: "twenty five resolved alerts show twenty hosts and the remainder",
			message: notification{
				Alerts:       alertList{Resolved: twentyFiveResolved},
				CommonLabels: map[string]string{"alertname": "Disk pressure"},
			},
			wantTitle: "🟢 Disk pressure · 25 recovered",
			wantText:  strings.Join(wantTwentyFiveHosts[:20], ", ") + " +5 more",
		},
		{
			name: "firing and resolved alerts use two host lines and one firing link",
			message: notification{
				Alerts: alertList{
					Firing: []alert{
						{
							Labels: map[string]string{"guest": "guest-1"},
							Annotations: map[string]string{
								"runbook_url": "https://example.test/firing-runbook",
								"short":      "CPU high",
							},
							DashboardURL:  "https://example.test/firing-dashboard",
							GeneratorURL: "https://example.test/firing-generator",
						},
						{Labels: map[string]string{"guest": "guest-2"}},
					},
					Resolved: []alert{
						{Labels: map[string]string{"guest": "node-a", "pve_node": "pve-a"}},
						{Labels: map[string]string{"guest": "guest-3"}},
					},
				},
				CommonLabels: map[string]string{"alertname": "CPU pressure"},
			},
			wantTitle: "🔴 CPU pressure · 2",
			wantText:  "guest-1 CPU high, guest-2\n🟢 recovered: node-a (pve-a), guest-3\n<https://example.test/firing-runbook|Open>",
		},
		{
			name: "resolved alerts use an unprefixed host list and the first resolved link",
			message: notification{
				Alerts: alertList{Resolved: []alert{
					{
						Labels:       map[string]string{"guest": "guest-1"},
						DashboardURL: "https://example.test/resolved-dashboard",
					},
					{
						Labels:      map[string]string{"guest": "guest-2"},
						Annotations: map[string]string{"runbook_url": "https://example.test/second-runbook"},
					},
				}},
				CommonLabels: map[string]string{"alertname": "Memory pressure"},
			},
			wantTitle: "🟢 Memory pressure · 2 recovered",
			wantText:  "guest-1, guest-2\n<https://example.test/resolved-dashboard|Open>",
		},
		{
			name: "one resolved alert keeps the detailed line",
			message: notification{
				Alerts: alertList{Resolved: []alert{{
					Labels:       map[string]string{"guest": "guest-1"},
					Annotations:  map[string]string{"summary": "Queue recovered"},
					GeneratorURL: "https://example.test/recovered-generator",
				}}},
				CommonLabels: map[string]string{"alertname": "Queue pressure"},
			},
			wantTitle: "🟢 Queue pressure · 1 recovered",
			wantText:  "• guest-1 — Queue recovered\n<https://example.test/recovered-generator|Open>",
		},
		{
			name: "short annotations appear after grouped hosts",
			message: notification{
				Alerts: alertList{Firing: []alert{
					{
						Labels:      map[string]string{"guest": "guest-1"},
						Annotations: map[string]string{"short": "disk queue high"},
						GeneratorURL: "https://example.test/generator",
					},
					{Labels: map[string]string{"guest": "guest-2"}},
				}},
				CommonLabels: map[string]string{"alertname": "Disk pressure"},
			},
			wantTitle: "🔴 Disk pressure · 2",
			wantText:  "guest-1 disk queue high, guest-2\n<https://example.test/generator|Open>",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			gotTitle := render(t, templates, "homelab.slack.title", test.message)
			if gotTitle != test.wantTitle {
				t.Errorf("homelab.slack.title() = %q, want %q", gotTitle, test.wantTitle)
			}

			gotText := render(t, templates, "homelab.slack.text", test.message)
			if gotText != test.wantText {
				t.Errorf("homelab.slack.text() = %q, want %q", gotText, test.wantText)
			}
			lineCount := 0
			if gotText != "" {
				lineCount = strings.Count(gotText, "\n") + 1
			}
			if lineCount > 3 {
				t.Errorf("homelab.slack.text() has %d lines, want at most 3: %q", lineCount, gotText)
			}
			if strings.Count(gotText, "|Open>") > 1 {
				t.Errorf("homelab.slack.text() has more than one link: %q", gotText)
			}
		})
	}
}
