import { initHeader } from "./me.js";
import {
    listServices,
    createService,
    deleteService,
    listSlots,
    createSlot,
    deleteSlot,
    getProviderBookings,
} from "./api.js";
import { qs, qsa, toast, fmtMoney } from "./ui.js";

const me = await initHeader();

// Access control
if (!me) {
    location.href = `/auth.html?returnTo=${encodeURIComponent("/provider-dashboard.html")}`;
    throw new Error("redirecting to auth");
}
if (me && !(me.role === "provider" || me.role === "admin")) {
    toast("error", "Access denied", "This page is for providers only.");
    location.href = "services.html";
    throw new Error("redirecting to services");
}

// Tabs
const tabs = qs("#dashTabs");
const tabService = qs("#tab-service");
const tabSlots = qs("#tab-slots");
const tabBookings = qs("#tab-bookings");
const goSlotsBtn = qs("#goSlotsBtn");

// Service
const myServiceBlock = qs("#myServiceBlock");
const createServiceForm = qs("#createServiceForm");
const svcName = qs("#svcName");
const svcType = qs("#svcType");
const svcDesc = qs("#svcDesc");
const svcPrice = qs("#svcPrice");
const svcLocation = qs("#svcLocation");

// Slots
const slotForm = qs("#slotForm");
const slotService = qs("#slotService");
const slotDate = qs("#slotDate");
const slotStart = qs("#slotStart");
const slotEnd = qs("#slotEnd");
const slotsList = qs("#slotsList");
const slotsMeta = qs("#slotsMeta");
const refreshSlotsBtn = qs("#refreshSlotsBtn");

// Bookings
const bookingsList = qs("#bookingsList");
const refreshBookingsBtn = qs("#refreshBookingsBtn");

let services = [];
let currentServiceId = null;

function setTab(name) {
    // buttons
    qsa("#dashTabs button[data-tab]").forEach((b) =>
        b.classList.toggle("active", b.dataset.tab === name),
    );
    // panels
    tabService.classList.toggle("hidden", name !== "service");
    tabSlots.classList.toggle("hidden", name !== "slots");
    tabBookings.classList.toggle("hidden", name !== "bookings");

    // lazy load heavy data
    if (name === "slots") void loadSlots();
    if (name === "bookings") void loadBookings();
}

tabs?.addEventListener("click", (e) => {
    const btn = e.target.closest("button[data-tab]");
    if (!btn) return;
    setTab(btn.dataset.tab);
});

goSlotsBtn?.addEventListener("click", () => setTab("slots"));

refreshSlotsBtn?.addEventListener("click", () => loadSlots());
refreshBookingsBtn?.addEventListener("click", () => loadBookings());

slotService?.addEventListener("change", () => {
    currentServiceId = slotService.value || null;
    void loadSlots();
});

createServiceForm?.addEventListener("submit", async (e) => {
    e.preventDefault();
    clearErrors();

    const name = (svcName?.value || "").trim();
    const type = (svcType?.value || "").trim();
    const description = (svcDesc?.value || "").trim();
    const location = (svcLocation?.value || "").trim();
    const priceRaw = svcPrice?.value;

    const ok =
        validateRequired(name, "svcName", "Name is required.") &&
        validateRequired(type, "svcType", "Type is required.") &&
        validateRequired(description, "svcDesc", "Description is required.") &&
        validateRequired(location, "svcLocation", "Location is required.") &&
        validateNumber(priceRaw, "svcPrice", 0);

    if (!ok) return;

    const btn = createServiceForm.querySelector('button[type="submit"]');
    setBusy(btn, true, "Creating…");
    try {
        await createService({
            name,
            type,
            description,
            price: Number(priceRaw),
            location,
        });
        toast("success", "Created", "Service profile created.");
        await loadMyServices();
    } catch (err) {
        toast("error", "Create failed", err?.message || "Try again.");
    } finally {
        setBusy(btn, false, "Create service");
    }
});

slotForm?.addEventListener("submit", async (e) => {
    e.preventDefault();
    clearErrors();

    const serviceId = slotService?.value;
    const date = slotDate?.value;
    const start = slotStart?.value;
    const end = slotEnd?.value;

    const ok =
        validateRequired(serviceId, "slotService", "Select a service.") &&
        validateRequired(date, "slotDate", "Select a date.") &&
        validateRequired(start, "slotStart", "Select start time.") &&
        validateRequired(end, "slotEnd", "Select end time.") &&
        validateTimeOrder(start, end, "slotEnd");
    if (!ok) return;

    const startIso = toRFC3339(date, start);
    const endIso = toRFC3339(date, end);

    const btn = slotForm.querySelector('button[type="submit"]');
    setBusy(btn, true, "Creating…");
    try {
        await createSlot(serviceId, { start_time: startIso, end_time: endIso });
        toast("success", "Slot created", "Clients can now book this time.");
        // keep selected service
        currentServiceId = serviceId;
        await loadSlots();
    } catch (err) {
        toast("error", "Slot creation failed", err?.message || "Try again.");
    } finally {
        setBusy(btn, false, "Create slot");
    }
});

