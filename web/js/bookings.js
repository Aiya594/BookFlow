import { initHeader } from "./me.js";
import { getMyBookings } from "./api.js";
import { qs, toast } from "./ui.js";

const me = await initHeader();
const list = qs("#list");

if (!me) {
    location.href = `/auth.html?returnTo=${encodeURIComponent("bookings.html")}`;
}
if (me && !(me.role === "client" || me.role === "admin")) {
    toast("error", "Access denied", "This page is for clients only.");
    location.href = "services.html";
}

async function load() {
    list.innerHTML = "Loading…";
    try {
        const data = await getMyBookings();
        const items = Array.isArray(data) ? data : data.items || [];
        if (!items.length) {
            list.innerHTML = `<p class="muted">No bookings yet.</p>`;
            return;
        }

        list.innerHTML = `
      <div class="service-list">
        ${items
            .map(
                (b) => `
          <div class="card" style="box-shadow:none;">
            <div class="card-body">
              <div class="row">
                <div>
                  <h3 style="margin:0;">Booking #${b.id ?? b.ID ?? b.Id}</h3>
                  <p class="muted" style="margin:6px 0 0;">
                    ServiceID: ${b.service_id ?? b.serviceId ?? b.ServiceID} • SlotID: ${b.slot_id ?? b.slotId ?? b.SlotID}
                  </p>
                </div>
                <span class="badge">${b.status ?? b.Status ?? "-"}</span>
              </div>
            </div>
          </div>
        `,
            )
            .join("")}
      </div>
    `;
    } catch (e) {
        toast("error", "Failed to load bookings", e.message || "Try again.");
        list.innerHTML = `<p class="muted">Could not load bookings.</p>`;
    }
}

await load();
