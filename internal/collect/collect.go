// Package collect relève les sauvegardes d'une machine Windows en lecture
// seule : logiciels installés (registre), résultats des travaux (journaux
// d'événements), volumes et clichés VSS (WMI). Les accès passent par des
// interfaces (winutil.Registry, winutil.EventSource, VSS) remplacées par des
// faux dans les tests.
package collect

import (
	"errors"
	"strings"
	"time"

	"github.com/maxb1906/etai/internal/snapshot"
	"github.com/maxb1906/socle/v2/winutil"
)

// Lookback est la profondeur de lecture des journaux.
const Lookback = 90 * 24 * time.Hour

// VSS lit les volumes et les clichés instantanés.
type VSS interface {
	Read() ([]snapshot.Volume, []snapshot.Shadow, error)
}

// Env regroupe les accès système.
type Env struct {
	Registry winutil.Registry
	Events   winutil.EventSource
	VSS      VSS
	Hostname string
	Now      time.Time
}

// Catalogue des logiciels reconnus (nom affiché, insensible à la casse).
var catalogue = []struct {
	kind string
	all  []string // tous ces fragments
}{
	{"veeam-agent", []string{"veeam agent for microsoft windows"}},
	{"veeam-br", []string{"veeam backup & replication"}},
	{"veeam-br", []string{"veeam backup and replication"}},
	{"acronis", []string{"acronis", "backup"}},
	{"acronis", []string{"acronis", "cyber protect"}},
	{"acronis", []string{"acronis true image"}},
	{"synology-abb", []string{"active backup for business"}},
	{"macrium", []string{"macrium reflect"}},
	{"backupexec", []string{"backup exec"}},
	{"arcserve", []string{"arcserve"}},
	{"datto", []string{"datto", "agent"}},
	{"iperius", []string{"iperius backup"}},
	{"urbackup", []string{"urbackup"}},
	{"duplicati", []string{"duplicati"}},
	{"cobian", []string{"cobian"}},
	{"cove", []string{"backup manager"}},
	{"cove", []string{"cove data protection"}},
	{"altaro", []string{"altaro vm backup"}},
	{"altaro", []string{"hornetsecurity vm backup"}},
	{"novabackup", []string{"novabackup"}},
	{"qnap-netbak", []string{"netbak"}},
	{"bacula", []string{"bacula"}},
}

// Kind renvoie le type de logiciel de sauvegarde d'un nom affiché ("" sinon).
func Kind(name string) string {
	n := strings.ToLower(name)
	for _, c := range catalogue {
		ok := true
		for _, f := range c.all {
			if !strings.Contains(n, f) {
				ok = false
				break
			}
		}
		if ok {
			return c.kind
		}
	}
	return ""
}

// EventSourceDef décrit un journal de travaux lisible.
type EventSourceDef struct {
	Kind    string
	Channel string
	IDs     []int
}

// Sources sont les journaux dont Étai sait lire l'issue des travaux.
var Sources = []EventSourceDef{
	{"wsb", "Microsoft-Windows-Backup", nil},
	{"veeam-agent", "Veeam Agent", []int{190}},
	{"veeam-br", "Veeam Backup", []int{190}},
}

// Outcome classe un événement de travail ("" : sans rapport avec l'issue).
func Outcome(kind string, e winutil.Event) string {
	switch kind {
	case "wsb":
		// 4 : sauvegarde terminée avec succès ; erreurs et critiques : échecs.
		switch {
		case e.ID == 4:
			return snapshot.Success
		case e.Level == 1 || e.Level == 2:
			return snapshot.Failure
		case e.Level == 3:
			return snapshot.Warning
		}
		return ""
	default: // Veeam : 190, fin de session ; niveau et texte donnent l'issue.
		if e.ID != 190 {
			return ""
		}
		text := strings.ToLower(strings.Join(values(e), " "))
		switch {
		case e.Level == 1 || e.Level == 2 || strings.Contains(text, "failed"):
			return snapshot.Failure
		case e.Level == 3 || strings.Contains(text, "warning"):
			return snapshot.Warning
		}
		return snapshot.Success
	}
}

func values(e winutil.Event) []string {
	var out []string
	for _, v := range e.Data {
		out = append(out, v)
	}
	return out
}

func detail(e winutil.Event) string {
	for _, k := range []string{"HResult", "ErrorMessage", "param1", "Result", "JobName"} {
		if v := strings.TrimSpace(e.Data[k]); v != "" {
			if len(v) > 160 {
				v = v[:160]
			}
			return k + "=" + v
		}
	}
	return ""
}

