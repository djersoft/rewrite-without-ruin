package latefee

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// fees.txt is what LATEFEE.cbl itself wrote for every balance from
// $0.01 to $100.00, when compiled with GnuCOBOL 3.1.2.
func TestLegacyMatchesTheRealProgram(t *testing.T) {
	data, err := os.ReadFile("../legacy/fees.txt")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Fields(string(data))
	if len(lines) != 10_000 {
		t.Fatalf("got %d fees, want 10,000", len(lines))
	}
	for i, want := range lines {
		b := int64(i + 1)
		got := fmt.Sprintf("%07d%07d", b, Legacy(b))
		if got != want {
			t.Errorf("balance %d: got %s, want %s", b, got, want)
		}
	}
}
