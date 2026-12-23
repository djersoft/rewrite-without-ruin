package night

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/djersoft/rewrite-without-ruin/ch03/billcalc"
	"github.com/djersoft/rewrite-without-ruin/ch04/billing"
)

// NewBills is the new bill calculation from Chapter 4.
func NewBills(_ context.Context, dir string) error {
	lines, err := readLines(filepath.Join(dir, "READINGS"))
	if err != nil {
		return err
	}
	var readings []billcalc.Reading
	for _, line := range lines {
		r, err := billcalc.ParseReading(line)
		if err != nil {
			return err
		}
		readings = append(readings, r)
	}
	bills := billing.Records(readings, billing.Current().Amount)
	return os.WriteFile(filepath.Join(dir, "BILLS"),
		[]byte(strings.Join(bills, "\n")+"\n"), 0o644)
}

// NewReport prints the report from the file of bills.
func NewReport(_ context.Context, dir string) error {
	lines, err := readLines(filepath.Join(dir, "BILLS"))
	if err != nil {
		return err
	}
	var bills []billcalc.Bill
	for _, line := range lines {
		var n [3]int64
		for i, field := range []string{line[:7], line[7:13],
			line[13:]} {
			n[i], err = strconv.ParseInt(field, 10, 64)
			if err != nil {
				return err
			}
		}
		bills = append(bills, billcalc.Bill{Account: n[0], Usage: n[1],
			Amount: n[2]})
	}
	now := time.Now()
	report := billing.Report(bills, now.Format("2006/01/02"),
		now.Format("15/04/05"))
	return os.WriteFile(filepath.Join(dir, "REPORT"), []byte(report),
		0o644)
}

func readLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"),
		"\n"), nil
}

// Tallow is the chain at Tallow Creek, as far as this book shows it.
func Tallow(dir string, oldBills, oldReport Program) *Night {
	return &Night{Dir: dir, Steps: []Step{
		{
			Name: "bills", In: []string{"READINGS"},
			Out: []string{"BILLS"},
			Old: oldBills, New: NewBills,
			Check: Records("BILLS", 1800, 2200),
			Usual: 40 * time.Minute, Limit: 2 * time.Hour,
		},
		{
			Name: "report", In: []string{"BILLS"},
			Out: []string{"REPORT"},
			Old: oldReport, New: NewReport,
			Check: Records("REPORT", 1802, 2202),
			Usual: 15 * time.Minute, Limit: time.Hour,
		},
	}}
}
