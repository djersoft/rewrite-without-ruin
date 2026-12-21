package inventory

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"testing"
)

// The output shown in section 3.3.
func ExampleScan() {
	f, err := os.Open("../legacy/BILLCALC.cbl")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	p, err := Scan(f)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("files:     ", p.Files)
	fmt.Println("calls:     ", p.Calls)
	fmt.Println("paragraphs:", len(p.Paragraphs))
	fmt.Println("unreached: ", p.Unreached())
	// Output:
	// files:      [READINGS BILLS]
	// calls:      []
	// paragraphs: 9
	// unreached:  [6000-DROUGHT-CHARGE]
}

func TestScanFollowsCallsCopiesAndGoTo(t *testing.T) {
	src := strings.Join([]string{
		`       DATA DIVISION.`,
		`           COPY CUSTREC.`,
		`       PROCEDURE DIVISION.`,
		`       MAIN-PARA.`,
		`      *    PERFORM OLD-PARA.`,
		`           CALL "LATEFEE" USING WS-BALANCE.`,
		`           GO TO FINISH-PARA.`,
		`       OLD-PARA.`,
		`           DISPLAY "OLD".`,
		`       FINISH-PARA.`,
		`           STOP RUN.`,
	}, "\n")
	p, err := Scan(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"LATEFEE"}; !slices.Equal(p.Calls, want) {
		t.Errorf("calls: got %v, want %v", p.Calls, want)
	}
	if want := []string{"CUSTREC"}; !slices.Equal(p.Copies, want) {
		t.Errorf("copies: got %v, want %v", p.Copies, want)
	}
	// OLD-PARA is only mentioned in a comment.
	want := []string{"OLD-PARA"}
	if got := p.Unreached(); !slices.Equal(got, want) {
		t.Errorf("unreached: got %v, want %v", got, want)
	}
}

// The known blind spot: a paragraph that's reached only by running on
// from the one above is reported as unreached.
func TestFallingThroughIsMissed(t *testing.T) {
	src := strings.Join([]string{
		`       PROCEDURE DIVISION.`,
		`       FIRST-PARA.`,
		`           DISPLAY "ONE".`,
		`       SECOND-PARA.`,
		`           STOP RUN.`,
	}, "\n")
	p, err := Scan(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"SECOND-PARA"}
	if got := p.Unreached(); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEmptySource(t *testing.T) {
	p, err := Scan(strings.NewReader(""))
	if err != nil || p.Unreached() != nil {
		t.Errorf("got %v, %v", p, err)
	}
}
