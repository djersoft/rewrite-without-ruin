package oldfiles

import (
	"strings"
	"testing"

	"github.com/djersoft/rewrite-without-ruin/ch05/internal/billing"
)

func TestReadReadings(t *testing.T) {
	got, err := ReadReadings(strings.NewReader(
		"0010001R104200108400A\n0010006R998700001900E\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []billing.Reading{
		{Account: "0010001", Class: billing.Residential, Used: 4200},
		{Account: "0010006", Class: billing.Residential, Used: 3200,
			Estimated: true},
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestBadRecordsAreNamed(t *testing.T) {
	good := "0010001R104200108400A\n"
	for bad, want := range map[string]string{
		"0010002X104200108400A":  `line 2: unknown rate code 'X'`,
		"0010002R104200108400":   "line 2: 20 characters, want 21",
		"0010002R104200108400Z":  `line 2: unknown source 'Z'`,
		"001000AR104200108400A":  "line 2: account:",
		"0010002R-04200108400A":  "line 2: previous reading:",
		"0010002R10420010 400A":  "line 2: current reading:",
		"0010002R104200108400AA": "line 2: 22 characters, want 21",
	} {
		_, err := ReadReadings(strings.NewReader(good + bad))
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: got %v, want %s", bad, err, want)
		}
	}
}

func TestWriteBillsRefusesWhatWillNotFit(t *testing.T) {
	var b strings.Builder
	err := WriteBills(&b, []billing.Bill{
		{Account: "0010001", Used: 1, Amount: 1_000_000_000}})
	if err == nil {
		t.Error("want an error")
	}
}
