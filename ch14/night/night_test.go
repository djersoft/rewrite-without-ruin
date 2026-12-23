package night

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch04/golden"
)

var ctx = context.Background()

const legacy = "../../ch04/legacy/"

// replay stands in for an old program. It writes what the real one
// wrote. TestRealCOBOL runs the real ones, if there's a compiler.
func replay(from, name string) Program {
	return func(_ context.Context, dir string) error {
		return copyFile(from, filepath.Join(dir, name))
	}
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func setup(t *testing.T) *Night {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "READINGS", read(t, legacy+"night-readings.txt"))
	return Tallow(dir, replay(legacy+"night-bills.txt", "BILLS"),
		replay("../legacy/night-report.txt", "REPORT"))
}

func notes(t *testing.T, n *Night) []string {
	t.Helper()
	log, err := ReadLog(n.Dir)
	if err != nil {
		t.Fatal(err)
	}
	var s []string
	for _, d := range log.Steps {
		s = append(s, d.Name+": "+d.Note)
	}
	return s
}

func mustRun(t *testing.T, n *Night, date string) {
	t.Helper()
	if err := n.Run(ctx, date); err != nil {
		t.Fatal(err)
	}
}

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want %q", err, want)
	}
}

// The last link first: a new report from the old bills.
func TestLastLinkFirst(t *testing.T) {
	n := setup(t)
	n.Steps[1].Use = New
	mustRun(t, n, "2026-12-21")
	if got := strings.Join(notes(t, n), "; "); got !=
		"bills: old; report: new" {
		t.Error(got)
	}
	got := golden.MaskRunTime(read(t, filepath.Join(n.Dir, "REPORT")))
	want := golden.MaskRunTime(read(t, "../legacy/night-report.txt"))
	if got != want {
		t.Error("the new report is different")
	}
}

func TestBoth(t *testing.T) {
	n := setup(t)
	n.Steps[0].Use = Both
	mustRun(t, n, "2026-12-21")
	if got := notes(t, n)[0]; got !=
		"bills: old, and BILLS.NEW is different" { // the hydrants
		t.Error(got)
	}
	if read(t, filepath.Join(n.Dir, "BILLS")) !=
		read(t, legacy+"night-bills.txt") {
		t.Error("the old bills should be the ones that count")
	}
}

// The new program breaks, and the night goes on without it.
func TestFallsBack(t *testing.T) {
	n := setup(t)
	n.Steps[0].Use = New
	n.Steps[0].New = func(_ context.Context, dir string) error {
		write(t, dir, "BILLS", "half a fi")
		return errors.New("no more memory")
	}
	mustRun(t, n, "2026-12-21")
	if got := notes(t, n)[0]; got != "bills: old, because the new one"+
		" failed: no more memory" {
		t.Error(got)
	}
	if read(t, filepath.Join(n.Dir, "BILLS")) !=
		read(t, legacy+"night-bills.txt") {
		t.Error("the old program's bills aren't there")
	}
}

// It "works", but there's hardly anything in the file.
func TestTooFewRecords(t *testing.T) {
	n := setup(t)
	n.Steps[0].Old = func(_ context.Context, dir string) error {
		write(t, dir, "BILLS", "")
		return nil
	}
	wantError(t, n.Run(ctx, "2026-12-21"),
		"BILLS has 0 records, and it should have 1800 to 2200")
	if _, err := os.Stat(filepath.Join(n.Dir, "BILLS")); err == nil {
		t.Error("the bad file got out")
	}
}

func TestCarriesOn(t *testing.T) {
	n := setup(t)
	bills, tries := 0, 0
	oldBills, oldReport := n.Steps[0].Old, n.Steps[1].Old
	n.Steps[0].Old = func(ctx context.Context, dir string) error {
		bills++
		return oldBills(ctx, dir)
	}
	n.Steps[1].Old = func(ctx context.Context, dir string) error {
		if tries++; tries == 1 {
			return errors.New("the printer is on fire")
		}
		return oldReport(ctx, dir)
	}
	wantError(t, n.Run(ctx, "2026-12-21"), "report: the printer")
	wantError(t, Finished(n.Dir, "2026-12-21"), "steps done: 1")
	wantError(t, n.Run(ctx, "2026-12-22"), "2026-12-21 never finished")
	mustRun(t, n, "2026-12-21")
	mustRun(t, n, "2026-12-21") // there's nothing left to do
	if bills != 1 || tries != 2 {
		t.Errorf("bills ran %d times, the report %d", bills, tries)
	}
	if err := Finished(n.Dir, "2026-12-21"); err != nil {
		t.Error(err)
	}
	wantError(t, Finished(n.Dir, "2026-12-22"),
		"the last night that ran was 2026-12-21")
}

