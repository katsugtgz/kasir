//go:build js && wasm

// Command wasm is the browser build of the register: the same item, cart, and
// sale rules as the server, with state persisted in localStorage.
package main

import (
	"encoding/json"
	"strconv"
	"syscall/js"
	"time"

	"kasir/internal/guard"
	"kasir/internal/pos"
)

const storageKey = "kasir-go-v1"

type Item struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Price    int64  `json:"price"`
	Stock    int64  `json:"stock"`
}

type Line struct {
	ItemID int64 `json:"item_id"`
	Qty    int64 `json:"qty"`
}

type SaleLine struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Price    int64  `json:"price"`
	Qty      int64  `json:"qty"`
	Subtotal int64  `json:"subtotal"`
}

type Sale struct {
	Code   string     `json:"code"`
	At     string     `json:"at"`
	Total  int64      `json:"total"`
	Paid   int64      `json:"paid"`
	Change int64      `json:"change"`
	Lines  []SaleLine `json:"lines"`
}

type Store struct {
	Items  []Item `json:"items"`
	Cart   []Line `json:"cart"`
	Sales  []Sale `json:"sales"`
	NextID int64  `json:"next_id"`
}

type state struct {
	Items []Item `json:"items"`
	Cart  []Line `json:"cart"`
	Total int64  `json:"total"`
	Sales []Sale `json:"sales"`
}

func main() {
	store := load()

	api := map[string]js.Func{
		"state": js.FuncOf(func(js.Value, []js.Value) any {
			return encode(store.snapshot())
		}),
		"addItem": js.FuncOf(func(_ js.Value, args []js.Value) any {
			name := args[0].String()
			category := args[1].String()
			price := int64(args[2].Int())
			stock := int64(args[3].Int())

			if name == "" {
				return failure("Nama barang wajib diisi.")
			}
			if len([]rune(name)) > guard.MaxItemName {
				return failure("Nama barang maksimal " + strconv.Itoa(guard.MaxItemName) + " karakter.")
			}
			if len([]rune(category)) > guard.MaxCategoryName {
				return failure("Kategori maksimal " + strconv.Itoa(guard.MaxCategoryName) + " karakter.")
			}
			if price < 0 || stock < 0 {
				return failure("Harga dan stok tidak boleh negatif.")
			}
			if price > guard.MaxPrice {
				return failure("Harga maksimal " + strconv.Itoa(guard.MaxPrice) + ".")
			}
			if stock > guard.MaxStock {
				return failure("Stok maksimal " + strconv.Itoa(guard.MaxStock) + ".")
			}
			if !guard.Fits(len(store.Items), guard.MaxItems) {
				return failure("Katalog penuh: maksimal " + strconv.Itoa(guard.MaxItems) + " barang.")
			}

			store.NextID++
			if category == "" {
				category = "Tanpa Kategori"
			}

			store.Items = append(store.Items, Item{ID: store.NextID, Name: name, Category: category, Price: price, Stock: stock})
			store.save()

			return success(store.snapshot())
		}),
		"deleteItem": js.FuncOf(func(_ js.Value, args []js.Value) any {
			id := int64(args[0].Int())

			kept := make([]Item, 0, len(store.Items))
			for _, item := range store.Items {
				if item.ID != id {
					kept = append(kept, item)
				}
			}
			store.Items = kept
			store.Cart = dropLine(store.Cart, id)
			store.save()

			return success(store.snapshot())
		}),
		"addToCart": js.FuncOf(func(_ js.Value, args []js.Value) any {
			id := int64(args[0].Int())
			qty := int64(args[1].Int())
			if qty < 1 {
				qty = 1
			}
			if qty > guard.MaxQty {
				return failure("Jumlah maksimal " + strconv.FormatInt(guard.MaxQty, 10) + " unit.")
			}

			inCart := false
			for _, line := range store.Cart {
				if line.ItemID == id {
					inCart = true
				}
			}
			if !inCart && !guard.Fits(len(store.Cart), guard.MaxCartLines) {
				return failure("Keranjang penuh: maksimal " + strconv.Itoa(guard.MaxCartLines) + " jenis barang.")
			}

			for _, item := range store.Items {
				if item.ID != id {
					continue
				}

				current := int64(0)
				for _, line := range store.Cart {
					if line.ItemID == id {
						current = line.Qty
					}
				}

				if item.Stock < current+qty {
					return failure("Stok " + item.Name + " tinggal " + strconv.FormatInt(item.Stock, 10) + ".")
				}
			}

			merged := false
			for i := range store.Cart {
				if store.Cart[i].ItemID == id {
					store.Cart[i].Qty += qty
					merged = true
				}
			}
			if !merged {
				store.Cart = append(store.Cart, Line{ItemID: id, Qty: qty})
			}

			store.save()

			return success(store.snapshot())
		}),
		"setQty": js.FuncOf(func(_ js.Value, args []js.Value) any {
			id := int64(args[0].Int())
			qty := int64(args[1].Int())

			if qty < 1 {
				store.Cart = dropLine(store.Cart, id)
				store.save()

				return success(store.snapshot())
			}
			if qty > guard.MaxQty {
				return failure("Jumlah maksimal " + strconv.FormatInt(guard.MaxQty, 10) + " unit.")
			}

			for _, item := range store.Items {
				if item.ID == id && item.Stock < qty {
					return failure("Stok " + item.Name + " tinggal " + strconv.FormatInt(item.Stock, 10) + ".")
				}
			}

			for i := range store.Cart {
				if store.Cart[i].ItemID == id {
					store.Cart[i].Qty = qty
				}
			}

			store.save()

			return success(store.snapshot())
		}),
		"clearCart": js.FuncOf(func(js.Value, []js.Value) any {
			store.Cart = nil
			store.save()

			return success(store.snapshot())
		}),
		"checkout": js.FuncOf(func(_ js.Value, args []js.Value) any {
			paid := int64(args[0].Int())
			if paid < 1 {
				return failure("Uang bayar belum diisi.")
			}
			if paid > guard.MaxPaid {
				return failure("Uang bayar melebihi batas.")
			}

			if len(store.Cart) == 0 {
				return failure("Keranjang masih kosong. Tambahkan barang dulu.")
			}

			byID := map[int64]Item{}
			for _, item := range store.Items {
				byID[item.ID] = item
			}

			lines := make([]pos.Line, 0, len(store.Cart))
			saleLines := make([]SaleLine, 0, len(store.Cart))
			for _, line := range store.Cart {
				item, ok := byID[line.ItemID]
				if !ok || item.Stock < line.Qty {
					return failure("Stok salah satu barang tidak mencukupi.")
				}

				lines = append(lines, pos.Line{Price: item.Price, Qty: line.Qty})
				saleLines = append(saleLines, SaleLine{
					Name:     item.Name,
					Category: item.Category,
					Price:    item.Price,
					Qty:      line.Qty,
					Subtotal: pos.Subtotal(item.Price, line.Qty),
				})
			}

			total := pos.Total(lines)
			change, ok := pos.Change(paid, total)
			if !ok {
				return failure("Uang bayar kurang dari total belanja.")
			}

			for i := range store.Items {
				for _, line := range store.Cart {
					if store.Items[i].ID == line.ItemID {
						store.Items[i].Stock -= line.Qty
					}
				}
			}

			now := time.Now()
			sale := Sale{
				Code:   "TRX-" + now.Format("20060102-150405"),
				At:     now.Format("2006-01-02 15:04:05"),
				Total:  total,
				Paid:   paid,
				Change: change,
				Lines:  saleLines,
			}

			store.Sales = guard.KeepNewest(append([]Sale{sale}, store.Sales...), guard.MaxSales)
			store.Cart = nil
			store.save()

			return encode(map[string]any{"ok": true, "state": store.snapshot(), "sale": sale})
		}),
	}

	obj := js.Global().Get("Object").New()
	for name, fn := range api {
		obj.Set(name, fn)
	}
	js.Global().Set("kasir", obj)

	select {}
}

