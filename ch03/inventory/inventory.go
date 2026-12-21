// Package inventory lists what a COBOL program is made of and what it
// touches. It reads fixed-format source, and it's a rough tool: it
// doesn't follow PERFORM ... THRU, SECTION names, or one paragraph
// running on into the next.
package inventory

import (
	"bufio"
	"io"
	"strings"
)

// Program is what one source file contains.
type Program struct {
	Files      []string // names in SELECT ... ASSIGN TO
	Calls      []string // other programs it runs
	Copies     []string // shared layouts it includes
	Paragraphs []string // in the order they appear

	uses map[string][]string // paragraph -> names it jumps to
}

// Scan reads one program.
func Scan(r io.Reader) (Program, error) {
	p := Program{uses: map[string][]string{}}
	var inCode bool    // past PROCEDURE DIVISION
	var current string // the paragraph we're in
	var prev string    // the word before this one

	lines := bufio.NewScanner(r)
	for lines.Scan() {
		code := codeArea(lines.Text())
		words := strings.Fields(code)
		if len(words) == 0 {
			continue
		}
		if strings.HasPrefix(code, "PROCEDURE DIVISION") {
			inCode = true
			continue
		}
		// A paragraph name is a single word in the first columns.
		if inCode && code[0] != ' ' && len(words) == 1 {
			current = strings.TrimSuffix(words[0], ".")
			p.Paragraphs = append(p.Paragraphs, current)
			continue
		}
		for _, w := range words {
			w = strings.Trim(w, `."'`)
			switch prev {
			case "ASSIGN":
				if w == "TO" {
					continue // the name is the next word
				}
				p.Files = append(p.Files, w)
			case "CALL":
				p.Calls = append(p.Calls, w)
			case "COPY":
				p.Copies = append(p.Copies, w)
			case "PERFORM":
				p.uses[current] = append(p.uses[current], w)
			case "GO":
				if w == "TO" {
					continue
				}
				p.uses[current] = append(p.uses[current], w)
			}
			prev = w
		}
	}
	return p, lines.Err()
}

// codeArea returns columns 8 to 72, where COBOL keeps its code. It
// returns nothing for a comment, which has a * or / in column 7.
func codeArea(line string) string {
	if len(line) < 8 || line[6] == '*' || line[6] == '/' {
		return ""
	}
	return strings.ToUpper(line[7:min(len(line), 72)])
}

// Unreached returns the paragraphs that nothing seems to run, starting
// from the first one. Treat them as questions, not as dead code.
func (p Program) Unreached() []string {
	if len(p.Paragraphs) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var visit func(name string)
	visit = func(name string) {
		if seen[name] {
			return
		}
		seen[name] = true
		for _, next := range p.uses[name] {
			visit(next)
		}
	}
	visit(p.Paragraphs[0])

	var out []string
	for _, name := range p.Paragraphs {
		if !seen[name] {
			out = append(out, name)
		}
	}
	return out
}
