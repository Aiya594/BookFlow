import { initHeader } from "./me.js";
import {
  getService,
  listSlots,
  createBooking,
  confirmBooking,
  createSlot,
  deleteSlot,
  providerCreateBookingByEmail,
  updateService,
} from "./api.js";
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

const providerBookingForm = qs("#providerBookingForm");
const providerSelectedSlot = qs("#providerSelectedSlot");
const providerSelectedSlotId = qs("#providerSelectedSlotId");
const clientEmailInput = qs("#clientEmail");

const serviceEditPanel = qs("#serviceEditPanel");
const serviceUpdateForm = qs("#serviceUpdateForm");
const editName = qs("#editName");
const editType = qs("#editType");
const editDescription = qs("#editDescription");
const editLocation = qs("#editLocation");
const editPrice = qs("#editPrice");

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
    canManageSlots = Boolean(
      me && me.role === "provider" && pid && Number(pid) === Number(me.id),
    );
    providerPanel?.classList.toggle("hidden", !canManageSlots);
    serviceEditPanel?.classList.toggle("hidden", !canManageSlots);
    if (canManageSlots) fillEditForm(service);

    const slots = await listSlots(id);
    renderClientSlots(slots);
    renderProviderSlots(slots);
  } catch (e) {
    toast("error", "Failed to load service", e.message || "Try again.");
  }
}

function renderService(s) {
  serviceName.textContent = s.name || s.Name || "Untitled service";
  typeBadge.textContent = s.type || s.Type || "-";
  serviceDesc.textContent =
    s.description || s.Description || "No description provided.";

  const loc = s.location || s.Location || "-";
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

function fillEditForm(s) {
  if (!s) return;
  if (editName) editName.value = s.name ?? s.Name ?? "";
  if (editType) editType.value = s.type ?? s.Type ?? "";
  if (editDescription)
    editDescription.value = s.description ?? s.Description ?? "";
  if (editLocation) editLocation.value = s.location ?? s.Location ?? "";
  const p = s.price ?? s.Price;
  if (editPrice)
    editPrice.value = p === null || p === undefined ? "" : String(p);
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
          <strong>${start} - ${end}</strong>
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

      // client form
      if (selectedSlot) selectedSlot.value = label;

      // provider form
      if (providerSelectedSlot) providerSelectedSlot.value = label;
      if (providerSelectedSlotId)
        providerSelectedSlotId.value = selectedSlotId || "";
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
          <strong>${start} - ${end}</strong>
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

providerBookingForm?.addEventListener("submit", async (e) => {
  e.preventDefault();

  if (!me) {
    const returnTo = encodeURIComponent(`service.html?id=${id}`);
    location.href = `/auth.html?returnTo=${returnTo}`;
    return;
  }

  if (!canManageSlots) {
    toast(
      "error",
      "Not allowed",
      "Only the service owner can create bookings for clients.",
    );
    return;
  }

  const slotId = providerSelectedSlotId?.value || selectedSlotId;
  const email = clientEmailInput?.value?.trim();

  if (!slotId) {
    toast("error", "Select a slot", "Please choose a slot first.");
    return;
  }

  if (!email) {
    toast("error", "Missing email", "Please enter client email.");
    return;
  }

  try {
    const created = await providerCreateBookingByEmail(id, slotId, email);

    const bookingId = created?.id ?? created?.ID;
    toast(
      "success",
      "Booking created",
      bookingId
        ? `Created booking #${bookingId} for ${email}.`
        : `Created booking for ${email}.`,
    );

    // reset provider booking form (slot оставим выбранным или очистим — я очищу email)
    if (clientEmailInput) clientEmailInput.value = "";

    // refresh slots (slot должен стать занятым / недоступным)
    const refreshed = await listSlots(id);
    renderClientSlots(refreshed);
    renderProviderSlots(refreshed);
  } catch (err) {
    toast("error", "Create failed", err.message || "Try again.");
  }
});

serviceUpdateForm?.addEventListener("submit", async (e) => {
  e.preventDefault();

  if (!me) {
    const returnTo = encodeURIComponent(`service.html?id=${id}`);
    location.href = `/auth.html?returnTo=${returnTo}`;
    return;
  }
  if (!canManageSlots) {
    toast(
      "error",
      "Not allowed",
      "Only the service owner can edit this service.",
    );
    return;
  }

  const patch = {};
  const name = (editName?.value || "").trim();
  const type = (editType?.value || "").trim();
  const description = (editDescription?.value || "").trim();
  const location = (editLocation?.value || "").trim();
  const priceRaw = (editPrice?.value || "").trim();

  if (name) patch.name = name;
  if (type) patch.type = type;
  if (description) patch.description = description;
  if (location) patch.location = location;
  if (priceRaw !== "") {
    const price = Number(priceRaw);
    if (Number.isNaN(price) || price < 0) {
      toast("error", "Invalid price", "Price must be a number ≥ 0.");
      return;
    }
    patch.price = price;
  }

  if (Object.keys(patch).length === 0) {
    toast("error", "Nothing to update", "Change at least one field.");
    return;
  }

  const btn = serviceUpdateForm.querySelector('button[type="submit"]');
  const prev = btn?.textContent || "Save changes";
  if (btn) btn.textContent = "Saving…";
  if (btn) btn.disabled = true;

  try {
    const updated = await updateService(id, patch);

    service =
      updated && typeof updated === "object" ? updated : await getService(id);

    renderService(service);
    fillEditForm(service);

    toast("success", "Updated", "Service info saved.");
  } catch (err) {
    toast("error", "Update failed", err.message || "Try again.");
  } finally {
    if (btn) btn.disabled = false;
    if (btn) btn.textContent = prev;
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

  if (
    Number.isNaN(start.getTime()) ||
    Number.isNaN(end.getTime()) ||
    end <= start
  ) {
    toast("error", "Invalid time", "End time must be after start time.");
    return;
  }

  try {
    await createSlot(id, {
      start_time: start.toISOString(),
      end_time: end.toISOString(),
    });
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
