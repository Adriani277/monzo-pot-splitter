// Package money holds amounts as integer minor units (pence for GBP).
package money

import (
	"fmt"
	"strconv"
	"strings"
)

// Money is an amount in minor units of a currency, for example pence for GBP.
// It is an int64 so it can never pick up floating-point rounding error.
type Money int64

// FormatGBP renders m as pounds with a thousands separator, for example £1,234.56.
func (m Money) FormatGBP() string {
	n := int64(m)
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	pounds := n / 100
	pence := n % 100
	return fmt.Sprintf("%s£%s.%02d", sign, groupThousands(pounds), pence)
}

func groupThousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	lead := len(s) % 3
	if lead == 0 {
		lead = 3
	}
	b.WriteString(s[:lead])
	for i := lead; i < len(s); i += 3 {
		b.WriteByte(',')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}
