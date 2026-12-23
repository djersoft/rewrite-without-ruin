package text

import "fmt"

// Codes says what each value in a field means. Values that nobody has
// explained are errors, and not guesses.
type Codes[T any] struct {
	Field string
	Means map[string]T
}

// Read looks up one value.
func (c Codes[T]) Read(s string) (T, error) {
	v, ok := c.Means[s]
	if !ok {
		return v, fmt.Errorf("%s: nobody has told us what %q means",
			c.Field, s)
	}
	return v, nil
}