func reason(err error) string {
	switch {
	case errors.Is(err, winutil.ErrNotWindows):
		return "not_windows"
	case strings.Contains(strings.ToLower(err.Error()), "access") || strings.Contains(strings.ToLower(err.Error()), "denied") || strings.Contains(err.Error(), "0x80041003"):
		return "not_admin"
	}
	return "error"
}

// Collect relève les sauvegardes de la machine.
func Collect(env Env, version string) *snapshot.Snapshot {
	s := &snapshot.Snapshot{Schema: snapshot.Schema, Version: version, Collected: env.Now.UTC(),
		Host: snapshot.Host{Name: env.Hostname, Role: role(env.Registry)}, Products: []snapshot.Product{},
		Sources: []snapshot.Source{}, Jobs: []snapshot.Job{}, Volumes: []snapshot.Volume{}, Shadows: []snapshot.Shadow{}, Gaps: []snapshot.Gap{}}
	products(env.Registry, s)
	for _, src := range Sources {
		evs, err := env.Events.Query(winutil.EventQuery{Channel: src.Channel, IDs: src.IDs, Since: env.Now.Add(-Lookback), Max: 1000})
		st := snapshot.Source{Kind: src.Kind, Channel: src.Channel}
		if err != nil {
			// Un journal absent (logiciel non installé) n'est pas une lacune ;
			// un refus d'accès en est une si le journal est attendu.
			switch r := reason(err); {
			case r == "not_windows":
				s.AddGap("events", r, err.Error())
			case hasProduct(s, src.Kind) || (src.Kind == "wsb" && r == "not_admin"):
				s.AddGap("events:"+src.Kind, r, err.Error())
			}
			s.Sources = append(s.Sources, st)
			continue
		}
		st.Readable, st.Events = true, len(evs)
		for _, e := range evs {
			if o := Outcome(src.Kind, e); o != "" {
				s.Jobs = append(s.Jobs, snapshot.Job{Kind: src.Kind, Time: e.Time.UTC(), Outcome: o, EventID: e.ID, Detail: detail(e)})
			}
		}
		s.Sources = append(s.Sources, st)
	}
	if env.VSS != nil {
		vols, shadows, err := env.VSS.Read()
		if err != nil {
			s.AddGap("vss", reason(err), err.Error())
		} else {
			s.Volumes, s.Shadows, s.VSSRead = vols, shadows, true
		}
	}
	dedupGaps(s)
	return s
}

func dedupGaps(s *snapshot.Snapshot) {
	seen := map[string]bool{}
	out := s.Gaps[:0]
	for _, g := range s.Gaps {
		if seen[g.Area+g.Reason] {
			continue
		}
		seen[g.Area+g.Reason] = true
		out = append(out, g)
	}
	s.Gaps = out
}

func hasProduct(s *snapshot.Snapshot, kind string) bool {
	for _, p := range s.Products {
		if p.Kind == kind {
			return true
		}
	}
	return false
}

func role(r winutil.Registry) string {
	v, ok := winutil.GetString(r, winutil.HKLM, `SYSTEM\CurrentControlSet\Control\ProductOptions`, "ProductType")
	switch {
	case !ok:
		return ""
	case strings.EqualFold(v, "LanmanNT"):
		return "dc"
	case strings.EqualFold(v, "ServerNT"):
		return "server"
	}
	return "workstation"
}

var uninstallKeys = []string{
	`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
	`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
}

func products(r winutil.Registry, s *snapshot.Snapshot) {
	seen := map[string]bool{}
	var firstErr error
	for _, base := range uninstallKeys {
		keys, err := r.Subkeys(winutil.HKLM, base)
		if err != nil {
			if firstErr == nil && !errors.Is(err, winutil.ErrNotFound) {
				firstErr = err
			}
			continue
		}
		for _, k := range keys {
			path := base + `\` + k
			name, _ := winutil.GetString(r, winutil.HKLM, path, "DisplayName")
			kind := Kind(name)
			if kind == "" || seen[name] {
				continue
			}
			seen[name] = true
			ver, _ := winutil.GetString(r, winutil.HKLM, path, "DisplayVersion")
			pub, _ := winutil.GetString(r, winutil.HKLM, path, "Publisher")
			s.Products = append(s.Products, snapshot.Product{Kind: kind, Name: name, Version: ver, Publisher: pub})
		}
	}
	if firstErr != nil && len(s.Products) == 0 {
		s.AddGap("products", reason(firstErr), firstErr.Error())
	}
}
