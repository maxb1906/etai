// Package snapshot est le relevé des sauvegardes d'une machine : logiciels
// détectés, résultats des travaux lus dans les journaux, volumes et clichés
// VSS, plus les lacunes. L'analyse ne travaille que sur ce relevé.
package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Schema identifie le format du relevé.
const Schema = "etai-snapshot-1"

// Snapshot est le relevé d'une machine.
type Snapshot struct {
	Schema    string    `json:"schema"`
	Version   string    `json:"version"`
	Collected time.Time `json:"collected"`
	Host      Host      `json:"host"`
	Products  []Product `json:"products"`
	Sources   []Source  `json:"sources"`
	Jobs      []Job     `json:"jobs"`
	Volumes   []Volume  `json:"volumes"`
	Shadows   []Shadow  `json:"shadows"`
	// VSSRead : volumes et clichés lus (droits administrateur sous Windows).
	VSSRead bool  `json:"vss_read"`
	Gaps    []Gap `json:"gaps"`
}

// Host décrit la machine.
type Host struct {
	Name string `json:"name"`
	// Role : workstation | server | dc (ProductType).
	Role string `json:"role"`
}

// Server indique un serveur (contrôleur de domaine compris).
func (h Host) Server() bool { return h.Role == "server" || h.Role == "dc" }

// Product est un logiciel de sauvegarde installé.
type Product struct {
	Kind      string `json:"kind"` // veeam-agent, veeam-br, acronis…
	Name      string `json:"name"`
	Version   string `json:"version,omitempty"`
	Publisher string `json:"publisher,omitempty"`
}

// Source est un journal d'événements de travaux de sauvegarde.
type Source struct {
	Kind     string `json:"kind"` // wsb, veeam-agent, veeam-br
	Channel  string `json:"channel"`
	Readable bool   `json:"readable"`
	Events   int    `json:"events"`
}

// Issues d'un travail.
const (
	Success = "success"
	Warning = "warning"
	Failure = "failure"
)

// Job est le résultat d'un travail de sauvegarde lu dans un journal.
type Job struct {
	Kind    string    `json:"kind"`
	Time    time.Time `json:"time"`
	Outcome string    `json:"outcome"`
	EventID int       `json:"event_id"`
	Detail  string    `json:"detail,omitempty"`
}

// Volume est un volume local fixe.
type Volume struct {
	ID         string `json:"id"` // \\?\Volume{…}\
	Letter     string `json:"letter,omitempty"`
	Label      string `json:"label,omitempty"`
	FileSystem string `json:"fs"`
	Capacity   uint64 `json:"capacity"`
	Free       uint64 `json:"free"`
	System     bool   `json:"system"`
}

// Name renvoie la lettre du volume, à défaut son identifiant.
func (v Volume) Name() string {
	if v.Letter != "" {
		return v.Letter
	}
	return v.ID
}

// Shadow est un cliché instantané VSS.
type Shadow struct {
	Volume  string    `json:"volume"` // identifiant du volume (Win32_ShadowCopy.VolumeName)
	Created time.Time `json:"created"`
}

// Gap est une partie non relevée.
type Gap struct {
	Area   string `json:"area"`   // products, events:<kind>, vss
	Reason string `json:"reason"` // not_admin, not_windows, error
	Detail string `json:"detail,omitempty"`
}

// AddGap consigne une lacune.
func (s *Snapshot) AddGap(area, reason, detail string) {
	s.Gaps = append(s.Gaps, Gap{Area: area, Reason: reason, Detail: detail})
}

// Load lit un relevé.
func Load(path string) (*Snapshot, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if s.Schema != Schema {
		return nil, fmt.Errorf("%s: schéma %q inattendu (attendu %q)", path, s.Schema, Schema)
	}
	return &s, nil
}

// Save écrit le relevé.
func (s *Snapshot) Save(path string) error {
	b, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
