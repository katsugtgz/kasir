package guard

import "testing"

func TestFitsAndKeepNewest(t *testing.T) {
	if !Fits(MaxItems-1, MaxItems) {
		t.Fatal("one item below the cap must still fit")
	}

	if Fits(MaxItems, MaxItems) {
		t.Fatal("the cap itself must not fit")
	}

	values := []int{1, 2, 3, 4, 5}
	trimmed := KeepNewest(values, 3)
	if len(trimmed) != 3 || trimmed[2] != 3 {
		t.Fatalf("trimmed = %v, want the newest three entries", trimmed)
	}

	if len(KeepNewest(values, 10)) != 5 {
		t.Fatal("a slice under the cap must be returned unchanged")
	}
}
