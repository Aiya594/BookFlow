import {
    login,
    register,
    createService,
    // TODO: Email verification disabled - uncomment to re-enable
    // verifyEmail,
    // resendVerification,
} from "./api.js";
import { qs, qsa, toast } from "./ui.js";

const modeWrap = qs("#mode");
const roleWrap = qs("#role");

const loginForm = qs("#loginForm");
const signupForm = qs("#signupForm");
const verifyForm = qs("#verifyForm");

const clientFields = qs("#clientFields");
const providerFields = qs("#providerFields");

const desc = qs("#provDesc");
const descCount = qs("#descCount");

let mode = "login";
let role = "client";

const PENDING_VERIFY_EMAIL_KEY = "pending_verify_email";

const url = new URL(location.href);
const returnTo = url.searchParams.get("returnTo") || "/services.html";

function isNotVerifiedError(err) {
    // TODO: Email verification disabled - uncomment to re-enable
    // const msg = String(err?.message || err || "").toLowerCase();
    // return msg.includes("not verified") || msg.includes("verify") || msg.includes("verification");
    return false;
}

function setMode(next) {
    mode = next;
    qsa("#mode button").forEach((b) =>
        b.classList.toggle("active", b.dataset.mode === mode),
    );
    loginForm.classList.toggle("hidden", mode !== "login");
    signupForm.classList.toggle("hidden", mode !== "signup");
    // TODO: Email verification disabled - uncomment to re-enable
    // verifyForm?.classList.toggle("hidden", mode !== "verify");
}

function showVerify(email) {
    const e = String(email || "").trim();
    if (!e) return;

    sessionStorage.setItem(PENDING_VERIFY_EMAIL_KEY, e);
    const emailInput = qs("#verifyEmail");
    const codeInput = qs("#verifyCode");
    if (emailInput) emailInput.value = e;
    if (codeInput) codeInput.value = "";
    setMode("verify");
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

// TODO: Email verification disabled - uncomment to re-enable
const pendingVerifyEmail = sessionStorage.getItem(PENDING_VERIFY_EMAIL_KEY);
// if (pendingVerifyEmail) {
//     showVerify(pendingVerifyEmail);
// }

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
        sessionStorage.removeItem(PENDING_VERIFY_EMAIL_KEY);
        if (data?.role === "provider") {
            await tryCreateProviderServiceFromDraft();
        }

        toast("success", "Logged in", `Welcome, ${data?.name || "user"}!`);
        location.href = returnTo;
    } catch (err) {
        // TODO: Email verification disabled - uncomment to re-enable
        // if (isNotVerifiedError(err)) {
        //     toast(
        //         "info",
        //         "Email verification required",
        //         "Please verify your email before logging in.",
        //     );
        //     showVerify(email);
        //     return;
        // }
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
            // Provider service is created after verification + login
            return;
        }

        const payload = buildClientRegisterPayload();
        await register(payload);
        // TODO: Email verification disabled - uncomment to re-enable
        // toast("success", "Registered", "We sent a verification code to your email.");
        // showVerify(payload.email);
        toast("success", "Registered", "Account created successfully!");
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

// TODO: Email verification disabled - uncomment to re-enable
// verifyForm?.addEventListener("submit", async (e) => {
//     e.preventDefault();
//     clearErrors();
//
//     const email = qs("#verifyEmail")?.value.trim();
//     const code = qs("#verifyCode")?.value.trim();
//
//     const ok =
//         validateEmail(email, "verifyEmail") &&
//         validateRequired(code, "verifyCode", "Code is required.") &&
//         (/^\d{6}$/.test(code) ? 1 : (setErr("verifyCode", "Enter 6 digits."), 0));
//     if (!ok) return;
//
//     const submitBtn = verifyForm.querySelector('button[type="submit"]');
//     setBusyVerify(submitBtn, true);
//     try {
//         await verifyEmail(email, code);
//         sessionStorage.removeItem(PENDING_VERIFY_EMAIL_KEY);
//         toast("success", "Email verified", "Now you can log in.");
//         setMode("login");
//         const loginEmail = qs("#loginEmail");
//         if (loginEmail) loginEmail.value = email;
//         qs("#loginPassword")?.focus();
//     } catch (err) {
//         toast("error", "Verification failed", err?.message || "Invalid code.");
//     } finally {
//         setBusyVerify(submitBtn, false);
//     }
// });
// TODO: Email verification disabled - uncomment to re-enable
// qs("#resendCodeBtn")?.addEventListener("click", async () => {
//     const email = qs("#verifyEmail")?.value.trim();
//     if (!validateEmail(email, "verifyEmail")) return;
//
//     const btn = qs("#resendCodeBtn");
//     btn && (btn.disabled = true);
//     try {
//         await resendVerification(email);
//         toast("success", "Code sent", "Verification code was sent to your email.");
//     } catch (err) {
//         toast("error", "Could not resend", err?.message || "Try again.");
//     } finally {
//         btn && (btn.disabled = false);
//     }
// });
// TODO: Email verification disabled - uncomment to re-enable
// qs("#backToLoginBtn")?.addEventListener("click", () => {
//     sessionStorage.removeItem(PENDING_VERIFY_EMAIL_KEY);
//     setMode("login");
// });

async function registerProviderAndCreateService() {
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

    const registerPayload = {
        name: svcName, // account display name (can be service name)
        email,
        password,
        role: "provider",
        language: "en",
    };

    localStorage.setItem("provider_service_draft", JSON.stringify(servicePayload));

    await register(registerPayload);

    // TODO: Email verification disabled - uncomment to re-enable
    // toast(
    //     "success",
    //     "Registered",
    //     "We sent a verification code to your email. Verify it, then log in to finish setup.",
    // );
    // showVerify(email);
    toast("success", "Registered", "Account created successfully!");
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

function setBusyVerify(btn, isBusy) {
    if (!btn) return;
    btn.disabled = isBusy;
    btn.textContent = isBusy ? "Verifying..." : "Verify email";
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
