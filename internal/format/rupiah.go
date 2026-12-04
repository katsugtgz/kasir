package format

import "strconv"

// Rupiah renders an amount in whole rupiah with dots as thousand separators.
func Rupiah(amount int64) string {
	negative := amount < 0
	if negative {
		amount = -amount
	}

	digits := strconv.FormatInt(amount, 10)

	var out []byte
	for i, digit := range []byte(digits) {
		if i > 0 && (len(digits)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, digit)
	}

	if negative {
		return "-" + string(out)
	}

	return string(out)
}
