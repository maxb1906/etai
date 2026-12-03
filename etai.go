// Package etai audite les sauvegardes d'une machine Windows en lecture
// seule (suite Géomètre, slug provisoire) : logiciels, réussite des travaux,
// clichés VSS, règle 3-2-1, copie hors ligne et test de restauration
// (déclarés).
package etai

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/maxb1906/etai/internal/analyse"
	"github.com/maxb1906/etai/internal/collect"
	"github.com/maxb1906/etai/internal/decl"
	_ "github.com/maxb1906/etai/internal/loc" // catalogues
	"github.com/maxb1906/etai/internal/snapshot"
	"github.com/maxb1906/socle/v2/app"
	"github.com/maxb1906/socle/v2/buildinfo"
	"github.com/maxb1906/socle/v2/report"
	"github.com/maxb1906/socle/v2/winutil"
)

// ID est l'identifiant de l'outil.
const ID = "etai"

// Tool renvoie la définition d'Étai.
func Tool() *app.Tool {
	return &app.Tool{ID: ID, Suite: "geometre", TitleKey: "etai.title",
		Commands: []app.Command{
			{Name: "audit", Summary: "etai.cmd.audit", Usage: "[--declaration <fichier.yaml>] [--stale-hours 48] [--days 7] [--save <relevé.json>]", Run: cmdAudit},
			{Name: "analyse", Summary: "etai.cmd.analyse", Usage: "<relevé.json> [--declaration <fichier.yaml>] [--stale-hours 48] [--days 7]", Run: cmdAnalyse},
			{Name: "declaration", Summary: "etai.cmd.declaration", Usage: "", Run: cmdDeclaration},
		},
		Contract: contract(),
	}
}

type opts struct {
	decl  string
	stale int
	days  int
	save  string
}

func flags(name string, o *opts) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.StringVar(&o.decl, "declaration", "", "")
	fs.IntVar(&o.stale, "stale-hours", 48, "")
	fs.IntVar(&o.days, "days", 7, "")
	fs.StringVar(&o.save, "save", "", "")
	return fs
}

// Collect relève la machine courante.
func Collect() *snapshot.Snapshot {
	host, _ := os.Hostname()
	env := collect.Env{Registry: winutil.SystemRegistry(), Events: winutil.SystemEvents(), VSS: collect.SystemVSS(), Hostname: host, Now: time.Now()}
	return collect.Collect(env, buildinfo.Version)
}

func cmdAudit(c *app.Context, args []string) (*report.Report, error) {
	var o opts
	pos, err := app.ParseFlags(flags("audit", &o), args)
	if err != nil {
		return nil, err
	}
	if len(pos) > 0 {
		return nil, app.Usagef("%s", c.T("etai.err.args"))
	}
	d, err := loadDecl(o.decl)
	if err != nil {
		return nil, err
	}
	s := Collect()
	if o.save != "" {
		if err := s.Save(o.save); err != nil {
			return nil, err
		}
	}
	return Report(c, s, d, o), nil
}

func cmdAnalyse(c *app.Context, args []string) (*report.Report, error) {
	var o opts
	pos, err := app.ParseFlags(flags("analyse", &o), args)
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, app.Usagef("%s", c.T("etai.err.snapshot"))
	}
	s, err := snapshot.Load(pos[0])
	if err != nil {
		return nil, app.Usagef("%v", err)
	}
	d, err := loadDecl(o.decl)
	if err != nil {
		return nil, err
	}
	return Report(c, s, d, o), nil
}

func cmdDeclaration(c *app.Context, args []string) (*report.Report, error) {
	if len(args) > 0 {
		return nil, app.Usagef("%s", c.T("etai.err.args"))
	}
	_, err := fmt.Fprint(os.Stdout, decl.Example)
	return nil, err
}

func loadDecl(path string) (*decl.Declaration, error) {
	if path == "" {
		return nil, nil
	}
	abs, _ := filepath.Abs(path)
	d, err := decl.Load(abs)
	if err != nil {
		return nil, app.Usagef("%v", err)
	}
	return d, nil
}

// Report produit le rapport d'un relevé.
func Report(c *app.Context, s *snapshot.Snapshot, d *decl.Declaration, o opts) *report.Report {
	r := c.NewReport("etai.report")
	if s.Host.Name != "" {
		r.Host.Name = s.Host.Name
	}
	analyse.Analyse(r, s, d, c.T, time.Now(), analyse.Options{StaleHours: o.stale, FailDays: o.days})
	return r
}
