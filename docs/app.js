const flash = document.getElementById("flash");
const itemsEl = document.getElementById("items");
const cartEl = document.getElementById("cart");
const totalEl = document.getElementById("total");
const salesEl = document.getElementById("sales");
const receiptEl = document.getElementById("receipt");
const paidEl = document.getElementById("paid");

let api;
let lastSale = null;

const rupiah = (value) =>
    "Rp " + Number(value || 0).toLocaleString("id-ID", { maximumFractionDigits: 0 });

function toast(message) {
    flash.textContent = message;
    flash.hidden = !message;
    if (message) {
        clearTimeout(toast.timer);
        toast.timer = setTimeout(() => { flash.hidden = true; }, 4000);
    }
}

function parse(raw) {
    const payload = JSON.parse(raw);
    if (!payload.ok) {
        toast(payload.error || "Terjadi kesalahan.");
        return null;
    }
    return payload;
}

function render(state) {
    state.cart = state.cart || [];
    state.sales = state.sales || [];
    state.items = state.items || [];

    itemsEl.innerHTML = "";

    if (state.items.length === 0) {
        itemsEl.innerHTML = '<p class="muted">Belum ada barang.</p>';
    }

    for (const item of state.items) {
        const card = document.createElement("div");
        card.className = "card";
        card.innerHTML = `
            <div class="name"></div>
            <div class="meta">Stok ${item.stock}</div>
            <div>${rupiah(item.price)}</div>`;
        card.querySelector(".name").textContent = item.name;

        const add = document.createElement("button");
        add.className = "primary";
        add.textContent = "Tambah";
        add.disabled = item.stock < 1;
        add.onclick = () => apply(api.addToCart(item.id, 1));
        card.appendChild(add);

        const remove = document.createElement("button");
        remove.className = "ghost";
        remove.textContent = "Hapus barang";
        remove.onclick = () => apply(api.deleteItem(item.id));
        card.appendChild(remove);

        itemsEl.appendChild(card);
    }

    cartEl.innerHTML = "";
    for (const line of state.cart) {
        const item = state.items.find((candidate) => candidate.id === line.item_id);
        if (!item) continue;

        const row = document.createElement("tr");
        row.innerHTML = `
            <td></td>
            <td class="num"></td>
            <td class="num">${rupiah(item.price * line.qty)}</td>
            <td></td>`;
        row.children[0].textContent = item.name;

        const input = document.createElement("input");
        input.type = "number";
        input.className = "qty";
        input.min = "0";
        input.max = String(item.stock);
        input.value = String(line.qty);
        input.onchange = () => apply(api.setQty(item.id, Number(input.value)));
        row.children[1].appendChild(input);

        const drop = document.createElement("button");
        drop.className = "ghost";
        drop.textContent = "Hapus";
        drop.onclick = () => apply(api.setQty(item.id, 0));
        row.children[3].appendChild(drop);

        cartEl.appendChild(row);
    }

    if (state.cart.length === 0) {
        cartEl.innerHTML = '<tr><td colspan="4" class="muted">Keranjang kosong.</td></tr>';
    }

    totalEl.textContent = rupiah(state.total);
    paidEl.value = state.total === 0 ? 0 : state.total;
    paidEl.min = String(state.total);
    document.getElementById("pay").disabled = state.total === 0;

    salesEl.innerHTML = "";
    for (const sale of state.sales.slice(0, 20)) {
        const row = document.createElement("tr");
        row.innerHTML = "<td></td><td class='muted'></td><td class='num'></td><td class='num'></td><td class='num'></td>";
        row.children[0].textContent = sale.code;
        row.children[1].textContent = sale.at;
        row.children[2].textContent = rupiah(sale.total);
        row.children[3].textContent = rupiah(sale.paid);
        row.children[4].textContent = rupiah(sale.change);
        salesEl.appendChild(row);
    }
    if (state.sales.length === 0) {
        salesEl.innerHTML = '<tr><td colspan="5" class="muted">Belum ada transaksi.</td></tr>';
    }

    renderReceipt();
}

function renderReceipt() {
    if (!lastSale) {
        receiptEl.innerHTML = '<span class="muted">Belum ada transaksi.</span>';
        return;
    }

    const lines = lastSale.lines
        .map((line) => `${line.qty}x ${line.name} — ${rupiah(line.subtotal)}`)
        .join("<br>");

    receiptEl.innerHTML = `
        <div class="sale">
            <strong>${lastSale.code}</strong><br>
            ${lines}<br>
            Total ${rupiah(lastSale.total)} · Bayar ${rupiah(lastSale.paid)} · Kembali ${rupiah(lastSale.change)}
        </div>`;
}

function apply(raw) {
    const payload = parse(raw);
    if (!payload) return;

    if (payload.sale) lastSale = payload.sale;
    render(payload.state);
}

async function waitForApi(attempts = 100) {
    for (let i = 0; i < attempts; i++) {
        if (window.kasir) return window.kasir;
        await new Promise((resolve) => setTimeout(resolve, 50));
    }
    throw new Error("Go runtime tidak siap");
}

async function start() {
    const go = new Go();
    const result = await WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject);
    go.run(result.instance);

    api = await waitForApi();
    render(JSON.parse(api.state()));

    document.getElementById("pay").onclick = () => apply(api.checkout(Number(paidEl.value)));
    document.getElementById("clear").onclick = () => apply(api.clearCart());
    document.getElementById("add-item").onclick = () => {
        const name = document.getElementById("new-name").value.trim();
        const price = Number(document.getElementById("new-price").value);
        const stock = Number(document.getElementById("new-stock").value);
        if (!name) {
            toast("Nama barang wajib diisi.");
            return;
        }
        document.getElementById("new-name").value = "";
        apply(api.addItem(name, price, stock));
    };
}

start().catch((error) => {
    document.getElementById("items").innerHTML =
        `<p class="muted">Gagal memuat WebAssembly: ${error.message}</p>`;
});
