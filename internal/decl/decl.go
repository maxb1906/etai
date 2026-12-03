// Package decl lit la déclaration du technicien : ce qu'aucune lecture
// automatique ne prouve (nombre de copies, copie hors site, hors ligne ou
// immuable, date du dernier test de restauration).
package decl

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Declaration décrit la stratégie de sauvegarde déclarée.
type Declaration struct {
	// Copies : nombre de copies des données, production comprise (règle 3-2-1 : 3).
	Copies int `yaml:"copies"`
	// Supports : types de supports différents (2).
	Supports int `yaml:"supports"`
	// HorsSite : au moins une copie hors des locaux (1).
	HorsSite *bool `yaml:"hors_site"`
	// HorsLigne : au moins une copie hors ligne ou immuable (rançongiciels).
	HorsLigne *bool `yaml:"hors_ligne_ou_immuable"`
	// DernierTest : date du dernier test de restauration réussi (AAAA-MM-JJ).
	DernierTest string `yaml:"dernier_test_restauration"`
	// Centralisee : la sauvegarde de cette machine est faite ailleurs
	// (NAS, hyperviseur, service cloud), pas par un logiciel installé ici.
	Centralisee bool `yaml:"centralisee"`
	// Outil : description libre de la solution centralisée.
	Outil    string    `yaml:"outil"`
	Remarque string    `yaml:"remarque"`
	Source   string    `yaml:"-"`
	TestDate time.Time `yaml:"-"`
}

// Example est un modèle commenté (etai declaration --exemple).
const Example = `# Déclaration de la stratégie de sauvegarde (Étai)
# Ce que la machine ne peut pas prouver seule ; à remplir avec le client.
copies: 3                          # copies des données, production comprise
supports: 2                        # types de supports différents (disque, NAS, bande, cloud)
hors_site: true                    # une copie hors des locaux
hors_ligne_ou_immuable: true       # une copie déconnectée ou immuable
dernier_test_restauration: 2026-10-15
centralisee: false                 # true : sauvegardée par le NAS, l'hyperviseur ou un service cloud
outil: ""                          # ex. « Synology Hyper Backup vers C2 »
remarque: ""
`

// Load lit une déclaration YAML.
func Load(path string) (*Declaration, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b, path)
}

// Parse analyse une déclaration.
func Parse(b []byte, source string) (*Declaration, error) {
	var d Declaration
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil {
		return nil, fmt.Errorf("%s: %w", source, err)
	}
	d.Source = source
	if d.DernierTest != "" {
		t, err := time.Parse("2006-01-02", d.DernierTest)
		if err != nil {
			return nil, fmt.Errorf("%s: dernier_test_restauration %q : date AAAA-MM-JJ attendue", source, d.DernierTest)
		}
		d.TestDate = t
	}
	if d.Copies < 0 || d.Supports < 0 {
		return nil, fmt.Errorf("%s: nombres négatifs", source)
	}
	return &d, nil
}
