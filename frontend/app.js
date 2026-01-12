const API_URL = "http://localhost:8080/query";

async function runQuery(sql) {
    try {
        const res = await fetch(API_URL, {
            method: "POST",
            body: JSON.stringify({ sql }),
            headers: { "Content-Type": "application/json" }
        });
        return await res.json();
    } catch (e) {
        return { error: e.message };
    }
}

// Console
document.getElementById('runBtn').addEventListener('click', async () => {
    const sql = document.getElementById('sqlInput').value;
    const out = document.getElementById('consoleOutput');
    out.textContent = "Running...";
    out.classList.remove("output-error");

    const res = await runQuery(sql);
    if (res.error) {
        out.textContent = "Error: " + res.error;
        out.classList.add("output-error");
    } else {
        if (res.rows) {
            out.textContent = JSON.stringify(res.rows, null, 2);
        } else {
            out.textContent = res.message || "Success";
        }
    }
});

// Demo Logic
document.getElementById('initTableBtn').addEventListener('click', async () => {
    const sql = "CREATE TABLE users (id INT PRIMARY KEY, name TEXT UNIQUE)";
    const res = await runQuery(sql);
    if (res.error) alert(res.error);
    else alert("Table 'users' created!");
    refreshTable();
});

document.getElementById('refreshBtn').addEventListener('click', refreshTable);

document.getElementById('saveBtn').addEventListener('click', async () => {
    const res = await runQuery("SAVE 'db.json'");
    if (res.error) alert(res.error);
    else alert("Database saved to db.json");
});

document.getElementById('loadBtn').addEventListener('click', async () => {
    const res = await runQuery("LOAD 'db.json'");
    if (res.error) alert(res.error);
    else {
        alert("Database loaded!");
        refreshTable();
    }
});

async function refreshTable() {
    const res = await runQuery("SELECT * FROM users");
    const tbody = document.querySelector("#usersTable tbody");
    tbody.innerHTML = "";

    if (res.error) {
        console.error(res.error);
        return;
    }

    if (res.rows) {
        res.rows.forEach(row => {
            const tr = document.createElement("tr");
            tr.innerHTML = `
                <td>${row[0]}</td>
                <td>${row[1]}</td>
                <td>
                    <button class="primary-btn" onclick="editUser(${row[0]}, '${row[1]}')">Edit</button>
                    <button class="danger-btn" onclick="deleteUser(${row[0]})">Delete</button>
                </td>
            `;
            tbody.appendChild(tr);
        });
    }
}

window.editUser = async (id, currentName) => {
    const newName = prompt("Enter new name for User " + id, currentName);
    if (newName && newName !== currentName) {
        const sql = `UPDATE users SET name = '${newName}' WHERE id = ${id}`;
        const res = await runQuery(sql);
        if (res.error) alert("Update Failed: " + res.error);
        else refreshTable();
    }
}

document.getElementById('insertBtn').addEventListener('click', async () => {
    const id = parseInt(document.getElementById('newId').value);
    const name = document.getElementById('newName').value;

    if (!id || !name) {
        alert("Enter ID and Name");
        return;
    }

    const sql = `INSERT INTO users VALUES (${id}, '${name}')`;
    const res = await runQuery(sql);
    if (res.error) alert("Insert Failed: " + res.error);
    else {
        document.getElementById('newId').value = "";
        document.getElementById('newName').value = "";
        refreshTable();
    }
});

window.deleteUser = async (id) => {
    if (!confirm(`Delete user ${id}?`)) return;
    const sql = `DELETE FROM users WHERE id = ${id}`;
    const res = await runQuery(sql);
    if (res.error) alert(res.error);
    else refreshTable();
}
