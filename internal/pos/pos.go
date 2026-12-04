// Package pos holds the point-of-sale arithmetic shared by the HTTP server and
// the browser (WebAssembly) build, so both agree on totals and change.
package pos

type Line struct {
	Price int64
	Qty   int64
}

func Subtotal(price, qty int64) int64 {
	if price <= 0 || qty <= 0 {
		return 0
	}

	return price * qty
}

func Total(lines []Line) int64 {
	var total int64
	for _, line := range lines {
		total += Subtotal(line.Price, line.Qty)
	}

	return total
}

func Change(paid, total int64) (int64, bool) {
	if paid < total {
		return 0, false
	}

	return paid - total, true
}
