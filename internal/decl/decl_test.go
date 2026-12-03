package decl

import "testing"

func TestExampleParses(t *testing.T) {
	d, err := Parse([]byte(Example), "exemple")
	if err != nil || d.Copies != 3 || d.HorsSite == nil || !*d.HorsSite || d.TestDate.IsZero() {
		t.Fatal(d, err)
	}
}

func TestErrors(t *testing.T) {
	for _, s := range []string{"copies: trois\n", "inconnu: 1\n", "dernier_test_restauration: 15/10/2026\n", "copies: -1\n"} {
		if _, err := Parse([]byte(s), "x"); err == nil {
			t.Errorf("%q accepté", s)
		}
	}
}
