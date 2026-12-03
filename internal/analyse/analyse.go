// Package analyse évalue le relevé des sauvegardes et la déclaration du
// technicien. Pur, sans accès système, testé sur testdata.
package analyse

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/maxb1906/etai/internal/decl"
	"github.com/maxb1906/etai/internal/snapshot"
	"github.com/maxb1906/socle/v2/report"
)

// T traduit une clé du catalogue.
type T func(key string, args ...any) string

// Options sont les seuils de l'analyse.
type Options struct {
	StaleHours  int // dernier succès trop ancien (défaut 48)
	FailDays    int // fenêtre des échecs (défaut 7)
	VSSMaxDays  int // cliché le plus récent trop ancien (défaut 7)
	RestoreDays int // test de restauration trop ancien (défaut 365)
}

func (o *Options) defaults() {
	if o.StaleHours <= 0 {
		o.StaleHours = 48
	}
	if o.FailDays <= 0 {
		o.FailDays = 7
	}
	if o.VSSMaxDays <= 0 {
		o.VSSMaxDays = 7
	}
	if o.RestoreDays <= 0 {
		o.RestoreDays = 365
	}
}

// Readable : types de logiciels dont Étai lit l'issue des travaux.
var Readable = map[string]bool{"wsb": true, "veeam-agent": true, "veeam-br": true}

type analyser struct {
	r   *report.Report
	s   *snapshot.Snapshot
	d   *decl.Declaration
	t   T
	now time.Time
	o   Options
}

// Analyse remplit r.
func Analyse(r *report.Report, s *snapshot.Snapshot, d *decl.Declaration, t T, now time.Time, o Options) {
	o.defaults()
	a := &analyser{r: r, s: s, d: d, t: t, now: now, o: o}
	for _, g := range s.Gaps {
		text := t("etai.gap." + g.Area)
		if kind, ok := strings.CutPrefix(g.Area, "events:"); ok {
			text = t("etai.gap.events_kind", t("etai.kind."+kind))
		}
		a.r.AddLimit(text + " — " + t("etai.reason."+g.Reason))
	}
	a.presence()
	a.jobs()
	a.vss()
	a.declaration()
	a.sections()
}

func (a *analyser) add(code string, sev report.Severity, subject string, ev map[string]string, args ...any) {
	a.r.Add(report.Finding{Code: "etai." + code, Severity: sev, Title: a.t("etai.f."+code, args...),
		Detail: a.t("etai.d." + code), Remediation: a.t("etai.r." + code), Subject: subject, Evidence: ev})
}

