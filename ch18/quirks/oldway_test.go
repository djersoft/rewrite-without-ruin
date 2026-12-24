package quirks

import (
	"reflect"
	"testing"
)

func TestOneClientAtATime(t *testing.T) {
	defer func(w *OldWay) { NoMinus = w }(NoMinus)
	NoMinus = &OldWay{}
	check := func(client string, cents int64, want string) {
		t.Helper()
		if got := Balance(client, cents); got != want {
			t.Errorf("%s, %d: got %s, want %s", client, cents, got,
				want)
		}
	}
	// Nobody has been updated yet. Only -500 counts as wrong.
	check("website", -500, "500")
	check("website", 700, "700")
	check("phone", -500, "500")
	check("somebody new", -500, "500")

	// The website is updated first. The phone line isn't affected.
	NoMinus.Ready("website", true)
	check("website", -500, "-500")
	check("website", 700, "700")
	check("phone", -500, "500")

	want := map[string]int{"website": 1, "phone": 2, "somebody new": 1}
	if got := NoMinus.StillUsed(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// The update had a problem, so the website goes back.
	NoMinus.Ready("website", false)
	check("website", -500, "500")

	NoMinus.Ready("website", true)
	NoMinus.Ready("phone", true)
	NoMinus.StillUsed()
	check("website", -500, "-500")
	check("phone", -500, "-500")
	if got := NoMinus.StillUsed(); len(got) != 0 {
		t.Errorf("nobody should need it anymore: %v", got)
	}
}
