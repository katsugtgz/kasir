// Package guard holds the input caps shared by the HTTP server and the browser
// build, so a flood of submissions can't grow the data past what the UI can serve.
package guard

const (
	MaxItemName     = 80
	MaxSKU          = 40
	MaxCategoryName = 60
	MaxPrice        = 1_000_000_000
	MaxStock        = 100_000
	MaxQty          = 1_000
	MaxPaid         = 1_000_000_000_000

	MaxItems     = 500
	MaxCartLines = 50
	MaxSales     = 200
	MaxRenderRows = 200
)

func Fits(current, limit int) bool {
	return current < limit
}

// KeepNewest trims a newest-first slice to at most limit entries.
func KeepNewest[T any](values []T, limit int) []T {
	if len(values) <= limit {
		return values
	}

	return values[:limit]
}
