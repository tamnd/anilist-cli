package anilist

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the URI driver's pure string functions
// and the host wiring (mint, resolve), which need no network. The client's
// HTTP behaviour is covered in anilist_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "anilist" {
		t.Errorf("Scheme = %q, want anilist", info.Scheme)
	}
	if len(info.Hosts) == 0 {
		t.Error("Hosts is empty")
	}
	if info.Identity.Binary != "anilist" {
		t.Errorf("Identity.Binary = %q, want anilist", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct{ in, typ string }{
		{"16498", "media"},
		{"1", "media"},
	}
	for _, tc := range cases {
		typ, _, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ {
			t.Errorf("Classify(%q) = (%q, _, %v), want (%q, _, nil)",
				tc.in, typ, err, tc.typ)
		}
	}
}

func TestClassifyEmpty(t *testing.T) {
	_, _, err := Domain{}.Classify("")
	if err == nil {
		t.Error("Classify('') should return error")
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("media", "1")
	want := "https://anilist.co/anime/1"
	if err != nil || got != want {
		t.Errorf("Locate = (%q, %v), want (%q, nil)", got, err, want)
	}
}

func TestLocateUnknownType(t *testing.T) {
	_, err := Domain{}.Locate("unknown", "1")
	if err == nil {
		t.Error("Locate with unknown type should return error")
	}
}

// TestHostWiring mounts the driver in a kit Host and checks the round trip.
func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	got, err := h.ResolveOn("anilist", "42")
	if err != nil || got.String() != "anilist://media/42" {
		t.Errorf("ResolveOn = (%q, %v), want anilist://media/42", got.String(), err)
	}
}
