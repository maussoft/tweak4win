package tweak

import (
	"encoding/base64"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestCatalog(t *testing.T) {
	tabs := Tabs()
	if len(tabs) != 3 {
		t.Fatalf("%d tabs", len(tabs))
	}
	for _, p := range Lookup(tabs) {
		t.Error(p)
	}
	for _, tab := range tabs {
		if len(tab.Tweaks) < 10 {
			t.Errorf("%s: only %d tweaks", tab.Name, len(tab.Tweaks))
		}
		for _, tw := range tab.Tweaks {
			if !tab.Levels && tw.Level != Neutral {
				t.Errorf("%s: a level on a tab without levels", tw.ID)
			}
			if tab.Levels && tw.Level == Neutral {
				t.Errorf("%s: no level", tw.ID)
			}
			if strings.Contains(tw.About, "—") || strings.Contains(tw.Title, "—") {
				t.Errorf("%s: em dash", tw.ID)
			}
		}
	}
}

func TestLookupFindsProblems(t *testing.T) {
	bad := &Tab{Name: "Bad", Tweaks: []*Tweak{
		{ID: "a", Title: "A", About: "a", Category: "c", Values: []Value{{Key: `X\Y`, On: DW(1), Off: DW(1)}}},
		{ID: "a", Title: "A", About: "a", Category: "c"},
	}, Presets: []Preset{{Name: "P", Set: map[string]bool{"nope": true}}}}
	got := strings.Join(Lookup([]*Tab{bad}), "\n")
	for _, want := range []string{"duplicate ID a", "same applied and not applied", "exactly one", "names nope"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestStateOf(t *testing.T) {
	tw := &Tweak{Values: []Value{
		{On: DW(0), Off: DW(1)},
		{On: SZ("x"), Off: Absent},
	}}
	cases := []struct {
		cur  []Data
		want State
	}{
		{[]Data{DW(0), SZ("x")}, On},
		{[]Data{DW(1), Absent}, Off},
		{[]Data{Absent, Absent}, Off}, // not there is the default
		{[]Data{DW(0), Absent}, Partly},
		{[]Data{DW(7), SZ("x")}, Other},
		{[]Data{SZ("0"), SZ("x")}, Other}, // the wrong type
		{[]Data{DW(0)}, Unknown},
	}
	for i, c := range cases {
		if got := tw.StateOf(c.cur); got != c.want {
			t.Errorf("%d: %v, want %v", i, got, c.want)
		}
	}
}

func TestServiceState(t *testing.T) {
	s := &Service{Name: "X", Start: 2}
	if s.State(4) != On || s.State(2) != Off || s.State(3) != Other {
		t.Error("wrong service state")
	}
}

func TestByLevel(t *testing.T) {
	tws := []*Tweak{{ID: "r", Level: Recommended}, {ID: "l", Level: Limited}, {ID: "n", Level: NotRecommended}}
	if p := ByLevel("x", tws, Recommended); len(p.Set) != 1 || !p.Set["r"] {
		t.Errorf("recommended: %v", p.Set)
	}
	if p := ByLevel("x", tws, Limited); len(p.Set) != 2 || p.Set["n"] {
		t.Errorf("limited: %v", p.Set)
	}
}

func TestChanges(t *testing.T) {
	tw := &Tweak{Values: []Value{{Root: HKCU, Key: `A\B`, Name: "", On: SZ(""), Off: Absent}}}
	if got := tw.Changes()[0]; got != `HKCU\A\B\(Default) = "" (default (not set))` {
		t.Error(got)
	}
	tw = &Tweak{Service: &Service{Name: "WSearch", Start: 2, Delayed: true}}
	if got := tw.Changes()[0]; !strings.Contains(got, "delayed") {
		t.Error(got)
	}
}

func TestEncode(t *testing.T) {
	b, err := base64.StdEncoding.DecodeString(Encode("ab€"))
	if err != nil {
		t.Fatal(err)
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	if string(utf16.Decode(u)) != "ab€" {
		t.Errorf("%q", string(utf16.Decode(u)))
	}
	if !strings.Contains(RestoreScript, "Checkpoint-Computer") {
		t.Error("no checkpoint")
	}
}
