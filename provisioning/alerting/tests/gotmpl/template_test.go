package gotmpl

import (
	"bytes"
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
				"instance": "foo.example.test:9100",
				"pve_node": "node-a",
			},
			want: "foo (node-a)",
		},
		{
			name: "IPv4 instance with port",
			labels: map[string]string{
				"instance": "10.0.0.5:9100",
			},
			want: "10.0.0.5",
		},
		{
			name: "guest label",
			labels: map[string]string{
				"guest": "bar",
			},
			want: "bar",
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

func TestSlackTextIncludesFiringAndRecoveredHosts(t *testing.T) {
	templates := loadTemplates(t)
	message := notification{
		Alerts: alertList{
			Firing: []alert{
				{
					Labels: map[string]string{"guest": "alpha"},
					Annotations: map[string]string{
						"runbook_url": "https://example.test/runbook",
					},
				},
				{Labels: map[string]string{"guest": "beta"}},
			},
			Resolved: []alert{
				{Labels: map[string]string{"guest": "gamma"}},
			},
		},
	}

	got := render(t, templates, "homelab.slack.text", message)
	t.Logf("homelab.slack.text(2 firing, 1 resolved) = %q", got)
	if strings.Count(got, "•") != 3 {
		t.Fatalf("got %d alert lines, want 3: %q", strings.Count(got, "•"), got)
	}
	recovered := strings.Index(got, "Recovered:")
	if recovered < 0 {
		t.Fatalf("message has no recovered section: %q", got)
	}
	for _, host := range []string{"alpha", "beta"} {
		position := strings.Index(got, host)
		if position < 0 || position > recovered {
			t.Errorf("firing host %q is missing or follows recovered section: %q", host, got)
		}
	}
	position := strings.Index(got, "gamma")
	if position < recovered {
		t.Errorf("recovered host gamma is missing or precedes recovered section: %q", got)
	}
	if !strings.Contains(got, "<https://example.test/runbook|Open>") {
		t.Errorf("message has no runbook link: %q", got)
	}
}