func TestYesterdaysFile(t *testing.T) {
	n := setup(t)
	mustRun(t, n, "2026-12-21")
	// The new readings haven't arrived, so the old file is still there.
	wantError(t, n.Run(ctx, "2026-12-22"),
		"READINGS is the same file as last night")
	write(t, n.Dir, "READINGS",
		read(t, legacy+"night-readings.txt")+"0042001R000000000100A\n")
	mustRun(t, n, "2026-12-22")
}

func TestSomebodyChangesAFile(t *testing.T) {
	n := setup(t)
	good := n.Steps[1].Old
	n.Steps[1].Old = func(context.Context, string) error {
		return errors.New("out of paper")
	}
	wantError(t, n.Run(ctx, "2026-12-21"), "out of paper")
	write(t, n.Dir, "BILLS", "0040001089702000000001\n")
	n.Steps[1].Old = good
	wantError(t, n.Run(ctx, "2026-12-21"), "BILLS has changed")
}

// A program that hangs is stopped, and the old one takes over.
func TestTimeLimit(t *testing.T) {
	n := setup(t)
	n.Steps[0].Use, n.Steps[0].Limit = New, 50*time.Millisecond
	n.Steps[0].New = func(ctx context.Context, _ string) error {
		<-ctx.Done()
		return ctx.Err()
	}
	mustRun(t, n, "2026-12-21")
	if got := notes(t, n)[0]; !strings.HasPrefix(got, "bills: old,") {
		t.Error(got)
	}
}

func TestForecast(t *testing.T) {
	n := setup(t)
	clock := time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC)
	n.Now = func() time.Time { return clock }
	forecast := func(log *Log) string {
		return n.Forecast(log).Format("15:04")
	}
	if got := forecast(&Log{}); got != "01:55" {
		t.Error(got)
	}
	// Tonight, the bills take four hours instead of 40 minutes.
	clock = clock.Add(4 * time.Hour)
	log := &Log{Steps: []Done{{Name: "bills"}}}
	if got := forecast(log); got != "05:15" {
		t.Error(got)
	}
}

// compile returns an old program, compiled from its source.
func compile(t *testing.T, source string) Program {
	t.Helper()
	if _, err := exec.LookPath("cobc"); err != nil {
		t.Skip("there's no COBOL compiler")
	}
	path := filepath.Join(t.TempDir(), "program")
	out, err := exec.Command("cobc", "-x", "-o", path, source).
		CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return Command(path)
}

// The same chain with the real old programs, in all four combinations.
func TestRealCOBOL(t *testing.T) {
	bills := compile(t, "../../ch03/legacy/BILLCALC.cbl")
	report := compile(t, legacy+"BILLRPT.cbl")
	want := golden.MaskRunTime(read(t, "../legacy/night-report.txt"))
	for _, use := range [][2]Use{{Old, Old}, {Old, New}, {New, Old},
		{New, New}} {
		n := setup(t)
		n.Steps[0].Old, n.Steps[1].Old = bills, report
		n.Steps[0].Use, n.Steps[1].Use = use[0], use[1]
		mustRun(t, n, "2026-12-21")
		got := golden.MaskRunTime(read(t,
			filepath.Join(n.Dir, "REPORT")))
		// With the new bills, the hydrants are free.
		if same := got == want; same != (use[0] == Old) {
			t.Errorf("%v: same report: %v", use, same)
		}
	}
}

// What the old report program does with an empty file.
func TestRealCOBOLWithNothing(t *testing.T) {
	report := compile(t, legacy+"BILLRPT.cbl")
	dir := t.TempDir()
	write(t, dir, "BILLS", "")
	err := report(ctx, dir)
	if err != nil {
		t.Errorf("it noticed: %v", err)
	}
	if got := read(t, filepath.Join(dir, "REPORT")); !strings.HasSuffix(
		got, "\nTOTAL                $0.00\n") {
		t.Error(got)
	}
}