func (s *Store) snapshot() state {
	totals := make([]pos.Line, 0, len(s.Cart))
	for _, line := range s.Cart {
		for _, item := range s.Items {
			if item.ID == line.ItemID {
				totals = append(totals, pos.Line{Price: item.Price, Qty: line.Qty})
			}
		}
	}

	cart := s.Cart
	if cart == nil {
		cart = []Line{}
	}

	sales := s.Sales
	if sales == nil {
		sales = []Sale{}
	}

	return state{Items: s.Items, Cart: cart, Total: pos.Total(totals), Sales: sales}
}

func (s *Store) save() {
	if s.write() {
		return
	}

	// Browser storage is full: keep the shop usable by dropping the oldest
	// history before giving up on persisting.
	s.Sales = guard.KeepNewest(s.Sales, guard.MaxSales/4)
	if s.write() {
		return
	}

	s.Sales = nil
	if s.write() {
		return
	}

	s.Items = guard.KeepNewest(s.Items, guard.MaxItems)
	s.Cart = nil
	s.write()
}

func (s *Store) write() bool {
	payload, err := json.Marshal(s)
	if err != nil {
		return false
	}

	wrote := false
	storage(func(local js.Value) js.Value {
		wrote = true
		return local.Call("setItem", storageKey, string(payload))
	})

	return wrote
}

func load() *Store {
	store := &Store{}
	raw := storage(func(local js.Value) js.Value {
		return local.Call("getItem", storageKey)
	})

	if raw.IsNull() || raw.IsUndefined() || json.Unmarshal([]byte(raw.String()), store) != nil {
		store.Items = seed()
		store.NextID = int64(len(store.Items))
	}

	return store
}

// storage runs a localStorage call, falling back to "no storage" when the
// browser refuses access (private mode, sandboxed frame, file:// origin).
func storage(call func(local js.Value) js.Value) (result js.Value) {
	defer func() {
		if recover() != nil {
			result = js.Null()
		}
	}()

	local := js.Global().Get("localStorage")
	if local.IsNull() || local.IsUndefined() {
		return js.Null()
	}

	return call(local)
}

func seed() []Item {
	return []Item{
		{ID: 1, Name: "Nasi Goreng", Category: "Makanan", Price: 18000, Stock: 40},
		{ID: 2, Name: "Ayam Geprek", Category: "Makanan", Price: 21000, Stock: 35},
		{ID: 3, Name: "Mie Instan", Category: "Makanan", Price: 9000, Stock: 60},
		{ID: 4, Name: "Es Teh Manis", Category: "Minuman", Price: 5000, Stock: 100},
		{ID: 5, Name: "Kopi Susu", Category: "Minuman", Price: 15000, Stock: 50},
		{ID: 6, Name: "Pulpen", Category: "Alat Tulis", Price: 3000, Stock: 80},
	}
}

func dropLine(lines []Line, itemID int64) []Line {
	kept := make([]Line, 0, len(lines))
	for _, line := range lines {
		if line.ItemID != itemID {
			kept = append(kept, line)
		}
	}

	return kept
}

func encode(value any) string {
	payload, err := json.Marshal(value)
	if err != nil {
		return `{"ok":false,"error":"encode failed"}`
	}

	return string(payload)
}

func success(s state) string {
	return encode(map[string]any{"ok": true, "state": s})
}

func failure(message string) string {
	return encode(map[string]any{"ok": false, "error": message})
}
