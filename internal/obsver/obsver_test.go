package obsver

import (
	"encoding/json"
	"testing"
)

func TestOrdering(t *testing.T) {
	ordered := []string{
		"30.2.3",
		"33.0.0-beta5",
		"33.0.0-beta10",
		"33.0.0-rc1",
		"33.0.0",
		"33.0.1",
	}
	for i := 0; i < len(ordered)-1; i++ {
		a, b := MustParse(ordered[i]), MustParse(ordered[i+1])
		if !a.Less(b) {
			t.Errorf("expected %s < %s", a, b)
		}
	}
}

func TestParseKeepsSpelling(t *testing.T) {
	v := MustParse("v33.0.0-beta5")
	if v.String() != "33.0.0-beta5" {
		t.Fatalf("String() = %q", v.String())
	}
	if !v.Prerelease() {
		t.Fatal("expected prerelease")
	}
}

func TestInRangeUsesCore(t *testing.T) {
	beta := MustParse("33.0.0-beta3")
	if !beta.InRange("33.0.0", "") {
		t.Error("beta of 33.0.0 should satisfy obs_min 33.0.0")
	}
	if beta.InRange("", "33.0.0") {
		t.Error("beta of 33.0.0 should not satisfy obs_max 33.0.0 (exclusive)")
	}
	if !MustParse("32.2.2").InRange("30.0.0", "33.0.0") {
		t.Error("32.2.2 should be in [30, 33)")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	type doc struct {
		V Version `json:"v"`
	}
	in := doc{V: MustParse("31.1.2")}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"v":"31.1.2"}` {
		t.Fatalf("marshal = %s", b)
	}
	var out doc
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if !out.V.Equal(in.V) {
		t.Fatalf("round trip mismatch: %s", out.V)
	}
}

func TestSortDesc(t *testing.T) {
	vs := []Version{MustParse("31.0.0"), MustParse("33.0.1"), MustParse("32.2.2")}
	SortDesc(vs)
	if vs[0].String() != "33.0.1" || vs[2].String() != "31.0.0" {
		t.Fatalf("unexpected order: %v", vs)
	}
}
