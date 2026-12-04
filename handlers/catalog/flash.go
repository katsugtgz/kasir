package catalog

import (
	"strconv"

	"go.laravel.com/web"
)

func flashBack(r *web.Request, message string) *web.Response {
	r.Session().Flash("error", message)

	return web.RedirectRoute("catalog.index")
}

func itoa(value int) string {
	return strconv.Itoa(value)
}
