import { initHeader } from "./me.js";
import { getService, listSlots, createBooking, confirmBooking, createSlot, deleteSlot } from "./api.js";
import { qs, toast, fmtMoney, fmtDateTime } from "./ui.js";

const me = await initHeader();

const params = new URLSearchParams(location.search);
const id = params.get("id");

if (!id) {
    toast("error", "Missing service id", "Open this page from the catalog.");
    location.href = "services.html";
}

const serviceName = qs("#serviceName");
const serviceMeta = qs("#serviceMeta");
const serviceDesc = qs("#serviceDesc");
const typeBadge = qs("#typeBadge");
const providerLink = qs("#providerLink");

const slotsWrap = qs("#slots");
const selectedSlot = qs("#selectedSlot");
const bookingForm = qs("#bookingForm");

// Provider slot management UI (exists only on service.html)
const providerPanel = qs("#providerPanel");
const slotForm = qs("#slotForm");
const slotStart = qs("#slotStart");
const slotEnd = qs("#slotEnd");
const providerSlots = qs("#providerSlots");

let selectedSlotId = null;
let service = null;
let canManageSlots = false;

async function load() {
  try {
    service = await getService(id);
    renderService(service);
    const pid = service.provider_id ?? service.providerId ?? service.ProviderID;
    canManageSlots = Boolean(me && me.role === "provider" && pid && Number(pid) === Number(me.id));
    providerPanel?.classList.toggle("hidden", !canManageSlots);

    const slots = await listSlots(id);
    renderClientSlots(slots);
    renderProviderSlots(slots);
  } catch (e) {
    toast("error", "Failed to load service", e.message || "Try again.");
  }
}

function renderService(s) {
  serviceName.textContent = s.name || s.Name || "Untitled service";
  typeBadge.textContent = s.type || s.Type || "—";
  serviceDesc.textContent = s.description || s.Description || "No description provided.";

  const loc = s.location || s.Location || "—";
  const price = fmtMoney(s.price ?? s.Price);
  serviceMeta.textContent = `Location: ${loc} • Avg price: ${price}`;

  // Link back to catalog filtered by provider
  const pid = s.provider_id ?? s.providerId ?? s.ProviderID;
  if (pid) {
    providerLink.href = `/services.html?provider_id=${encodeURIComponent(pid)}&offset=0&limit=20`;
  } else {
    providerLink.classList.add("hidden");
  }
}

function normalizeSlotsResp(slots) {
  return Array.isArray(slots) ? slots : slots?.items || [];
}

function renderClientSlots(slotsResp) {
  const items = normalizeSlotsResp(slotsResp);

  if (!items.length) {
    slotsWrap.innerHTML = `
      <div class="card" style="box-shadow:none;">
        <div class="card-body">
          <h3>No free slots</h3>
          <p>Please check back later.</p>
        </div>
      </div>
    `;
    return;
  }

  slotsWrap.innerHTML = items
    .map((sl) => {
      const slotId = sl.id ?? sl.ID;
      const start = fmtDateTime(sl.startTime || sl.start_time || sl.StartTime);
      const end = fmtDateTime(sl.endTime || sl.end_time || sl.EndTime);
      const date = fmtDateTime(sl.date || sl.Date);

      return `
      <div class="slot" data-slot-id="${slotId}">
        <div class="time">
          <strong>${start} — ${end}</strong>
          <span>${date}</span>
        </div>
        <button class="btn btn-outline btn-sm" type="button">Select</button>
      </div>
    `;
    })
    .join("");

  slotsWrap.querySelectorAll(".slot").forEach((el) => {
    el.addEventListener("click", () => {
      selectedSlotId = el.getAttribute("data-slot-id");
      const label = el.querySelector("strong")?.textContent || "Selected";
      selectedSlot.value = label;
    });
  });
}

