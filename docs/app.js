const flashEl = document.getElementById("flash");
const pickRows = document.getElementById("pickRows");
const cartRows = document.getElementById("cartRows");
const saleRows = document.getElementById("saleRows");
const catalogRows = document.getElementById("catalogRows");
const itemName = document.getElementById("itemName");
const itemQty = document.getElementById("itemQty");
const totalHarga = document.getElementById("totalHarga");
const totalBayar = document.getElementById("totalBayar");
const userDropdown = document.getElementById("userDropdown");

let api;
let picked = null;

const rupiah = (value) =>
    "Rp " + Number(value || 0).toLocaleString("id-ID", { maximumFractionDigits: 0 });

function toast(message) {
    flashEl.textContent = message;
    flashEl.classList.toggle("hidden", !message);

    clearTimeout(toast.timer);
    if (message) {
        toast.timer = setTimeout(() => flashEl.classList.add("hidden"), 4000);
    }
}

function apply(raw) {
    const payload = JSON.parse(raw);
    if (!payload.ok) {
        toast(payload.error || "Terjadi kesalahan.");
        return;
    }

    render(payload.state);
}

function thumb() {
    return '<div class="thumb">Foto</div>';
}

function render(state) {
    const items = state.items || [];
    const cart = state.cart || [];
    const sales = state.sales || [];

    document.getElementById("today").value = new Date().toLocaleDateString("en-GB", {
        day: "2-digit", month: "long", year: "numeric",
    });

    pickRows.innerHTML = items
        .map((item, index) => `
            <tr>
                <th scope="row">${index + 1}</th>
                <td>${escapeHtml(item.name)}</td>
                <td>${escapeHtml(item.category || "Tanpa Kategori")}</td>
                <td>${thumb()}</td>
                <td>${rupiah(item.price)}</td>
                <td>${item.stock}</td>
                <td><button type="button" class="btn btn-sm btn-primary" data-pick="${item.id}">Pilih</button></td>
            </tr>`)
        .join("");

    pickRows.querySelectorAll("[data-pick]").forEach((button) => {
        button.onclick = () => {
            const item = items.find((candidate) => candidate.id === Number(button.dataset.pick));
            picked = item;
            itemName.value = item.name;
            itemQty.max = item.stock;
            if (Number(itemQty.value) > item.stock) itemQty.value = item.stock;
            document.getElementById("pilihBarang").classList.remove("show");
        };
    });

    if (cart.length === 0) {
        cartRows.innerHTML = '<tr><td colspan="8">Belum ada barang di keranjang.</td></tr>';
    } else {
        cartRows.innerHTML = cart
            .map((line, index) => {
                const item = items.find((candidate) => candidate.id === line.item_id) || { name: "?", category: "", price: 0, stock: 0 };
                return `
                    <tr>
                        <th scope="row">${index + 1}</th>
                        <td>${escapeHtml(item.name)}</td>
                        <td>${escapeHtml(item.category || "Tanpa Kategori")}</td>
                        <td>${thumb()}</td>
                        <td>${rupiah(item.price)}</td>
                        <td>${line.qty}</td>
                        <td>${rupiah(item.price * line.qty)}</td>
                        <td>
                            <button class="btn btn-sm btn-primary" data-ubah="${item.id}" data-max="${item.stock}" data-qty="${line.qty}">Ubah</button>
                            <button class="btn btn-sm btn-danger" data-hapus="${item.id}">Hapus</button>
                        </td>
                    </tr>`;
            })
            .join("");

        cartRows.querySelectorAll("[data-ubah]").forEach((button) => {
            button.onclick = () => {
                const current = Number(button.dataset.qty);
                const max = Number(button.dataset.max);
                const next = window.prompt("Masukkan jumlah (Unit):", String(current));
                if (next === null) return;
                apply(api.setQty(Number(button.dataset.ubah), Math.min(Number(next), max)));
            };
        });

        cartRows.querySelectorAll("[data-hapus]").forEach((button) => {
            button.onclick = () => apply(api.setQty(Number(button.dataset.hapus), 0));
        });
    }

    totalHarga.value = state.total || 0;
    totalBayar.min = String(state.total || 0);
    if (!totalBayar.value || Number(totalBayar.value) < Number(state.total || 0)) {
        totalBayar.value = state.total ? state.total : "";
    }

    const visibleSales = sales.slice(0, 50);

    if (visibleSales.length === 0) {
        saleRows.innerHTML = '<tr><td colspan="5">Belum ada transaksi.</td></tr>';
    } else {
        saleRows.innerHTML = visibleSales
            .map((sale, index) => `
                <tr data-sale="${index}" style="cursor: pointer">
                    <th scope="row">${index + 1}</th>
                    <td>Kasir Demo</td>
                    <td>${rupiah(sale.total)}</td>
                    <td>${rupiah(sale.paid)}</td>
                    <td>${escapeHtml(sale.at)}</td>
                </tr>`)
            .join("");

        saleRows.querySelectorAll("[data-sale]").forEach((row) => {
            row.onclick = () => showDetail(visibleSales[Number(row.dataset.sale)]);
        });
    }

    catalogRows.innerHTML = items
        .map((item, index) => `
            <tr>
                <th scope="row">${index + 1}</th>
                <td>${escapeHtml(item.name)}</td>
                <td>${escapeHtml(item.category || "Tanpa Kategori")}</td>
                <td>${thumb()}</td>
                <td>${rupiah(item.price)}</td>
                <td>${item.stock}</td>
                <td><button class="btn btn-sm btn-danger" data-drop="${item.id}">Hapus</button></td>
            </tr>`)
        .join("");

    catalogRows.querySelectorAll("[data-drop]").forEach((button) => {
        button.onclick = () => apply(api.deleteItem(Number(button.dataset.drop)));
    });
}

