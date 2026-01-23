// app.js
const API_BASE = "http://localhost:8080";

// utils
function qs(sel) {
    return document.querySelector(sel);
}

function setText(id, text) {
    const el = document.getElementById(id);
    if (el) el.textContent = text || "";
}

function show(id) {
    const el = document.getElementById(id);
    if (el) el.style.display = "block";
}

function hide(id) {
    const el = document.getElementById(id);
    if (el) el.style.display = "none";
}

async function safeReadText(resp) {
    try {
        return await resp.text();
    } catch {
        return "";
    }
}

// register
async function handleRegisterSubmit(e) {
    e.preventDefault();

    hide("registerSuccess");
    hide("registerError");
    setText("registerError", "");
    setText("registerSuccess", "");

    const name = qs("#reg_name")?.value?.trim();
    const email = qs("#reg_email")?.value?.trim();
    const password = qs("#reg_password")?.value?.trim();
    const confirm = qs("#reg_confirm")?.value?.trim();

    const role = qs('input[name="role"]:checked')?.value; // "client" | "provider"


    const lang = qs("#reg_lang")?.value?.trim() || "en";

    if (!name || !email || !password) {
        setText("registerError", "Name, email and password are required.");
        show("registerError");
        return;
    }
    if (password !== confirm) {
        setText("registerError", "Passwords do not match.");
        show("registerError");
        return;
    }
    if (!role) {
        setText("registerError", "Please select role: customer or provider.");
        show("registerError");
        return;
    }


    const payload = {
        name,
        email,
        password,
        role,   // "client" / "provider"
        lang
    };

    try {
        const resp = await fetch(`${API_BASE}/api/auth/register`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(payload),
        });

        if (!resp.ok) {
            const t = await safeReadText(resp);
            setText("registerError", t || `Register failed (${resp.status})`);
            show("registerError");
            return;
        }

        setText("registerSuccess", "Registered successfully. You can login now.");
        show("registerSuccess");


    } catch (err) {
        setText("registerError", `Network error: ${err?.message || err}`);
        show("registerError");
    }
}

// --- LOGIN ---
async function handleLoginSubmit(e) {
    e.preventDefault();

    hide("loginError");
    setText("loginError", "");

    const email = qs("#login_email")?.value?.trim();
    const password = qs("#login_password")?.value?.trim();

    if (!email || !password) {
        setText("loginError", "Email and password are required.");
        show("loginError");
        return;
    }


    const url = new URL(`${API_BASE}/api/auth/login`);
    url.searchParams.set("email", email);
    url.searchParams.set("password", password);

    try {
        const resp = await fetch(url.toString(), { method: "POST" });

        if (!resp.ok) {
            const t = await safeReadText(resp);
            setText("loginError", t || `Login failed (${resp.status})`);
            show("loginError");
            return;
        }

        const data = await resp.json();

        localStorage.setItem("user", JSON.stringify(data));

        window.location.href = "services.html";
    } catch (err) {
        setText("loginError", `Network error: ${err?.message || err}`);
        show("loginError");
    }
}

document.addEventListener("DOMContentLoaded", () => {
    const regForm = document.getElementById("registerForm");
    if (regForm) regForm.addEventListener("submit", handleRegisterSubmit);

    const loginForm = document.getElementById("loginForm");
    if (loginForm) loginForm.addEventListener("submit", handleLoginSubmit);
});