function renderProviderSlots(slotsResp) {
  if (!canManageSlots || !providerSlots) return;

  const items = normalizeSlotsResp(slotsResp);

  if (!items.length) {
    providerSlots.innerHTML = `
      <div class="card" style="box-shadow:none;">
        <div class="card-body">
          <h4 style="margin:0;">No slots yet</h4>
          <p class="hint">Create your first slot using the form above.</p>
        </div>
      </div>
    `;
    return;
  }

  providerSlots.innerHTML = items
    .map((sl) => {
      const slotId = sl.id ?? sl.ID;
      const start = fmtDateTime(sl.startTime || sl.start_time || sl.StartTime);
      const end = fmtDateTime(sl.endTime || sl.end_time || sl.EndTime);
      return `
      <div class="slot" data-slot-id="${slotId}">
        <div class="time">
          <strong>${start} — ${end}</strong>
          <span class="muted">Slot #${slotId}</span>
        </div>
        <button class="btn btn-danger btn-sm" type="button" data-del>Delete</button>
      </div>
    `;
    })
    .join("");

  providerSlots.querySelectorAll("[data-del]").forEach((btn) => {
    btn.addEventListener("click", async (e) => {
      const wrap = e.target.closest(".slot");
      const slotId = wrap?.getAttribute("data-slot-id");
      if (!slotId) return;

      try {
        await deleteSlot(id, slotId);
        toast("success", "Slot deleted", "The slot has been removed.");

        const refreshed = await listSlots(id);
        renderClientSlots(refreshed);
        renderProviderSlots(refreshed);
      } catch (err) {
        toast("error", "Delete failed", err.message || "Try again.");
      }
    });
  });
}

// bookingForm?.addEventListener("submit", async (e) => {
//   e.preventDefault();
//
//   if (!me) {
//     const returnTo = encodeURIComponent(`service.html?id=${id}`);
//     location.href = `/auth.html?returnTo=${returnTo}`;
//     return;
//   }
//
//   if (me.role !== "client") {
//     toast("error", "Not allowed", "Only clients can book slots.");
//     return;
//   }
//
//   if (!selectedSlotId) {
//     toast("error", "Select a slot", "Please choose a free slot first.");
//     return;
//   }
//
//   try {
//     await createBooking(id, selectedSlotId);
//     toast("success", "Booking confirmed", "Your slot has been booked.");
//     selectedSlotId = null;
//     selectedSlot.value = "";
//
//     const refreshed = await listSlots(id);
//     renderClientSlots(refreshed);
//     renderProviderSlots(refreshed);
//   } catch (err) {
//     toast("error", "Booking failed", err.message || "Try again.");
//   }
// });

bookingForm?.addEventListener("submit", async (e) => {
    e.preventDefault();

    if (!me) {
        const returnTo = encodeURIComponent(`service.html?id=${id}`);
        location.href = `/auth.html?returnTo=${returnTo}`;
        return;
    }

    if (me.role !== "client") {
        toast("error", "Not allowed", "Only clients can book slots.");
        return;
    }

    if (!selectedSlotId) {
        toast("error", "Select a slot", "Please choose a free slot first.");
        return;
    }

    try {
        // 1) Create booking (expected: pending)
        const created = await createBooking(id, selectedSlotId);

        // Be resilient to casing: id/status might differ
        const bookingId = created?.id ?? created?.ID;
        const status = (created?.status ?? created?.Status ?? "").toLowerCase();

        if (!bookingId) {
            // If backend returns nothing (or only message), you can't confirm here
            toast(
                "success",
                "Booking created",
                "Booking was created. Open 'My bookings' to confirm it.",
            );
            // refresh slots anyway
            const refreshed = await listSlots(id);
            renderClientSlots(refreshed);
            renderProviderSlots(refreshed);
            return;
        }

        // 2) Confirm booking
        // If it's already confirmed, no need to confirm again
        if (status !== "confirmed") {
            await confirmBooking(bookingId);
        }

        toast("success", "Booking confirmed", "Your slot has been booked.");
        selectedSlotId = null;
        selectedSlot.value = "";

        const refreshed = await listSlots(id);
        renderClientSlots(refreshed);
        renderProviderSlots(refreshed);
    } catch (err) {
        toast("error", "Booking failed", err.message || "Try again.");
    }
});


slotForm?.addEventListener("submit", async (e) => {
  e.preventDefault();
  if (!canManageSlots) return;

  const startLocal = slotStart?.value;
  const endLocal = slotEnd?.value;

  if (!startLocal || !endLocal) {
    toast("error", "Missing time", "Please choose start and end.");
    return;
  }

  const start = new Date(startLocal);
  const end = new Date(endLocal);

  if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime()) || end <= start) {
    toast("error", "Invalid time", "End time must be after start time.");
    return;
  }

  try {
    await createSlot(id, { start_time: start.toISOString(), end_time: end.toISOString() });
    toast("success", "Slot created", "Clients can book this slot now.");

    // reset
    slotStart.value = "";
    slotEnd.value = "";

    const refreshed = await listSlots(id);
    renderClientSlots(refreshed);
    renderProviderSlots(refreshed);
  } catch (err) {
    toast("error", "Create failed", err.message || "Try again.");
  }
});

await load();
