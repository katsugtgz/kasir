# Kasir Go

Rewrites [`khoiron14/kasir`](https://github.com/khoiron14/kasir) (Laravel 5/PHP cashier app) as a
[Laravel for Go](https://laravel.com/go/docs) application, plus a static build that runs the same
register in the browser on GitHub Pages.

**Live (no server, WebAssembly):** https://katsugtgz.github.io/kasir/

## What it does

- Register: pick items, adjust quantity, pay, print a receipt.
- Stock is decremented inside the same database transaction that records the sale, so a sale can
  never leave the shelf count wrong.
- Catalog admin: items, categories, prices, stock.
- Transactions list + receipt detail with totals, paid, and change.
- Session login (Laravel Go session auth, bcrypt hashes).

## Run the server

```sh
go run . key:generate   # writes APP_KEY into .env
go run . migrate --force
go run . db:seed
go run . serve          # http://localhost:8000
```

Seeded login: `admin@kasir.local` / `kasir12345` (override with `KASIR_ADMIN_EMAIL` and
`KASIR_ADMIN_PASSWORD` before seeding). Database is SQLite at `storage/database.sqlite`.

## Test

```sh
go test ./...
```

`tests/feature/kasir_test.go` drives the real HTTP app: it adds an item, fills the cart past the
available stock, checks out, and asserts the stock dropped, the cart emptied, and the receipt
totals match.

## GitHub Pages build

GitHub Pages only serves static files, so it cannot run the Go server. The Pages target is the same
register compiled to WebAssembly (`wasm/main.go`), with cart and sales persisted in `localStorage`:

```sh
GOOS=js GOARCH=wasm go build -o docs/main.wasm ./wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" docs/
```

`.github/workflows/pages.yml` does that on every push to `master` and publishes `docs/`.
Open the published page and the register works offline — no server, data stays in that browser.

## Layout

| Path | Purpose |
| --- | --- |
| `handlers/` | HTTP handlers per resource (`pos`, `catalog`, `receipts`, `sessions`) |
| `actions/checkout.go` | The checkout transaction: validate stock, record sale, decrement stock |
| `models/` | Plain structs, one per table |
| `database/migrations/` | Forward-only schema |
| `resources/views/` | Server-rendered `html/template` pages |
| `internal/pos/` | Totals/change math shared by the server and the wasm build |
| `wasm/`, `docs/` | Browser build published to GitHub Pages |
