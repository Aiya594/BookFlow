import { login, register, createService } from "./api.js";
import { qs, qsa, toast } from "./ui.js";

const modeWrap = qs("#mode");
const roleWrap = qs("#role");

const loginForm = qs("#loginForm");
const signupForm = qs("#signupForm");

const clientFields = qs("#clientFields");
const providerFields = qs("#providerFields");

const desc = qs("#provDesc");
const descCount = qs("#descCount");

let mode = "login";
let role = "client";

const url = new URL(location.href);
const returnTo = url.searchParams.get("returnTo") || "services.html";

function setMode(next) {
  mode = next;
  qsa("#mode button").forEach((b) =>
    b.classList.toggle("active", b.dataset.mode === mode),
  );
  loginForm.classList.toggle("hidden", mode !== "login");
  signupForm.classList.toggle("hidden", mode !== "signup");
}

function setRole(next) {
  role = next;
  qsa("#role button").forEach((b) =>
    b.classList.toggle("active", b.dataset.role === role),
  );

  const isClient = role === "client";
  clientFields.classList.toggle("hidden", !isClient);
  providerFields.classList.toggle("hidden", isClient);

  toggleRequired(clientFields, isClient);
  toggleRequired(providerFields, !isClient);
}

function toggleRequired(container, enabled) {
  container.querySelectorAll("input, select, textarea").forEach((el) => {
    if (enabled) el.setAttribute("required", "required");
    else el.removeAttribute("required");
  });
}

modeWrap?.addEventListener("click", (e) => {
  const btn = e.target.closest("button[data-mode]");
  if (!btn) return;
  setMode(btn.dataset.mode);
});

roleWrap?.addEventListener("click", (e) => {
  const btn = e.target.closest("button[data-role]");
  if (!btn) return;
  setRole(btn.dataset.role);
});

desc?.addEventListener("input", () => {
  if (descCount) descCount.textContent = String(desc.value.length);
});

loginForm?.addEventListener("submit", async (e) => {
  e.preventDefault();
  clearErrors();

  const email = qs("#loginEmail")?.value.trim();
  const password = qs("#loginPassword")?.value;

  const ok =
    validateEmail(email, "loginEmail") &&
    validatePassword(password, "loginPassword");
  if (!ok) return;

  try {
    const data = await login(email, password);
    if (data?.role === "provider") {
      await tryCreateProviderServiceFromDraft();
    }

    toast("success", "Logged in", `Welcome, ${data?.name || "user"}!`);
    location.href = returnTo;
  } catch (err) {
    toast("error", "Login failed", err.message || "Invalid credentials.");
  }
});

signupForm?.addEventListener("submit", async (e) => {
  e.preventDefault();
  clearErrors();

  const submitBtn = signupForm.querySelector('button[type="submit"]');
  setBusy(submitBtn, true);

  try {
    if (role === "provider") {
      await registerProviderAndCreateService();
      // success toast inside
      location.href = "/services.html?mine=1";
      return;
    }

    // client flow
    const payload = buildClientRegisterPayload();
    await register(payload);
    toast("success", "Registered", "Account created. Please log in.");
    setMode("login");
  } catch (err) {
    toast(
      "error",
      "Registration failed",
      err?.message || "Please check your data.",
    );
  } finally {
    setBusy(submitBtn, false);
  }
});

async function registerProviderAndCreateService() {
  // 1) Read + validate provider inputs
  const email = qs("#provEmail")?.value.trim();
  const password = qs("#provPassword")?.value;

  const svcName = qs("#provName")?.value.trim();
  const svcType = qs("#provType")?.value;
  const svcDesc = qs("#provDesc")?.value.trim();
  const svcPriceRaw = qs("#provPrice")?.value;
  const svcLocation = qs("#provLocation")?.value.trim();

  const ok =
    validateEmail(email, "provEmail") &&
    validatePassword(password, "provPassword") &&
    validateRequired(svcName, "provName", "Service name is required.") &&
    validateRequired(svcType, "provType", "Type is required.") &&
    validateRequired(svcDesc, "provDesc", "Description is required.") &&
    validateNumber(svcPriceRaw, "provPrice", 0) &&
    validateRequired(svcLocation, "provLocation", "Location is required.");

  if (!ok) throw new Error("Please fix the highlighted fields.");

  const servicePayload = {
    name: svcName,
    type: svcType,
    description: svcDesc,
    price: Number(svcPriceRaw),
    location: svcLocation,
  };

  // 2) Register provider account (RegisterInputs)
  const registerPayload = {
    name: svcName, // account display name (can be service name)
    email,
    password,
    role: "provider",
    language: "en",
  };

  await register(registerPayload);

  // 3) Login immediately to obtain token for provider-only endpoints
  const loginData = await login(email, password);

  if (loginData?.role !== "provider") {
    throw new Error(
      "Account created, but role is not provider. Please contact support.",
    );
  }

  // 4) Create service (provider-only)
  await createService(servicePayload);

  toast("success", "All set", "Account and service profile created.");
}

