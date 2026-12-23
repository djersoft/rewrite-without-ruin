package farewell

import (
	"fmt"
	"slices"
	"time"
)

// User is a person or a program that has used the old system.
type User struct {
	Name  string
	Owner string        // who told us that it's been moved, or ""
	Moved time.Time     // when
	Last  time.Time     // when we last saw it on the old system
	Every time.Duration // how often it usually comes
}

// StillNeeded lists the reasons why we can't turn it off yet.
func StillNeeded(users []User, now time.Time) []string {
	var why []string
	for _, u := range users {
		last := u.Last.Format("Jan 2, 2006")
		switch {
		case u.Owner == "":
			why = append(why, fmt.Sprintf("%s: nobody has moved it, "+
				"last seen %s", u.Name, last))
		case u.Last.After(u.Moved):
			why = append(why, fmt.Sprintf("%s: %s says it's moved, "+
				"but it was here on %s", u.Name, u.Owner, last))
		case now.Before(u.Last.Add(u.Every)):
			why = append(why, fmt.Sprintf("%s: it's not due until %s",
				u.Name, u.Last.Add(u.Every).Format("Jan 2, 2006")))
		}
	}
	return why
}

// Unaccounted compares the serial numbers of the disks that we had with
// the ones on the certificates. It returns the disks that nobody has
// destroyed, and the ones that we've never heard of.
func Unaccounted(had, destroyed []string) (missing, strange []string) {
	for _, s := range had {
		if !slices.Contains(destroyed, s) {
			missing = append(missing, s)
		}
	}
	for _, s := range destroyed {
		if !slices.Contains(had, s) {
			strange = append(strange, s)
		}
	}
	return missing, strange
}