function showDetail(sale) {
    document.getElementById("detailBody").innerHTML = `
        <div class="float-right"><b>${escapeHtml(sale.at)}</b></div>
        <table class="table table-striped">
            <thead class="thead-dark">
                <tr>
                    <th scope="col">#</th>
                    <th scope="col">Nama Barang</th>
                    <th scope="col">Kategori</th>
                    <th scope="col">Foto</th>
                    <th scope="col">Harga</th>
                    <th scope="col">Jumlah</th>
                    <th scope="col">Subtotal</th>
                </tr>
            </thead>
            <tbody>
                ${sale.lines.map((line, index) => `
                    <tr>
                        <th scope="row">${index + 1}</th>
                        <td>${escapeHtml(line.name)}</td>
                        <td>${escapeHtml(line.category || "Tanpa Kategori")}</td>
                        <td>${thumb()}</td>
                        <td>${rupiah(line.price)}</td>
                        <td>${line.qty}</td>
                        <td>${rupiah(line.subtotal)}</td>
                    </tr>`).join("")}
            </tbody>
        </table>
        <p><b>Total Harga:</b> ${rupiah(sale.total)} &nbsp; <b>Total Bayar:</b> ${rupiah(sale.paid)} &nbsp; <b>Kembalian:</b> ${rupiah(sale.change)}</p>`;

    document.getElementById("detailTransaksi").classList.add("show");
}

function escapeHtml(value) {
    return String(value ?? "").replace(/[&<>"']/g, (character) => ({
        "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#039;",
    }[character]));
}

document.addEventListener("click", (event) => {
    const toggle = event.target.closest("[data-toggle='modal']");
    if (toggle) {
        const modal = document.querySelector(toggle.getAttribute("data-target"));
        if (modal) modal.classList.add("show");
    }

    const dismiss = event.target.closest("[data-dismiss='modal']");
    if (dismiss) {
        const open = dismiss.closest(".modal");
        if (open) open.classList.remove("show");
    }

    if (event.target.closest(".dropdown-toggle")) {
        event.preventDefault();
        userDropdown.classList.toggle("show");
    }
});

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

    document.getElementById("addForm").onsubmit = (event) => {
        event.preventDefault();
        if (!picked) {
            toast("Pilih barang dulu.");
            return;
        }

        apply(api.addToCart(picked.id, Number(itemQty.value || 1)));
        picked = null;
        itemName.value = "";
        itemQty.value = 1;
    };

    document.getElementById("payForm").onsubmit = (event) => {
        event.preventDefault();
        apply(api.checkout(Number(totalBayar.value || 0)));
        totalBayar.value = "";
    };

    document.getElementById("itemForm").onsubmit = (event) => {
        event.preventDefault();
        apply(api.addItem(
            document.getElementById("newName").value.trim(),
            document.getElementById("newCategory").value.trim(),
            Number(document.getElementById("newPrice").value || 0),
            Number(document.getElementById("newStock").value || 0),
        ));
        document.getElementById("newName").value = "";
    };

    document.getElementById("resetData").onclick = (event) => {
        event.preventDefault();
        localStorage.removeItem("kasir-go-v1");
        location.reload();
    };
}

start().catch((error) => {
    cartRows.innerHTML = `<tr><td colspan="8">Gagal memuat WebAssembly: ${escapeHtml(error.message)}</td></tr>`;
});
