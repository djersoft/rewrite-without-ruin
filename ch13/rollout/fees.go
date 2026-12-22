package rollout

import (
	"fmt"

	"github.com/djersoft/rewrite-without-ruin/ch10/fees"
)

// Fees chooses between the old and the new late fee.
type Fees struct {
	Old, New fees.Calculator
	Flag     *Flag
}

// For returns the one for this customer. Call it once for each piece of
// work, and use what it gives you until you've finished.
func (f *Fees) For(account int) (c fees.Calculator, isNew bool) {
	if f.Flag.New(fmt.Sprintf("%07d", account)) {
		return f.New, true
	}
	return f.Old, false
}
