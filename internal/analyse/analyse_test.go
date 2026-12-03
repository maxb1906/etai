package analyse

import (
	"strings"
	"testing"
	"time"

	"github.com/maxb1906/etai/internal/decl"
	_ "github.com/maxb1906/etai/internal/loc"
	"github.com/maxb1906/etai/internal/snapshot"
	"github.com/maxb1906/socle/v2/i18n"
	"github.com/maxb1906/socle/v2/report"
)

var now = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

func h(n int) time.Time { return now.Add(-time.Duration(n) * time.Hour) }

func run(t *testing.T, s *snapshot.Snapshot, d *decl.Declaration, lang string) (*report.Report, map[string]report.Finding) {
	t.Helper()
	s.Schema = snapshot.Schema
	r := report.New("geometre", "etai", "test", lang, "test")
	Analyse(r, s, d, i18n.For(lang).T, now, Options{})
	m := map[string]report.Finding{}
	for _, f := range r.Findings {
		m[f.Code] = f
		for _, txt := range []string{f.Title, f.Detail, f.Remediation} {
			if strings.HasPrefix(txt, "etai.") || strings.Contains(txt, "%!") {
				t.Errorf("%s : %q", f.Code, txt)
			}
		}
	}
	for _, l := range r.Limits {
		if strings.Contains(l, "etai.") || strings.Contains(l, "%!") {
			t.Errorf("limite %q", l)
		}
	}
	return r, m
}

