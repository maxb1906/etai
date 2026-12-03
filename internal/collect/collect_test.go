package collect

import (
	"errors"
	"testing"
	"time"

	"github.com/maxb1906/etai/internal/snapshot"
	"github.com/maxb1906/socle/v2/winutil"
)

var now = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

type fakeVSS struct {
	v   []snapshot.Volume
	s   []snapshot.Shadow
	err error
}

func (f fakeVSS) Read() ([]snapshot.Volume, []snapshot.Shadow, error) { return f.v, f.s, f.err }

func registry(productType string, names ...string) *winutil.MemRegistry {
	r := winutil.NewMemRegistry()
	_ = r.Set(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\ProductOptions`, winutil.SZ("ProductType", productType))
	for i, n := range names {
		base := uninstallKeys[i%2] + `\{app-` + string(rune('a'+i)) + `}`
		_ = r.Set(winutil.HKLM, base, winutil.SZ("DisplayName", n))
		_ = r.Set(winutil.HKLM, base, winutil.SZ("DisplayVersion", "1.0"))
	}
	return r
}

func ev(ch string, id, level int, ago time.Duration, data map[string]string) winutil.Event {
	return winutil.Event{Channel: ch, ID: id, Level: level, Time: now.Add(-ago), Data: data}
}

func TestKind(t *testing.T) {
	for name, want := range map[string]string{
		"Veeam Agent for Microsoft Windows": "veeam-agent", "Acronis Cyber Protect Agent": "acronis",
		"Synology Active Backup for Business Agent": "synology-abb", "Macrium Reflect Free": "macrium",
		"Acronis Disk Director": "", "Mozilla Firefox": "", "Backup Manager": "cove",
	} {
		if got := Kind(name); got != want {
			t.Errorf("%s : %q", name, got)
		}
	}
}

func TestOutcome(t *testing.T) {
	cases := []struct {
		kind string
		e    winutil.Event
		want string
	}{
		{"wsb", winutil.Event{ID: 4, Level: 4}, snapshot.Success},
		{"wsb", winutil.Event{ID: 5, Level: 2}, snapshot.Failure},
		{"wsb", winutil.Event{ID: 1, Level: 4}, ""},
		{"wsb", winutil.Event{ID: 8, Level: 3}, snapshot.Warning},
		{"veeam-agent", winutil.Event{ID: 190, Level: 4, Data: map[string]string{"param2": "Success"}}, snapshot.Success},
		{"veeam-agent", winutil.Event{ID: 190, Level: 4, Data: map[string]string{"param2": "Failed"}}, snapshot.Failure},
		{"veeam-br", winutil.Event{ID: 190, Level: 3}, snapshot.Warning},
		{"veeam-br", winutil.Event{ID: 150, Level: 4}, ""},
	}
	for _, c := range cases {
		if got := Outcome(c.kind, c.e); got != c.want {
			t.Errorf("%s %+v : %q", c.kind, c.e, got)
		}
	}
}

func TestCollectServer(t *testing.T) {
	events := &winutil.FakeEvents{Events: []winutil.Event{
		ev("Microsoft-Windows-Backup", 4, 4, 30*time.Hour, nil),
		ev("Microsoft-Windows-Backup", 5, 2, 6*time.Hour, map[string]string{"HResult": "0x80780119"}),
		ev("Veeam Agent", 190, 4, 3*time.Hour, map[string]string{"param1": "Job", "param2": "Success"}),
	}, Err: map[string]error{"Veeam Backup": errors.New("The specified channel could not be found")}}
	vss := fakeVSS{v: []snapshot.Volume{{ID: `\\?\Volume{1}\`, Letter: "D:", FileSystem: "NTFS", Capacity: 500 << 30}},
		s: []snapshot.Shadow{{Volume: `\\?\Volume{1}\`, Created: now.Add(-24 * time.Hour)}}}
	s := Collect(Env{Registry: registry("ServerNT", "Veeam Agent for Microsoft Windows", "7-Zip"), Events: events, VSS: vss, Hostname: "SRV-01", Now: now}, "test")
	if s.Host.Role != "server" || s.Host.Name != "SRV-01" {
		t.Errorf("host %+v", s.Host)
	}
	if len(s.Products) != 1 || s.Products[0].Kind != "veeam-agent" || s.Products[0].Version != "1.0" {
		t.Errorf("produits %+v", s.Products)
	}
	if len(s.Jobs) != 3 || !s.VSSRead || len(s.Shadows) != 1 {
		t.Errorf("jobs %+v vss %v", s.Jobs, s.VSSRead)
	}
	if len(s.Gaps) != 0 {
		t.Errorf("lacunes %+v (Veeam B&R absent : pas une lacune)", s.Gaps)
	}
}

func TestCollectNotAdmin(t *testing.T) {
	events := &winutil.FakeEvents{Err: map[string]error{"Microsoft-Windows-Backup": errors.New("Access is denied."), "Veeam Agent": errors.New("Access is denied.")}}
	s := Collect(Env{Registry: registry("WinNT", "Veeam Agent for Microsoft Windows"), Events: events, VSS: fakeVSS{err: errors.New("WMI 0x80041003 access denied")}, Now: now}, "test")
	got := map[string]string{}
	for _, g := range s.Gaps {
		got[g.Area] = g.Reason
	}
	if got["events:wsb"] != "not_admin" || got["events:veeam-agent"] != "not_admin" || got["vss"] != "not_admin" || s.Host.Role != "workstation" {
		t.Errorf("%+v", s.Gaps)
	}
}

func TestCollectNotWindows(t *testing.T) {
	s := Collect(Env{Registry: winutil.SystemRegistry(), Events: &winutil.FakeEvents{Err: map[string]error{
		"Microsoft-Windows-Backup": winutil.ErrNotWindows, "Veeam Agent": winutil.ErrNotWindows, "Veeam Backup": winutil.ErrNotWindows}},
		VSS: SystemVSS(), Now: now}, "test")
	if len(s.Gaps) != 3 { // products, events (une fois), vss
		t.Errorf("%+v", s.Gaps)
	}
}

func TestParseCIMDate(t *testing.T) {
	got, err := ParseCIMDate("20261201083000.000000+060")
	if err != nil || !got.Equal(time.Date(2026, 12, 1, 7, 30, 0, 0, time.UTC)) {
		t.Fatal(got, err)
	}
	if _, err := ParseCIMDate("2026"); err == nil {
		t.Fatal("date courte acceptée")
	}
}