// kinds renvoie les types de sauvegarde présents (logiciels ou journaux non vides).
func (a *analyser) kinds() []string {
	set := map[string]bool{}
	for _, p := range a.s.Products {
		set[p.Kind] = true
	}
	for _, j := range a.s.Jobs {
		set[j.Kind] = true
	}
	var out []string
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (a *analyser) presence() {
	for _, g := range a.s.Gaps {
		if g.Area == "products" {
			return // inventaire illisible : ne rien affirmer
		}
	}
	if len(a.kinds()) > 0 {
		var unknown []string
		for _, p := range a.s.Products {
			if !Readable[p.Kind] {
				unknown = append(unknown, p.Name)
			}
		}
		if len(unknown) > 0 {
			a.add("status_unknown", report.SevInfo, strings.Join(unknown, ", "), nil)
		}
		return
	}
	if a.d != nil && a.d.Centralisee {
		a.add("centralised", report.SevInfo, a.d.Outil, nil)
		return
	}
	if a.s.Host.Server() {
		a.add("none", report.SevCritical, "", nil)
	} else {
		a.add("none_workstation", report.SevWarning, "", nil)
	}
}

func (a *analyser) jobs() {
	byKind := map[string][]snapshot.Job{}
	for _, j := range a.s.Jobs {
		byKind[j.Kind] = append(byKind[j.Kind], j)
	}
	// Un logiciel lisible installé mais sans aucun événement de travail.
	for _, p := range a.s.Products {
		if Readable[p.Kind] && len(byKind[p.Kind]) == 0 {
			for _, src := range a.s.Sources {
				if src.Kind == p.Kind && src.Readable {
					a.add("job.none", report.SevProblem, p.Name, nil, int(Lookback().Hours()/24))
				}
			}
		}
	}
	kinds := make([]string, 0, len(byKind))
	for k := range byKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	sev := report.SevProblem
	if !a.s.Host.Server() {
		sev = report.SevWarning
	}
	for _, k := range kinds {
		js := byKind[k]
		sort.Slice(js, func(i, j int) bool { return js[i].Time.After(js[j].Time) })
		name := a.t("etai.kind." + k)
		var last *snapshot.Job
		for i := range js {
			if js[i].Outcome == snapshot.Success {
				last = &js[i]
				break
			}
		}
		if last == nil {
			a.add("job.never", sev, name, map[string]string{"events": strconv.Itoa(len(js))}, int(Lookback().Hours()/24))
		} else if h := int(a.now.Sub(last.Time).Hours()); h > a.o.StaleHours {
			a.add("job.stale", sev, name, map[string]string{"last_success": last.Time.Format(time.RFC3339)}, h/24, last.Time.Format("2006-01-02"))
		}
		after, before, warns := 0, 0, 0
		var lastFail snapshot.Job
		window := a.now.Add(-time.Duration(a.o.FailDays) * 24 * time.Hour)
		for _, j := range js {
			if j.Time.Before(window) {
				continue
			}
			switch j.Outcome {
			case snapshot.Failure:
				if lastFail.Time.IsZero() {
					lastFail = j
				}
				if last == nil || j.Time.After(last.Time) {
					after++
				} else {
					before++
				}
			case snapshot.Warning:
				warns++
			}
		}
		ev := map[string]string{"last_failure": lastFail.Time.Format(time.RFC3339), "detail": lastFail.Detail}
		switch {
		case after > 0 && last != nil:
			a.add("job.failing", sev, name, ev, after)
		case before > 0:
			a.add("job.failed_recovered", report.SevWarning, name, ev, before, a.o.FailDays)
		}
		if warns > 0 {
			a.add("job.warnings", report.SevInfo, name, nil, warns, a.o.FailDays)
		}
	}
}

// Lookback est la profondeur de lecture des journaux (collect.Lookback).
func Lookback() time.Duration { return 90 * 24 * time.Hour }

func (a *analyser) vss() {
	if !a.s.VSSRead {
		return
	}
	newest := map[string]time.Time{}
	for _, sh := range a.s.Shadows {
		if sh.Created.After(newest[sh.Volume]) {
			newest[sh.Volume] = sh.Created
		}
	}
	var none, old []string
	for _, v := range a.s.Volumes {
		if !strings.EqualFold(v.FileSystem, "NTFS") && !strings.EqualFold(v.FileSystem, "ReFS") {
			continue
		}
		n, ok := newest[v.ID]
		switch {
		case !ok:
			if a.s.Host.Server() && !v.System && v.Capacity > 1<<30 {
				none = append(none, v.Name())
			}
		case int(a.now.Sub(n).Hours()/24) > a.o.VSSMaxDays:
			old = append(old, fmt.Sprintf("%s (%s)", v.Name(), n.Format("2006-01-02")))
		}
	}
	if len(none) > 0 {
		a.add("vss.none", report.SevWarning, strings.Join(none, ", "), nil)
	}
	if len(old) > 0 {
		a.add("vss.old", report.SevWarning, strings.Join(old, ", "), nil, a.o.VSSMaxDays)
	}
}

func (a *analyser) declaration() {
	d := a.d
	if d == nil {
		a.add("decl.missing", report.SevInfo, "", nil)
		a.r.AddLimit(a.t("etai.limit.decl"))
		return
	}
	if d.Copies > 0 && d.Copies < 3 {
		a.add("decl.copies", report.SevWarning, "", nil, d.Copies)
	}
	if d.Supports > 0 && d.Supports < 2 {
		a.add("decl.supports", report.SevWarning, "", nil)
	}
	if d.HorsSite != nil && !*d.HorsSite {
		a.add("decl.offsite", report.SevProblem, "", nil)
	}
	if d.HorsLigne != nil && !*d.HorsLigne {
		a.add("decl.offline", report.SevProblem, "", nil)
	}
	switch {
	case d.TestDate.IsZero():
		a.add("decl.restore_unknown", report.SevWarning, "", nil)
	case int(a.now.Sub(d.TestDate).Hours()/24) > a.o.RestoreDays:
		a.add("decl.restore_old", report.SevWarning, "", nil, d.TestDate.Format("2006-01-02"))
	}
}

func size(b uint64) string {
	const g = 1 << 30
	return strconv.FormatFloat(float64(b)/g, 'f', 1, 64) + " Gio"
}

func (a *analyser) sections() {
	t, s := a.t, a.s
	role := "—"
	if s.Host.Role != "" {
		role = t("etai.role." + s.Host.Role)
	}
	kv := [][2]string{{t("etai.k.host"), s.Host.Name}, {t("etai.k.role"), role}, {t("etai.k.collected"), s.Collected.Format("2006-01-02 15:04 MST")}}
	if a.d != nil {
		kv = append(kv, [2]string{t("etai.k.decl"), a.d.Source})
	}
	a.r.AddSection(report.Section{ID: "machine", Title: t("etai.s.machine"), KV: kv})
	if len(s.Products) > 0 {
		tab := report.Table{Columns: []string{t("etai.c.product"), t("etai.c.version"), t("etai.c.publisher"), t("etai.c.status")}}
		for _, p := range s.Products {
			st := t("etai.status.unread")
			if Readable[p.Kind] {
				st = t("etai.status.read")
			}
			tab.Rows = append(tab.Rows, []string{p.Name, p.Version, p.Publisher, st})
		}
		a.r.AddSection(report.Section{ID: "products", Title: t("etai.s.products"), Tables: []report.Table{tab}})
	}
	if len(s.Jobs) > 0 {
		tab := report.Table{Columns: []string{t("etai.c.date"), t("etai.c.kind"), t("etai.c.outcome"), t("etai.c.event"), t("etai.c.detail")}}
		js := append([]snapshot.Job(nil), s.Jobs...)
		sort.Slice(js, func(i, j int) bool { return js[i].Time.After(js[j].Time) })
		for i, j := range js {
			if i >= 50 {
				break
			}
			tab.Rows = append(tab.Rows, []string{j.Time.Format("2006-01-02 15:04"), t("etai.kind." + j.Kind), t("etai.outcome." + j.Outcome), strconv.Itoa(j.EventID), j.Detail})
		}
		a.r.AddSection(report.Section{ID: "jobs", Title: t("etai.s.jobs"), Tables: []report.Table{tab}})
	}
	if s.VSSRead {
		count := map[string]int{}
		newest := map[string]time.Time{}
		for _, sh := range s.Shadows {
			count[sh.Volume]++
			if sh.Created.After(newest[sh.Volume]) {
				newest[sh.Volume] = sh.Created
			}
		}
		tab := report.Table{Columns: []string{t("etai.c.volume"), t("etai.c.fs"), t("etai.c.size"), t("etai.c.free"), t("etai.c.shadows"), t("etai.c.newest")}}
		for _, v := range s.Volumes {
			n := "—"
			if !newest[v.ID].IsZero() {
				n = newest[v.ID].Format("2006-01-02 15:04")
			}
			name := v.Name()
			if v.Label != "" {
				name += " (" + v.Label + ")"
			}
			tab.Rows = append(tab.Rows, []string{name, v.FileSystem, size(v.Capacity), size(v.Free), strconv.Itoa(count[v.ID]), n})
		}
		a.r.AddSection(report.Section{ID: "vss", Title: t("etai.s.vss"), Tables: []report.Table{tab}})
	}
	if d := a.d; d != nil {
		b := func(p *bool) string {
			if p == nil {
				return "—"
			}
			if *p {
				return t("etai.yes")
			}
			return t("etai.no")
		}
		test := d.DernierTest
		if test == "" {
			test = "—"
		}
		a.r.AddSection(report.Section{ID: "decl", Title: t("etai.s.decl"), KV: [][2]string{
			{t("etai.k.copies"), strconv.Itoa(d.Copies)}, {t("etai.k.supports"), strconv.Itoa(d.Supports)},
			{t("etai.k.offsite"), b(d.HorsSite)}, {t("etai.k.offline"), b(d.HorsLigne)}, {t("etai.k.restore"), test},
			{t("etai.k.tool"), d.Outil}, {t("etai.k.note"), d.Remarque},
		}})
	}
}
