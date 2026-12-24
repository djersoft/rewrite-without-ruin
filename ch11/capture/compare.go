package capture

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// Group counts what happened to one kind of request.
type Group struct {
	Same      int
	Different int // the first difference for an account
	After     int // different, but the account was already wrong
	Missing   int // only in one of the files
	NoRows    int // same reply, but we couldn't compare the rows
	Examples  []string
}

// Report has one group for each kind of request.
type Report map[string]*Group

// Compare matches two captures by request number. Ignore holds fields
// that are allowed to differ, such as "payment.id".
func Compare(old, newer []Result, ignore map[string]bool) Report {
	rep := Report{}
	wrong := map[string]bool{} // accounts that have gone wrong
	other := map[int]Result{}
	for _, n := range newer {
		other[n.Request.ID] = n
	}
	for _, o := range old {
		g := rep.group(o.Request.Kind)
		n, found := other[o.Request.ID]
		delete(other, o.Request.ID)
		if !found {
			g.Missing++
			wrong[o.Request.Account] = true
			continue
		}
		diffs := diffResults(o, n, ignore)
		switch {
		case len(diffs) > 0 && wrong[o.Request.Account]:
			g.After++
		case len(diffs) > 0:
			g.Different++
			wrong[o.Request.Account] = true
			g.example(o.Request, diffs)
		case o.Rows == nil || n.Rows == nil:
			g.NoRows++
		default:
			g.Same++
		}
	}
	for _, n := range other { // the old file doesn't have these
		rep.group(n.Request.Kind).Missing++
	}
	return rep
}

func (r Report) group(kind string) *Group {
	if r[kind] == nil {
		r[kind] = &Group{}
	}
	return r[kind]
}

func (g *Group) example(q Request, diffs []string) {
	if len(g.Examples) < 5 {
		g.Examples = append(g.Examples, fmt.Sprintf(
			"request %d, account %s: %s", q.ID, q.Account,
			strings.Join(diffs, "; ")))
	}
}

func diffResults(o, n Result, ignore map[string]bool) []string {
	var out []string
	if o.Err != n.Err {
		out = append(out, fmt.Sprintf("error: old %q, new %q", o.Err,
			n.Err))
	}
	out = append(out, diffFields("reply", o.Reply, n.Reply, ignore)...)
	if o.Rows == nil || n.Rows == nil {
		return out
	}
	for _, name := range keys(o.Rows, n.Rows) {
		oldRow, inOld := o.Rows[name]
		newRow, inNew := n.Rows[name]
		switch {
		case !inNew:
			out = append(out, name+": only in the old one")
		case !inOld:
			out = append(out, name+": only in the new one")
		default:
			out = append(out, diffFields(name, oldRow, newRow,
				ignore)...)
		}
	}
	return out
}

// diffFields compares two rows. The name of a row is its table, and
// then perhaps a number: "payment 2".
func diffFields(name string, o, n Fields,
	ignore map[string]bool) []string {
	table, _, _ := strings.Cut(name, " ")
	var out []string
	for _, f := range keys(o, n) {
		if ignore[table+"."+f] {
			continue
		}
		oldValue, inOld := o[f]
		newValue, inNew := n[f]
		if oldValue != newValue || inOld != inNew {
			out = append(out, fmt.Sprintf("%s.%s: old %s, new %s",
				name, f, show(oldValue, inOld),
				show(newValue, inNew)))
		}
	}
	return out
}

func show(value string, there bool) string {
	if !there {
		return "(none)"
	}
	return fmt.Sprintf("%q", value)
}

// keys returns the keys of both maps, sorted.
func keys[V any](a, b map[string]V) []string {
	var out []string
	for k := range a {
		out = append(out, k)
	}
	for k := range b {
		if _, both := a[k]; !both {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// Print writes the report. It has a line for every kind that you
// expect, seen or not. It returns true if the two systems match.
func (r Report) Print(w io.Writer, expect []string) bool {
	want := map[string]*Group{}
	for _, k := range expect {
		want[k] = nil
	}
	ok := true
	fmt.Fprintf(w, "%-9s %6s %6s %6s %8s %8s\n", "", "same",
		"diff", "after", "missing", "no rows")
	names := keys(r, want)
	for _, k := range names {
		g := r[k]
		if g == nil {
			fmt.Fprintf(w, "%-9s NOT SEEN\n", k)
			ok = false
			continue
		}
		fmt.Fprintf(w, "%-9s %6d %6d %6d %8d %8d\n", k, g.Same,
			g.Different, g.After, g.Missing, g.NoRows)
		if g.Different+g.After+g.Missing > 0 || g.Same == 0 {
			ok = false
		}
	}
	for _, k := range names {
		if r[k] == nil {
			continue
		}
		for _, e := range r[k].Examples {
			fmt.Fprintf(w, "\n%s: %s\n", k, e)
		}
	}
	return ok && len(names) > 0
}