async function loadMyServices() {
    myServiceBlock.innerHTML = "Loading…";
    try {
        // Your backend filter struct suggests: provider_id, min_price, max_price, q, type, location, limit, offset
        const providerId = me.id ?? me.ID ?? me.user_id ?? me.userId;
        const data = await listServices({
            provider_id: providerId,
            limit: 50,
            offset: 0,
        });
        services = Array.isArray(data) ? data : data.items || [];

        if (!services.length) {
            myServiceBlock.innerHTML = `
        <div class="card" style="box-shadow:none;">
          <div class="card-body">
            <h3 style="margin:0;">No service yet</h3>
            <p class="muted" style="margin:8px 0 0;">Create your first service profile below.</p>
          </div>
        </div>
      `;
            fillServiceSelect([]);
            currentServiceId = null;
            return;
        }

        // Choose a default service (first)
        const primary = services[0];
        const id = primary.id ?? primary.ID;
        currentServiceId = String(id);
        fillServiceSelect(services);

        myServiceBlock.innerHTML = services
            .map((s) => renderServiceCard(s))
            .join("");

        // wire delete buttons
        myServiceBlock
            .querySelectorAll("button[data-service-del]")
            .forEach((btn) => {
                btn.addEventListener("click", async () => {
                    const serviceId = decodeURIComponent(
                        btn.getAttribute("data-service-del") || "",
                    );
                    if (!serviceId) return;

                    const ok = confirm("Are you sure you want to delete this service?");
                    if (!ok) return;

                    const prev = btn.textContent;
                    setBusy(btn, true, "Deleting…");
                    try {
                        await deleteService(serviceId);
                        toast("success", "Deleted", "Service removed.");

                        await loadMyServices();
                        await loadSlots();
                    } catch (err) {
                        toast("error", "Delete failed", err?.message || "Try again.");
                    } finally {
                        setBusy(btn, false, prev);
                    }
                });
            });
    } catch (err) {
        myServiceBlock.innerHTML = `<p class="muted">Could not load service.</p>`;
        toast("error", "Load failed", err?.message || "Try again.");
    }
}

function fillServiceSelect(items) {
    if (!slotService) return;
    slotService.innerHTML = "";
    if (!items.length) {
        slotService.innerHTML = `<option value="">No services</option>`;
        return;
    }
    slotService.innerHTML = items
        .map((s, idx) => {
            const id = s.id ?? s.ID;
            const name = escapeHtml(s.name ?? s.Name ?? `Service ${idx + 1}`);
            return `<option value="${String(id)}">${name}</option>`;
        })
        .join("");
    // keep selection if possible
    if (currentServiceId) slotService.value = String(currentServiceId);
}

async function loadSlots() {
    if (!slotService || !slotService.value) {
        slotsMeta.textContent = "-";
        slotsList.innerHTML = `<p class="muted">Create a service first.</p>`;
        return;
    }

    slotsList.innerHTML = "Loading…";
    slotsMeta.textContent = "Loading…";
    const serviceId = slotService.value;

    try {
        const data = await listSlots(serviceId);
        const items = Array.isArray(data) ? data : data.items || [];
        slotsMeta.textContent = `${items.length} slots`;

        if (!items.length) {
            slotsList.innerHTML = `<p class="muted">No available slots yet. Create one above.</p>`;
            return;
        }

        slotsList.innerHTML = `
      <div class="service-list">
        ${items
            .map((sl) => {
                const id = sl.id ?? sl.ID;
                const start = fmtDateTime(
                    sl.start_time ?? sl.StartTime ?? sl.startTime,
                );
                const end = fmtDateTime(sl.end_time ?? sl.EndTime ?? sl.endTime);
                const date = fmtDate(sl.date ?? sl.Date);
                return `
              <div class="card" style="box-shadow:none;">
                <div class="card-body">
                  <div class="row" style="gap:10px; align-items:center;">
                    <div>
                      <h3 style="margin:0;">${date}</h3>
                      <p class="muted" style="margin:6px 0 0;">${start} → ${end}</p>
                    </div>
                    <div style="margin-left:auto; display:flex; gap:10px; align-items:center;">
                      <span class="badge">available</span>
                      <button class="btn btn-danger btn-sm" data-slot-del="${id}">Delete</button>
                    </div>
                  </div>
                </div>
              </div>
            `;
            })
            .join("")}
      </div>
    `;

        slotsList.querySelectorAll("button[data-slot-del]").forEach((btn) => {
            btn.addEventListener("click", async () => {
                const slotId = btn.getAttribute("data-slot-del");
                const prev = btn.textContent;
                setBusy(btn, true, "Deleting…");
                try {
                    await deleteSlot(serviceId, slotId);
                    toast("success", "Deleted", "Slot removed.");
                    await loadSlots();
                } catch (err) {
                    toast("error", "Delete failed", err?.message || "Try again.");
                } finally {
                    setBusy(btn, false, prev);
                }
            });
        });
    } catch (err) {
        slotsMeta.textContent = "-";
        slotsList.innerHTML = `<p class="muted">Could not load slots.</p>`;
        toast("error", "Failed to load slots", err?.message || "Try again.");
    }
}

