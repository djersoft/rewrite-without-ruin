package fees

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The test program can stand in for FEECALC. It looks up the answers
// that the real one gave.
func TestMain(m *testing.M) {
	if os.Getenv("PRETEND_FEECALC") != "" {
		pretend()
		return
	}
	os.Exit(m.Run())
}

func pretend() {
	in, _ := io.ReadAll(os.Stdin)
	legacy := os.Getenv("PRETEND_FEECALC")
	cases := lines(filepath.Join(legacy, "cases.txt"))
	answers := lines(filepath.Join(legacy, "fees.txt"))
	line := strings.TrimSpace(string(in))
	for i, c := range cases {
		if c[1:] != line[1:] { // the kind doesn't change the fee
			continue
		}
		fmt.Println(answers[i])
		if line[0] == 'C' {
			f, err := os.OpenFile("FEELOG",
				os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
			if err != nil {
				os.Exit(1)
			}
			fmt.Fprintf(f, "%s%s\n", line[1:8], answers[i])
			f.Close()
		}
		return
	}
	os.Exit(1)
}

func lines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Fields(string(data))
}

type recorded struct {
	charge bool
	Overdue
	fee Cents
	err error
}

// load returns what the real program did with each of the cases.
func load(t testing.TB) []recorded {
	t.Helper()
	answers := lines("../legacy/fees.txt")
	var all []recorded
	for i, c := range lines("../legacy/cases.txt") {
		n := func(s string) int {
			v, err := strconv.Atoi(s)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		r := recorded{charge: c[0] == 'C', fee: Cents(n(answers[i])),
			Overdue: Overdue{n(c[1:8]), c[8:9], n(c[9:12]),
				Cents(n(c[12:]))}}
		if r.fee == cannotCalculate {
			r.fee, r.err = 0, ErrUnknownClass
		}
		all = append(all, r)
	}
	if len(all) != 2000 || len(answers) != 2000 {
		t.Fatalf("%d cases, %d answers", len(all), len(answers))
	}
	return all
}

// contract is what any Calculator has to do. Both of ours are tested
// with it.
func contract(t *testing.T, c Calculator, log string, all []recorded) {
	ctx := context.Background()
	wantLog := ""
	for _, r := range all {
		do := c.Quote
		if r.charge {
			do = c.Charge
			if r.err == nil {
				wantLog += fmt.Sprintf("%07d%07d\n", r.Account, r.fee)
			}
		}
		got, err := do(ctx, r.Overdue)
		if got != r.fee || !errors.Is(err, r.err) {
			t.Errorf("%+v: got %d, %v; want %d, %v", r.Overdue, got,
				err, r.fee, r.err)
		}
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != wantLog {
		t.Error("FEELOG is different")
	}
}

func TestNew(t *testing.T) {
	log := filepath.Join(t.TempDir(), "FEELOG")
	contract(t, New{Log: log}, log, load(t))
}

func pretendOld(t *testing.T) (Old, string) {
	t.Helper()
	legacy, err := filepath.Abs("../legacy")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PRETEND_FEECALC", legacy)
	t.Setenv("GORACE", "atexit_sleep_ms=0") // or each run takes 1s
	dir := t.TempDir()
	return Old{Program: os.Args[0], Dir: dir},
		filepath.Join(dir, "FEELOG")
}

// known leaves out the classes that FEECALC can't handle. It writes
// those to FEELOG too, as a fee of $99,999.99.
func known(all []recorded) []recorded {
	var out []recorded
	for _, r := range all {
		if r.err == nil {
			out = append(out, r)
		}
	}
	return out
}

func TestOldPretend(t *testing.T) {
	old, log := pretendOld(t)
	contract(t, old, log, known(load(t))[:60])
}

// The same again with the real program, if there's a COBOL compiler.
func TestOldReal(t *testing.T) {
	old, log := realOld(t)
	contract(t, old, log, known(load(t)))
}

func realOld(t testing.TB) (Old, string) {
	t.Helper()
	cobc, err := exec.LookPath("cobc")
	if err != nil {
		t.Skip("no COBOL compiler")
	}
	dir := t.TempDir()
	program := filepath.Join(dir, "feecalc")
	out, err := exec.Command(cobc, "-x", "-o", program,
		"../legacy/FEECALC.cbl").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return Old{Program: program, Dir: dir}, filepath.Join(dir, "FEELOG")
}

func TestUnknownClass(t *testing.T) {
	old, log := pretendOld(t)
	var all []recorded
	for _, r := range load(t) {
		if r.err != nil && r.charge {
			all = append(all, r)
		}
	}
	r := all[0]
	fee, err := old.Charge(context.Background(), r.Overdue)
	if fee != 0 || err != ErrUnknownClass {
		t.Errorf("got %d, %v", fee, err)
	}
	// The old program has recorded it all the same.
	data, _ := os.ReadFile(log)
	want := fmt.Sprintf("%07d9999999\n", r.Account)
	if string(data) != want {
		t.Errorf("got %q", data)
	}
}

// What FEECALC really wrote.
func TestRecordedLog(t *testing.T) {
	want := map[string]int{"lines": 1000, "unknown": 67, "zero": 181}
	got := map[string]int{}
	for _, l := range lines("../legacy/feelog.txt") {
		got["lines"]++
		switch l[7:] {
		case "9999999":
			got["unknown"]++
		case "0000000":
			got["zero"]++
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v", got)
	}
}

// draft is a sensible first version, written from the rules as people
// describe them.
func draft(o Overdue) Cents {
	if o.Days <= 15 || o.Balance < 5_00 {
		return 0
	}
	rate := Cents(15)
	if o.Days > 60 {
		rate = 25
	}
	f := (o.Balance*rate + 500) / 1000 // to the nearest cent
	if o.Class == "S" {
		f /= 2
	}
	return min(max(f, 1_00), 250_00)
}

func TestDraft(t *testing.T) {
	wrong := map[string]int{}
	for _, r := range known(load(t)) {
		if draft(r.Overdue) != r.fee {
			wrong["all"]++
			if r.Class == "S" {
				wrong["senior"]++
			}
		}
	}
	if wrong["all"] != 656 || wrong["senior"] != 215 {
		t.Errorf("wrong: %v", wrong)
	}
	for _, tt := range []struct {
		o          Overdue
		old, draft Cents
	}{
		{Overdue{40048, "R", 16, 99_99}, 1_49, 1_50},
		{Overdue{40548, "C", 65, 227_97}, 5_69, 5_70},
		{Overdue{1, "S", 45, 10_00}, 50, 1_00},
		{Overdue{1, "S", 45, 99999_99}, 125_00, 250_00},
	} {
		old, err := fee(tt.o)
		if err != nil || old != tt.old || draft(tt.o) != tt.draft {
			t.Errorf("%+v: %d, %d", tt.o, old, draft(tt.o))
		}
	}
}

func TestSwitch(t *testing.T) {
	old, log := pretendOld(t)
	charge := &Switch{Old: old, New: New{Log: log}}
	all := known(load(t))[40:46]
	want := ""
	for i, r := range all {
		charge.UseNew(i%2 == 1)
		got, err := charge.Charge(context.Background(), r.Overdue)
		if err != nil || got != r.fee {
			t.Errorf("%+v: %d, %v", r, got, err)
		}
		want += fmt.Sprintf("%07d%07d\n", r.Account, r.fee)
	}
	data, _ := os.ReadFile(log)
	if string(data) != want {
		t.Errorf("got\n%s", data)
	}
}

func TestDoesNotFit(t *testing.T) {
	for _, o := range []Overdue{
		{Account: 1, Class: "R", Days: 1000, Balance: 1},
		{Account: 1, Class: "R", Days: 10, Balance: -500},
		{Account: 1, Class: "", Days: 1, Balance: 10_000_000_00},
	} {
		if line, err := record("Q", o); err == nil {
			t.Errorf("%q", line)
		}
	}
}

func BenchmarkOldReal(b *testing.B) {
	old, _ := realOld(b)
	benchmark(b, old)
}

func BenchmarkNew(b *testing.B) { benchmark(b, New{}) }

func benchmark(b *testing.B, c Calculator) {
	o := Overdue{40100, "R", 45, 123_45}
	for i := 0; i < b.N; i++ {
		if _, err := c.Quote(context.Background(), o); err != nil {
			b.Fatal(err)
		}
	}
}
