package etai

import (
	"strconv"

	"github.com/maxb1906/socle/v2/app"
	"github.com/maxb1906/socle/v2/report"
	"github.com/maxb1906/socle/v2/suite"
)

// contract décrit l'interface machine (contrat suite v2) : bilan des
// sauvegardes de la machine, en lecture seule. La déclaration (3-2-1, test
// de restauration) n'est lue que si la console la passe en paramètre :
// aucune déclaration par défaut, pour ne jamais appliquer celle d'un autre client.
func contract() *app.Contract {
	return &app.Contract{Domain: "sauvegardes", Scope: suite.ScopeMachine, Profiles: []app.Profile{{
		Profile: suite.Profile{ID: "bilan",
			Label: suite.T3("Sauvegardes de la machine", "Back-ups van de machine", "Machine backups"),
			Admin: suite.AdminRecommended, Remote: true, DurationS: 20,
			Params: map[string]any{"declaration": "", "stale_hours": 48, "days": 7},
			Footprint: suite.T3("Lecture seule du registre, des journaux de sauvegarde et des clichés VSS (WMI).",
				"Alleen lezen van het register, de back-uplogboeken en de VSS-schaduwkopieën (WMI).",
				"Read-only access to the registry, backup event logs and VSS shadow copies (WMI).")},
		Run: func(c *app.Context, req *suite.Request) (*report.Report, error) {
			stale, _ := strconv.Atoi(req.Param("stale_hours", "48"))
			days, _ := strconv.Atoi(req.Param("days", "7"))
			d, err := loadDecl(req.Param("declaration", ""))
			if err != nil {
				return nil, err
			}
			return Report(c, Collect(), d, opts{stale: stale, days: days}), nil
		},
	}}}
}