async function loadBookings() {
    bookingsList.innerHTML = "Loading…";
    try {
        const data = await getProviderBookings();
        const items = Array.isArray(data) ? data : data.items || [];

        if (!items.length) {
            bookingsList.innerHTML = `<p class="muted">No bookings yet.</p>`;
            return;
        }

        bookingsList.innerHTML = `
      <div class="service-list">
        ${items
            .map((b) => {
                const id = b.id ?? b.ID;
                const serviceId = b.service_id ?? b.serviceId ?? b.ServiceID;
                const slotId = b.slot_id ?? b.slotId ?? b.SlotID;
                const userId = b.user_id ?? b.userId ?? b.UserID;
                const status = String(b.status ?? b.Status ?? "-");

                return `
              <div class="card" style="box-shadow:none;">
  <div class="card-body">
    <div class="row" style="display:flex; align-items:flex-start; gap:12px;">
            <div>
        <h3 style="margin:0;">Booking #${id}</h3>
        <p class="muted" style="margin:6px 0 0;">
          ServiceID: ${escapeHtml(serviceId)} •
          SlotID: ${escapeHtml(slotId)} •
          UserID: ${escapeHtml(userId)}
        </p>
      </div>
      <div style="margin-left:auto;">
        <span class="badge">${escapeHtml(status)}</span>
      </div>

    </div>
  </div>
</div>`;
            })
            .join("")}
      </div>
    `;
    } catch (err) {
        bookingsList.innerHTML = `<p class="muted">Could not load bookings.</p>`;
        toast("error", "Failed to load bookings", err?.message || "Try again.");
    }
}

function renderServiceCard(s) {
    const id = s.id ?? s.ID;
    const name = escapeHtml(s.name ?? s.Name ?? "Untitled service");
    const type = escapeHtml(s.type ?? s.Type ?? "-");
    const location = escapeHtml(s.location ?? s.Location ?? "-");
    const desc = escapeHtml(s.description ?? s.Description ?? "");
    const price = fmtMoney(s.price ?? s.Price);

    return `
    <article class="card" style="box-shadow:none;">
      <div class="card-body">
        <div class="card-title">
          <div style="display:grid; gap:8px;">
            <div style="display:flex; gap:10px; align-items:center; flex-wrap:wrap;">
              <h3 style="margin:0;">${name}</h3>
              <span class="badge">${type}</span>
            </div>
            <div class="service-meta">
              <span class="meta-item"><strong>Location:</strong> ${location}</span>
              <span class="meta-item"><strong>Avg price:</strong> ${price}</span>
            </div>
          </div>
          <div style="display:flex; gap:10px; align-items:center;">
  <a class="btn btn-primary btn-sm" href="/service.html?id=${encodeURIComponent(id)}">View details</a>
  <button class="btn btn-danger btn-sm" type="button" data-service-del="${encodeURIComponent(id)}">
    Delete
  </button>
</div>
        </div>

        <div class="hr"></div>
        <p>${desc || "No description provided."}</p>
      </div>
    </article>
  `;
}

function toRFC3339(dateStr, timeStr) {
    // date: YYYY-MM-DD, time: HH:MM
    // Use local time so provider inputs are intuitive; backend stores time.Time.
    const dt = new Date(`${dateStr}T${timeStr}:00`);
    return dt.toISOString();
}

function fmtDate(v) {
    try {
        const d = new Date(v);
        if (Number.isNaN(d.getTime())) return escapeHtml(v);
        return d.toLocaleDateString(undefined, {
            year: "numeric",
            month: "short",
            day: "2-digit",
        });
    } catch {
        return escapeHtml(v);
    }
}

function fmtDateTime(v) {
    try {
        const d = new Date(v);
        if (Number.isNaN(d.getTime())) return escapeHtml(v);
        return d.toLocaleTimeString(undefined, {
            hour: "2-digit",
            minute: "2-digit",
        });
    } catch {
        return escapeHtml(v);
    }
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
        return false;
    }
    return true;
}

function validateNumber(v, key, min) {
    const n = Number(v);
    if (Number.isNaN(n) || n < min) {
        setErr(key, `Value must be a number ≥ ${min}.`);
        return false;
    }
    return true;
}

function validateTimeOrder(start, end, key) {
    if (!start || !end) return true;
    if (String(end) <= String(start)) {
        setErr(key, "End time must be after start time.");
        return false;
    }
    return true;
}

function setBusy(el, isBusy, label) {
    if (!el) return;
    el.disabled = isBusy;
    if (label) el.textContent = label;
}

function escapeHtml(s) {
    return String(s ?? "")
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#039;");
}

// Init
await loadMyServices();
setTab("service");
