package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"kasir/handlers/catalog"
	"kasir/handlers/pos"
	"kasir/handlers/receipts"
	"kasir/handlers/sessions"
)

const formBodyLimit = 64 << 10

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("login")).
			Limits(web.Limits{Body: formBodyLimit})
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", pos.Show).Name("home")
		route.Get("/transactions", receipts.Index).Name("transactions.index")
		route.Get("/transactions/{transaction}", receipts.Show).Name("transactions.show")
		route.Get("/catalog", catalog.Index).Name("catalog.index")

		route.Post("/cart", pos.AddToCart).
			Name("cart.store").
			Middleware(middleware.ThrottlePerMinute(120).WithBucket("cart")).
			Limits(web.Limits{Body: formBodyLimit})
		route.Post("/cart/update", pos.UpdateCart).
			Name("cart.update").
			Middleware(middleware.ThrottlePerMinute(120).WithBucket("cart")).
			Limits(web.Limits{Body: formBodyLimit})
		route.Post("/cart/remove", pos.RemoveFromCart).
			Name("cart.destroy").
			Middleware(middleware.ThrottlePerMinute(120).WithBucket("cart")).
			Limits(web.Limits{Body: formBodyLimit})
		route.Post("/cart/clear", pos.ClearCart).
			Name("cart.clear").
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("cart")).
			Limits(web.Limits{Body: formBodyLimit})
		route.Post("/checkout", pos.Checkout).
			Name("checkout").
			Middleware(middleware.ThrottlePerMinute(60).WithBucket("checkout")).
			Limits(web.Limits{Body: formBodyLimit})

		route.Post("/catalog/items", catalog.Store).
			Name("catalog.items.store").
			Middleware(middleware.ThrottlePerMinute(60).WithBucket("catalog")).
			Limits(web.Limits{Body: formBodyLimit})
		route.Post("/catalog/items/{item}", catalog.Update).
			Name("catalog.items.update").
			Middleware(middleware.ThrottlePerMinute(60).WithBucket("catalog")).
			Limits(web.Limits{Body: formBodyLimit})
		route.Post("/catalog/items/{item}/delete", catalog.Destroy).
			Name("catalog.items.destroy").
			Middleware(middleware.ThrottlePerMinute(60).WithBucket("catalog")).
			Limits(web.Limits{Body: formBodyLimit})
		route.Post("/catalog/categories", catalog.StoreCategory).
			Name("catalog.categories.store").
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("catalog")).
			Limits(web.Limits{Body: formBodyLimit})
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
