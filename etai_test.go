package etai_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maxb1906/etai"
	"github.com/maxb1906/socle/v2/app"
	"github.com/maxb1906/socle/v2/suite"
	"github.com/maxb1906/socle/v2/suite/conformance"
)

func TestSuiteConformance(t *testing.T) {
	exe := conformance.Build(t, "./cmd/etai", "")
	conformance.Test(t, conformance.Options{Command: []string{exe}, Tool: "etai", Deadline: time.Minute})
}

func TestSuiteWithDeclaration(t *testing.T) {
	exe := conformance.Build(t, "./cmd/etai", "")
	d, _ := filepath.Abs("testdata/declaration.yaml")
	conformance.Test(t, conformance.Options{Command: []string{exe}, Tool: "etai", Params: map[string]any{"declaration": d, "stale_hours": 24}})
}

func TestCLIAnalyse(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "r.json")
	var so, se bytes.Buffer
	code := app.RunCLI(etai.Tool(), []string{"analyse", "testdata/serveur.json", "--declaration", "testdata/declaration.yaml", "--json", out, "--lang", "en", "--data", dir}, nil, &so, &se)
	if code != suite.ExitFail {
		t.Fatalf("code %d : %s", code, se.String())
	}
	b, _ := os.ReadFile(out)
	var r struct{ Findings []struct{ Code string } }
	if err := json.Unmarshal(b, &r); err != nil || len(r.Findings) < 8 {
		t.Fatalf("%v %+v", err, r)
	}
	if code := app.RunCLI(etai.Tool(), []string{"analyse", "testdata/serveur.json", "--declaration", "absent.yaml", "--data", dir}, nil, &so, &se); code != suite.ExitUsage {
		t.Errorf("déclaration absente : %d", code)
	}
	so.Reset()
	if code := app.RunCLI(etai.Tool(), []string{"declaration", "--data", dir}, nil, &so, &se); code != 0 {
		t.Errorf("declaration : %d", code)
	}
}
