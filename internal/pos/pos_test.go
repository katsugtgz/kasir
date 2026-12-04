package pos

import "testing"

func TestTotalAndChange(t *testing.T) {
	total := Total([]Line{{Price: 2500, Qty: 3}, {Price: 1000, Qty: 2}})
	if total != 9500 {
		t.Fatalf("total = %d, want 9500", total)
	}

	change, ok := Change(10000, total)
	if !ok || change != 500 {
		t.Fatalf("change = %d (%v), want 500", change, ok)
	}

	if _, ok := Change(9000, total); ok {
		t.Fatal("underpaid checkout must not be payable")
	}

	if Subtotal(1000, 0) != 0 || Subtotal(0, 5) != 0 {
		t.Fatal("empty quantities must cost nothing")
	}
}
