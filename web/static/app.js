const API_URL = 'http://localhost:8080';
let products = [];
let cart = {}; // { productId: quantity }

// DOM Elements
const grid = document.getElementById('products-grid');
const cartSidebar = document.getElementById('cart-sidebar');
const overlay = document.getElementById('overlay');
const cartItemsContainer = document.getElementById('cart-items');
const cartTotalEl = document.getElementById('cartTotal');
const cartCountEl = document.getElementById('cartCount');
const userIdInput = document.getElementById('userIdInput');

// Initialize
async function init() {
    await fetchProducts();
    renderProducts();
}

async function fetchProducts() {
    try {
        const res = await fetch(`${API_URL}/products`);
        products = await res.json();
    } catch (e) {
        console.error("Failed to fetch products", e);
        grid.innerHTML = '<p style="text-align:center; grid-column: 1/-1">Failed to load products. Is the server running?</p>';
    }
}

function renderProducts() {
    grid.innerHTML = products.map(p => `
        <div class="card">
            <div class="card-img">📦</div>
            <h3 class="card-title">${p.name}</h3>
            <div class="card-price">${p.price.toLocaleString()} KES</div>
            <div class="card-stock">Stock: ${p.stock}</div>
            <button class="add-btn" 
                onclick="addToCart(${p.id})" 
                ${p.stock === 0 ? 'disabled' : ''}>
                ${p.stock === 0 ? 'Out of Stock' : 'Add to Cart'}
            </button>
        </div>
    `).join('');
}

function addToCart(id) {
    const product = products.find(p => p.id === id);
    if (!product) return;

    const currentQty = cart[id] || 0;
    if (currentQty >= product.stock) {
        alert("No more stock available!");
        return;
    }

    cart[id] = currentQty + 1;
    updateCartUI();
    toggleCart(true);
}

function removeFromCart(id) {
    if (cart[id]) {
        cart[id]--;
        if (cart[id] <= 0) delete cart[id];
        updateCartUI();
    }
}

function updateCartUI() {
    // Count
    const totalItems = Object.values(cart).reduce((a, b) => a + b, 0);
    cartCountEl.textContent = totalItems;

    // Items
    cartItemsContainer.innerHTML = Object.entries(cart).map(([id, qty]) => {
        const p = products.find(p => p.id == id);
        return `
            <div class="cart-item">
                <div>
                    <h4>${p.name}</h4>
                    <small>${p.price} x ${qty}</small>
                </div>
                <div>
                    <button onclick="removeFromCart(${id})" style="padding:2px 8px; background:#334155; border:none; color:white;">-</button>
                    ${(p.price * qty).toLocaleString()}
                </div>
            </div>
        `;
    }).join('');

    // Total
    const total = Object.entries(cart).reduce((sum, [id, qty]) => {
        const p = products.find(p => p.id == id);
        return sum + (p.price * qty);
    }, 0);
    cartTotalEl.textContent = total.toLocaleString();
}

function toggleCart(forceOpen = null) {
    const isOpen = cartSidebar.classList.contains('open');
    const shouldOpen = forceOpen !== null ? forceOpen : !isOpen;

    if (shouldOpen) {
        cartSidebar.classList.add('open');
        overlay.classList.add('open');
    } else {
        cartSidebar.classList.remove('open');
        overlay.classList.remove('open');
    }
}

async function checkout() {
    const userId = parseInt(userIdInput.value);
    if (!userId) {
        alert("Please enter a valid User ID");
        return;
    }

    if (Object.keys(cart).length === 0) {
        alert("Cart is empty");
        return;
    }

    const orderItems = Object.entries(cart).map(([id, qty]) => ({
        productId: parseInt(id),
        quantity: qty
    }));

    try {
        const res = await fetch(`${API_URL}/orders`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                userId: userId,
                items: orderItems
            })
        });

        if (res.ok) {
            alert("Order placed successfully!");
            cart = {};
            updateCartUI();
            toggleCart(false);
            await init(); // Refresh stock
        } else {
            const err = await res.text();
            alert("Failed to place order: " + err);
        }
    } catch (e) {
        alert("Error connecting to server");
    }
}

// Start
init();
