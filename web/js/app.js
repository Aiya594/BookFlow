
// app.js

// If frontend is served from the same backend (http://localhost:8080/),
// use relative URLs to avoid CORS and hardcoded host/port issues.
const API_BASE = "";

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

function saveAuth(data) {
  // Expected response shape (recommended):
  // { access_token: "...", user: { id, name, email, role, language/lag } }
  const token = data?.access_token;
  if (token) localStorage.setItem("access_token", token);

  const user = data?.user ?? {
    id: data?.id,
    name: data?.name,
    email: data?.email,
    role: data?.role,
    language: data?.language ?? data?.lang,
  };
  localStorage.setItem("user", JSON.stringify(user || {}));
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
  const language = qs("#reg_lang")?.value?.trim() || "en";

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
    setText("registerError", "Please select role: client or provider.");
    show("registerError");
    return;
  }

  const payload = {
    name,
    email,
    password,
    role,       // "client" / "provider"
    language,   // align with backend JSON field naming
  };

  try {
    const resp = await fetch(`${API_BASE}/api/v1/auth/register`, {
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

  const payload = { email, password };

  try {
    const resp = await fetch(`${API_BASE}/api/v1/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    if (!resp.ok) {
      const t = await safeReadText(resp);
      setText("loginError", t || `Login failed (${resp.status})`);
      show("loginError");
      return;
    }

      /** @type {{access_token: string, name: string, email: string, role: string, lang: string}} */
      const data = await resp.json();
      const token = data.access_token;
      if (!token) {
          setText("loginError", "Login response has no access_token.");
          show("loginError");
          return;
      }

      localStorage.setItem("access_token", token);

      const meResp = await fetch(`${API_BASE}/api/v1/users/me`, {
          method: "GET",
          headers: {
              "Authorization": `Bearer ${token}`,
          },
      });

      if (!meResp.ok) {
          const t = await safeReadText(meResp);
          setText("loginError", t || `Failed to fetch /users/me (${meResp.status})`);
          show("loginError");
          return;
      }

      const me = await meResp.json();
      localStorage.setItem("me", JSON.stringify(me));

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