func decla(t *testing.T, y string) *decl.Declaration {
	d, err := decl.Parse([]byte(y), "decl.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func codes(m map[string]report.Finding) []string {
	var out []string
	for c := range m {
		out = append(out, c)
	}
	return out
}

func TestFailingServer(t *testing.T) {
	s := &snapshot.Snapshot{Host: snapshot.Host{Name: "SRV", Role: "server"},
		Products: []snapshot.Product{{Kind: "veeam-agent", Name: "Veeam Agent for Microsoft Windows"}, {Kind: "acronis", Name: "Acronis Cyber Protect"}},
		Sources:  []snapshot.Source{{Kind: "veeam-agent", Readable: true, Events: 3}, {Kind: "wsb", Readable: true, Events: 2}},
		Jobs: []snapshot.Job{
			{Kind: "veeam-agent", Time: h(72), Outcome: snapshot.Success},
			{Kind: "veeam-agent", Time: h(48), Outcome: snapshot.Failure, Detail: "HResult=0x80070070"},
			{Kind: "veeam-agent", Time: h(24), Outcome: snapshot.Failure},
			{Kind: "wsb", Time: h(10), Outcome: snapshot.Failure},
			{Kind: "wsb", Time: h(100), Outcome: snapshot.Warning},
		},
		VSSRead: true,
		Volumes: []snapshot.Volume{{ID: "c", Letter: "C:", FileSystem: "NTFS", System: true, Capacity: 100 << 30},
			{ID: "d", Letter: "D:", FileSystem: "NTFS", Capacity: 500 << 30}, {ID: "e", Letter: "E:", FileSystem: "NTFS", Capacity: 500 << 30}},
		Shadows: []snapshot.Shadow{{Volume: "d", Created: h(24 * 20)}},
	}
	d := decla(t, "copies: 2\nsupports: 1\nhors_site: false\nhors_ligne_ou_immuable: false\ndernier_test_restauration: 2025-01-01\n")
	_, m := run(t, s, d, "fr")
	want := map[string]report.Severity{
		"etai.status_unknown": report.SevInfo, "etai.job.stale": report.SevProblem, "etai.job.failing": report.SevProblem,
		"etai.job.never": report.SevProblem, "etai.job.warnings": report.SevInfo, "etai.vss.none": report.SevWarning, "etai.vss.old": report.SevWarning,
		"etai.decl.copies": report.SevWarning, "etai.decl.supports": report.SevWarning, "etai.decl.offsite": report.SevProblem,
		"etai.decl.offline": report.SevProblem, "etai.decl.restore_old": report.SevWarning,
	}
	if len(m) != len(want) {
		t.Errorf("constats %v", codes(m))
	}
	for c, sev := range want {
		if f, ok := m[c]; !ok || f.Severity != sev {
			t.Errorf("%s : %+v", c, f)
		}
	}
	if f := m["etai.job.failing"]; f.Subject != "Veeam Agent" || !strings.HasPrefix(f.Title, "2 ") {
		t.Errorf("%+v", f)
	}
	if f := m["etai.job.stale"]; !strings.Contains(f.Title, "3 jour") {
		t.Errorf("%q", f.Title)
	}
	if f := m["etai.vss.none"]; f.Subject != "E:" {
		t.Errorf("vss.none %q", f.Subject)
	}
	if f := m["etai.status_unknown"]; !strings.Contains(f.Subject, "Acronis") || strings.Contains(f.Subject, "Veeam") {
		t.Errorf("%q", f.Subject)
	}
}

func TestNothing(t *testing.T) {
	_, m := run(t, &snapshot.Snapshot{Host: snapshot.Host{Role: "workstation"}}, nil, "nl")
	if len(m) != 2 || m["etai.none_workstation"].Severity != report.SevWarning || m["etai.decl.missing"].Severity != report.SevInfo {
		t.Errorf("%v", codes(m))
	}
	_, m = run(t, &snapshot.Snapshot{Host: snapshot.Host{Role: "dc"}}, nil, "en")
	if m["etai.none"].Severity != report.SevCritical {
		t.Errorf("%v", codes(m))
	}
	_, m = run(t, &snapshot.Snapshot{Host: snapshot.Host{Role: "server"}}, decla(t, "centralisee: true\noutil: Hyper Backup\ndernier_test_restauration: 2026-11-01\n"), "fr")
	if len(m) != 1 || m["etai.centralised"].Subject != "Hyper Backup" {
		t.Errorf("%v", codes(m))
	}
}

func TestUnreadableInventory(t *testing.T) {
	s := &snapshot.Snapshot{Host: snapshot.Host{Role: "server"}}
	s.AddGap("products", "not_windows", "")
	s.AddGap("events:veeam-agent", "not_admin", "")
	r, m := run(t, s, nil, "fr")
	if _, ok := m["etai.none"]; ok {
		t.Error("« aucune sauvegarde » affirmé sans inventaire")
	}
	if len(r.Limits) != 3 || !strings.Contains(r.Limits[1], "Veeam Agent") {
		t.Errorf("%v", r.Limits)
	}
}

func TestHealthy(t *testing.T) {
	s := &snapshot.Snapshot{Host: snapshot.Host{Role: "server"},
		Products: []snapshot.Product{{Kind: "veeam-agent", Name: "Veeam Agent"}},
		Sources:  []snapshot.Source{{Kind: "veeam-agent", Readable: true, Events: 1}},
		Jobs:     []snapshot.Job{{Kind: "veeam-agent", Time: h(10), Outcome: snapshot.Success}, {Kind: "veeam-agent", Time: h(34), Outcome: snapshot.Failure}},
		VSSRead:  true, Volumes: []snapshot.Volume{{ID: "d", Letter: "D:", FileSystem: "NTFS", Capacity: 500 << 30}},
		Shadows: []snapshot.Shadow{{Volume: "d", Created: h(5)}}}
	r, m := run(t, s, decla(t, "copies: 3\nsupports: 2\nhors_site: true\nhors_ligne_ou_immuable: true\ndernier_test_restauration: 2026-09-01\n"), "fr")
	if len(m) != 1 || m["etai.job.failed_recovered"].Severity != report.SevWarning {
		t.Errorf("%v", codes(m))
	}
	if len(r.Sections) != 5 {
		t.Errorf("sections %d", len(r.Sections))
	}
}

func TestInstalledNoJobs(t *testing.T) {
	s := &snapshot.Snapshot{Host: snapshot.Host{Role: "workstation"},
		Products: []snapshot.Product{{Kind: "veeam-agent", Name: "Veeam Agent"}},
		Sources:  []snapshot.Source{{Kind: "veeam-agent", Readable: true}}}
	_, m := run(t, s, nil, "fr")
	if m["etai.job.none"].Severity != report.SevProblem || !strings.Contains(m["etai.job.none"].Title, "90") {
		t.Errorf("%v", codes(m))
	}
}