function buildClientRegisterPayload() {
  const name = qs("#clientName")?.value.trim();
  const email = qs("#clientEmail")?.value.trim();
  const password = qs("#clientPassword")?.value;

  const ok =
    validateRequired(name, "clientName", "Name is required.") &&
    validateEmail(email, "clientEmail") &&
    validatePassword(password, "clientPassword");

  if (!ok) throw new Error("Please fix the highlighted fields.");

  return {
    name,
    email,
    password,
    role: "client",
    language: "en",
  };
}

function setBusy(btn, isBusy) {
  if (!btn) return;
  btn.disabled = isBusy;
  btn.dataset.busy = isBusy ? "1" : "0";
  btn.textContent = isBusy ? "Please wait..." : "Create account";
}

function clearErrors() {
  qsa("[data-err]").forEach((el) => (el.textContent = ""));
}

function setErr(key, msg) {
  const el = qs(`[data-err="${key}"]`);
  if (el) el.textContent = msg;
}

function validateRequired(v, key, msg) {
  if (!v || !String(v).trim()) {
    setErr(key, msg);
    return 0;
  }
  return 1;
}

function validateEmail(v, key) {
  const re = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/i;
  if (!v || !re.test(String(v))) {
    setErr(key, "Please enter a valid email.");
    return 0;
  }
  return 1;
}

function validatePassword(v, key) {
  if (!v || String(v).length < 8) {
    setErr(key, "Password must be at least 8 characters.");
    return 0;
  }
  return 1;
}

function validateNumber(v, key, min) {
  const n = Number(v);
  if (Number.isNaN(n) || n < min) {
    setErr(key, `Value must be a number ≥ ${min}.`);
    return 0;
  }
  return 1;
}

async function tryCreateProviderServiceFromDraft() {
  const draftRaw = localStorage.getItem("provider_service_draft");
  if (!draftRaw) return;

  let draft;
  try {
    draft = JSON.parse(draftRaw);
  } catch {
    localStorage.removeItem("provider_service_draft");
    return;
  }

  // Basic shape validation (avoid sending garbage)
  const cleaned = sanitizeServiceDraft(draft);
  if (!cleaned) {
    localStorage.removeItem("provider_service_draft");
    toast(
      "error",
      "Setup issue",
      "Your saved service draft was invalid. Please create it again.",
    );
    return;
  }

  // Optional: prevent repeated attempts in case of persistent error
  const guardKey = "provider_service_draft_attempted";
  if (sessionStorage.getItem(guardKey) === "1") return;
  sessionStorage.setItem(guardKey, "1");

  try {
    await createService(cleaned);

    // Success: remove draft so it doesn't re-create on next login
    localStorage.removeItem("provider_service_draft");

    toast(
      "success",
      "Service created",
      "Your service profile is ready. Add time slots in your dashboard.",
    );
  } catch (err) {
    // If backend rejects because service exists / duplicate, you can decide behavior:
    // - keep draft (so user can retry)
    // - or remove it to stop repeats
    //
    // I recommend keeping it unless it's clearly a conflict.
    const msg = err?.message || "Could not create service.";

    // Heuristic: if conflict/duplicate, discard draft to avoid infinite loop
    if (
      String(msg).toLowerCase().includes("already") ||
      String(msg).toLowerCase().includes("exists")
    ) {
      localStorage.removeItem("provider_service_draft");
    }

    toast("error", "Service creation failed", msg);
  } finally {
    sessionStorage.removeItem(guardKey);
  }
}

function sanitizeServiceDraft(d) {
  const name = String(d?.name || "").trim();
  const type = String(d?.type || "").trim();
  const description = String(d?.description || "").trim();
  const location = String(d?.location || "").trim();
  const price = Number(d?.price);

  if (!name || !type || !description || !location) return null;
  if (Number.isNaN(price) || price < 0) return null;

  // match your ServiceProvider json tags: name/type/description/price/location
  return { name, type, description, price, location };
}
