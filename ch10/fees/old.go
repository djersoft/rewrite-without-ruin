package fees

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Old runs the COBOL program FEECALC once for each fee.
type Old struct {
	Program string // the full path
	Dir     string // where it keeps FEELOG
}

// cannotCalculate is what FEECALC answers for a class it doesn't know.
const cannotCalculate = 99999_99

func (c Old) Quote(ctx context.Context, o Overdue) (Cents, error) {
	return c.run(ctx, "Q", o)
}

func (c Old) Charge(ctx context.Context, o Overdue) (Cents, error) {
	return c.run(ctx, "C", o)
}

func (c Old) run(ctx context.Context, kind string, o Overdue) (
	Cents, error) {
	line, err := record(kind, o)
	if err != nil {
		return 0, err
	}
	cmd := exec.CommandContext(ctx, c.Program)
	cmd.Dir = c.Dir
	cmd.Stdin = strings.NewReader(line)
	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("FEECALC: %w", err)
	}
	answer := strings.TrimSpace(string(out))
	fee, err := strconv.ParseUint(answer, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("FEECALC: %w", err)
	}
	if fee == cannotCalculate {
		return 0, ErrUnknownClass
	}
	return Cents(fee), nil
}

func record(kind string, o Overdue) (string, error) {
	line := fmt.Sprintf("%s%07d%1s%03d%09d\n", kind, o.Account, o.Class,
		o.Days, o.Balance)
	if len(line) != 22 || strings.Contains(line, "-") {
		return "", fmt.Errorf("doesn't fit in the record: %+v", o)
	}
	return line, nil
}
