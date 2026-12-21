package golden

import (
	"strings"
	"testing"
)

var layout = []Field{{"id", 0, 2}, {"amount", 2, 5}}

func TestCompareNamesTheField(t *testing.T) {
	diffs, err := Compare(
		[]string{"01100", "02200"}, []string{"01100", "02201"}, layout)
	if err != nil || len(diffs) != 1 {
		t.Fatalf("got %v, %v", diffs, err)
	}
	want := "line 2, 02: amount was 200, now 201"
	if got := diffs[0].String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCompareRefusesWhatItCannotLineUp(t *testing.T) {
	for name, got := range map[string][]string{
		"missing record": {"01100"},
		"short record":   {"01100", "0220"},
		"long record":    {"01100", "022000"},
	} {
		_, err := Compare([]string{"01100", "02200"}, got, layout)
		if err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

// Approving a difference approves one new value, not any value.
func TestApprovalIsForOneValue(t *testing.T) {
	label := func(Diff) string { return "hydrant" }
	ok := []Approved{{Label: "hydrant", Field: "amount", Got: "000"}}
	diffs := []Diff{
		{1, "01", "amount", "100", "000"},
		{2, "02", "amount", "100", "007"},
		{3, "03", "id", "03", "000"},
	}
	got := Unexplained(diffs, label, ok)
	if len(got) != 2 || got[0].Line != 2 || got[1].Line != 3 {
		t.Errorf("got %v", got)
	}
}

func TestMaskOnlyTouchesTheRunTime(t *testing.T) {
	in := "BILLS RUN 2026/12/21 02/00/07\n0010001 $29.64\n" +
		"NOTE RUN 2026/12/21 02/00/07\n"
	got := MaskRunTime(in)
	if !strings.HasPrefix(got, "BILLS RUN (date and time)\n0010001") ||
		!strings.HasSuffix(got, "NOTE RUN 2026/12/21 02/00/07\n") {
		t.Errorf("got %q", got)
	}
}
