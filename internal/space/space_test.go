package space

import (
	"os"
	"testing"
)

func TestDefaultAndGuests(t *testing.T) {
	st := Store{Dir: t.TempDir()}
	def, err := st.Default()
	if err != nil {
		t.Fatal(err)
	}
	if def.IsGuest() {
		t.Fatal("default space must not be a guest")
	}
	if err := st.Remove(def); err == nil {
		t.Fatal("removing the default space must fail")
	}

	p := NewProfile("Stream", "Main", "Show")
	if err := def.SaveProfiles([]Profile{p}); err != nil {
		t.Fatal(err)
	}
	again, err := st.Default()
	if err != nil {
		t.Fatal(err)
	}
	ps, err := again.LoadProfiles()
	if err != nil || len(ps) != 1 || ps[0].ID != p.ID {
		t.Fatalf("profiles = %+v, %v", ps, err)
	}

	g, err := st.NewGuest("test.slprofile")
	if err != nil {
		t.Fatal(err)
	}
	gs, err := st.Guests()
	if err != nil || len(gs) != 1 || gs[0].ID != g.ID {
		t.Fatalf("guests = %+v, %v", gs, err)
	}
	if err := st.Remove(g); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(g.Root); !os.IsNotExist(err) {
		t.Fatal("guest space still exists")
	}
}

func TestOpenRejectsTraversal(t *testing.T) {
	st := Store{Dir: t.TempDir()}
	for _, id := range []string{"", "..", "../x", `a\b`} {
		if _, err := st.Open(id); err == nil {
			t.Errorf("Open(%q) should fail", id)
		}
	}
}

func TestStartVersion(t *testing.T) {
	for _, c := range []struct {
		p    Profile
		want string
	}{
		{Profile{}, ""},
		{Profile{LastOBSVersion: "31.0.2"}, "31.0.2"},
		{Profile{LastOBSVersion: "31.0.2", StartOBSVersion: "32.0.1"}, "32.0.1"},
		{Profile{LastOBSVersion: "31.0.2", StartOBSVersion: "32.0.1", OBSVersion: "30.2.3"}, "30.2.3"},
	} {
		if got := c.p.StartVersion(); got != c.want {
			t.Errorf("%+v: got %q, want %q", c.p, got, c.want)
		}
	}
}
