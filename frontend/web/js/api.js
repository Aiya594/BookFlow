import { toast } from "./ui.js";

const BASE = "http://localhost:8080"; 

export function getToken() {
    return localStorage.getItem("access_token") || "";
}

export function setToken(t) {
    if (!t) localStorage.removeItem("access_token");
    else localStorage.setItem("access_token", t);
}

export async function apiFetch(path, { method = "GET", body, headers } = {}) {
    const token = getToken();

    const res = await fetch(BASE + path, {
        method,
        headers: {
            ...(body ? { "Content-Type": "application/json" } : {}),
            ...(token ? { Authorization: `Bearer ${token}` } : {}),
            ...(headers || {}),
        },
        body: body ? JSON.stringify(body) : undefined,
        credentials: "include",
    });

    // try to parse json if any
    const text = await res.text();
    let data = null;
    if (text) {
        try {
            data = JSON.parse(text);
        } catch {
            data = text;
        }
    }

    if (!res.ok) {
        // global 401 handling
        if (res.status === 401) {
            setToken("");
            // don't spam toasts on every request; show only if not on auth page
            if (!location.pathname.endsWith("auth.html")) {
                toast("error", "Session expired", "Please log in again.");
                const returnTo = encodeURIComponent(
                    location.pathname + location.search,
                );
                location.href = `auth.html?returnTo=${returnTo}`;
            }
        }
        const msg =
            data && data.message
                ? data.message
                : typeof data === "string"
                    ? data
                    : `Request failed (${res.status})`;
        throw new Error(msg);
    }

    return data;
}

/* Auth */
export async function login(email, password) {
    const data = await apiFetch("/api/v1/auth/login", {
        method: "POST",
        body: { email, password },
    });
    if (data?.access_token) setToken(data.access_token);
    return data;
}

export async function register(payload) {
    return apiFetch("/api/v1/auth/register", {
        method: "POST",
        body: payload,
    });
}

// TODO: Email verification disabled - uncomment to re-enable
// export async function verifyEmail(email, code) {
//     return apiFetch("/api/v1/auth/verify", {
//         method: "POST",
//         body: { email, code },
//     });
// }

// export async function resendVerification(email) {
//     return apiFetch("/api/v1/auth/resend-verification", {
//         method: "POST",
//         body: { email },
//     });
// }

export async function logout() {
    try {
        await apiFetch("/api/v1/auth/logout", { method: "POST" });
    } finally {
        setToken("");
    }
}

export async function getMe() {
    return apiFetch("/api/v1/users/me");
}

/* Services */
export async function listServices(params) {
    const p = new URLSearchParams();
    Object.entries(params || {}).forEach(([k, v]) => {
        if (v === null || v === undefined || v === "") return;
        p.set(k, String(v));
    });
    const qs = p.toString();
    return apiFetch(`/api/v1/services${qs ? "?" + qs : ""}`);
}

export async function createService(payload) {
    return apiFetch("/api/v1/services", {
        method: "POST",
        body: payload,
    });
}

export async function getService(id) {
    return apiFetch(`/api/v1/services/${encodeURIComponent(id)}`);
}

export async function listSlots(serviceId) {
    return apiFetch(`/api/v1/services/${encodeURIComponent(serviceId)}/slots`);
}

export async function updateService(id, patch) {
    return apiFetch(`/api/v1/services/${encodeURIComponent(id)}`, {
        method: "PATCH",
        body: patch,
    });
}

export async function deleteService(id) {
    return apiFetch(`/api/v1/services/${encodeURIComponent(id)}`, {
        method: "DELETE",
    });
}

// Provider slot management
export async function createSlot(serviceId, { start_time, end_time }) {
    return apiFetch(`/api/v1/services/${encodeURIComponent(serviceId)}/slots`, {
        method: "POST",
        body: { start_time, end_time },
    });
}

export async function deleteSlot(serviceId, slotId) {
    return apiFetch(
        `/api/v1/services/${encodeURIComponent(serviceId)}/slots/${encodeURIComponent(slotId)}`,
        {
            method: "DELETE",
        },
    );
}

/* Bookings */
export async function createBooking(serviceId, slotId) {
    return apiFetch("/api/v1/bookings", {
        method: "POST",
        body: { service_id: Number(serviceId), slot_id: Number(slotId) },
    });
}

export async function providerCreateBookingByEmail(
    serviceId,
    slotId,
    clientEmail,
) {
    return apiFetch("/api/v1/provider/bookings", {
        method: "POST",
        body: {
            service_id: Number(serviceId),
            slot_id: Number(slotId),
            client_email: String(clientEmail || "").trim(),
        },
    });
}

export async function getMyBookings() {
    return apiFetch("/api/v1/bookings/me");
}

export async function getProviderBookings() {
    return apiFetch("/api/v1/provider/bookings");
}

export async function confirmBooking(bookingId) {
    return apiFetch(`/api/v1/bookings/${encodeURIComponent(bookingId)}/confirm`, {
        method: "POST",
    });
}

export async function adminListUsers({ search = "", limit = 50, offset = 0 } = {}) {
    const p = new URLSearchParams();
    if (search) p.set("search", String(search));
    if (limit !== null && limit !== undefined) p.set("limit", String(limit));
    if (offset !== null && offset !== undefined) p.set("offset", String(offset));
    const qs = p.toString();
    return apiFetch(`/api/v1/admin/users${qs ? "?" + qs : ""}`);
}

export async function adminDeleteUser(id) {
    return apiFetch(`/api/v1/admin/users/${encodeURIComponent(id)}`, {
        method: "DELETE",
    });
}
