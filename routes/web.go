package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"kasir/handlers/catalog"
	"kasir/handlers/pos"
	"kasir/handlers/receipts"
	"kasir/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", pos.Show).Name("home")
		route.Post("/cart", pos.AddToCart).Name("cart.store")
		route.Post("/cart/update", pos.UpdateCart).Name("cart.update")
		route.Post("/cart/remove", pos.RemoveFromCart).Name("cart.destroy")
		route.Post("/cart/clear", pos.ClearCart).Name("cart.clear")
		route.Post("/checkout", pos.Checkout).Name("checkout")

		route.Get("/transactions", receipts.Index).Name("transactions.index")
		route.Get("/transactions/{transaction}", receipts.Show).Name("transactions.show")

		route.Get("/catalog", catalog.Index).Name("catalog.index")
		route.Post("/catalog/items", catalog.Store).Name("catalog.items.store")
		route.Post("/catalog/items/{item}", catalog.Update).Name("catalog.items.update")
		route.Post("/catalog/items/{item}/delete", catalog.Destroy).Name("catalog.items.destroy")
		route.Post("/catalog/categories", catalog.StoreCategory).Name("catalog.categories.store")
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
