import { initHeader } from "./me.js";
import { listServices } from "./api.js";
import { qs, toast, fmtMoney, readQueryParams, setQueryParams } from "./ui.js";

const me = await initHeader();

const form = qs("#filtersForm");
const resetBtn = qs("#resetBtn");
const results = qs("#results");
const resultsMeta = qs("#resultsMeta");
const pageMeta = qs("#pageMeta");
const prevBtn = qs("#prevBtn");
const nextBtn = qs("#nextBtn");

const queryEl = qs("#query");
const typeEl = qs("#type");
const locationEl = qs("#location");
const minPriceEl = qs("#minPrice");
const maxPriceEl = qs("#maxPrice");
const limitEl = qs("#limit");

let debounceTimer = null;

/**
 * Backend expects:
 *  q, type, location, provider_id, min_price, max_price, limit, offset
 */

function normalizeUrlState() {
  const p = readQueryParams();

  // Support old client-side param names if any are present.
  // This prevents "empty results" when the URL contains minPrice/maxPrice/query/providerId.
  const remap = {};
  if (p.query && !p.q) remap.q = p.query;
  if (p.providerId && !p.provider_id) remap.provider_id = p.providerId;
  if (p.minPrice && !p.min_price) remap.min_price = p.minPrice;
  if (p.maxPrice && !p.max_price) remap.max_price = p.maxPrice;

  // Provider shortcut: services.html?mine=1
  if (p.mine === "1" && me?.role === "provider") {
    remap.provider_id = String(me.id);
    remap.offset = "0";
  }

  // If we remapped anything, persist it into the URL once.
  if (Object.keys(remap).length) {
    // Also remove legacy keys to keep the URL clean.
    const cleanup = {
      query: "",
      providerId: "",
      minPrice: "",
      maxPrice: "",
    };
    setQueryParams({ ...cleanup, ...remap });
  }
}

function loadFormFromUrl() {
  const p = readQueryParams();
  queryEl.value = p.q || "";
  typeEl.value = p.type || "";
  locationEl.value = p.location || "";
  minPriceEl.value = p.min_price || "";
  maxPriceEl.value = p.max_price || "";
  limitEl.value = p.limit || "20";
}

function currentParams() {
  const p = readQueryParams();

  const limit = Number(limitEl.value || p.limit || 20);
  const offset = Number(p.offset || 0);

  return {
    q: (queryEl.value || "").trim(),
    type: typeEl.value || "",
    location: (locationEl.value || "").trim(),
    provider_id: p.provider_id || "",
    min_price: minPriceEl.value ? Number(minPriceEl.value) : "",
    max_price: maxPriceEl.value ? Number(maxPriceEl.value) : "",
    limit,
    offset,
  };
}

async function fetchAndRender() {
  const p = currentParams();

  // sync URL (backend names)
  setQueryParams({
    q: p.q || "",
    type: p.type || "",
    location: p.location || "",
    provider_id: p.provider_id || "",
    min_price: p.min_price === "" ? "" : p.min_price,
    max_price: p.max_price === "" ? "" : p.max_price,
    limit: p.limit,
    offset: p.offset,
  });

  results.innerHTML = "";
  resultsMeta.textContent = "Loading…";

  try {
    const data = await listServices({
      q: p.q || undefined,
      type: p.type || undefined,
      location: p.location || undefined,
      provider_id: p.provider_id || undefined,
      min_price: p.min_price === "" ? undefined : p.min_price,
      max_price: p.max_price === "" ? undefined : p.max_price,
      limit: p.limit,
      offset: p.offset,
    });

    const items = Array.isArray(data) ? data : data.items || [];
    renderList(items);

    const page = Math.floor((p.offset || 0) / p.limit) + 1;
    pageMeta.textContent = `Page ${page}`;
    resultsMeta.textContent = `${items.length} services`;

    prevBtn.disabled = p.offset <= 0;
    nextBtn.disabled = items.length < p.limit; // heuristic
  } catch (e) {
    resultsMeta.textContent = "Failed to load services";
    toast("error", "Could not load services", e.message || "Try again.");
  }
}

function renderList(items) {
  if (!items.length) {
    results.innerHTML = `
      <div class="card" style="box-shadow:none;">
        <div class="card-body">
          <h3>No services found</h3>
          <p>Try adjusting filters or reset them.</p>
        </div>
      </div>
    `;
    return;
  }

  results.innerHTML = items
    .map((s) => {
      // Be resilient to backend field casing.
      const id = s.id ?? s.ID;
      const name = escapeHtml(s.name ?? s.Name ?? "Untitled service");
      const type = escapeHtml(s.type ?? s.Type ?? "—");
      const location = escapeHtml(s.location ?? s.Location ?? "—");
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
            <a class="btn btn-primary btn-sm" href="/service.html?id=${encodeURIComponent(id)}">View details</a>
          </div>

          <div class="hr"></div>
          <p>${desc || "No description provided."}</p>
        </div>
      </article>
    `;
    })
    .join("");
}

function escapeHtml(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

/* Events */
form.addEventListener("submit", (e) => {
  e.preventDefault();
  setQueryParams({ offset: 0 });
  fetchAndRender();
});

resetBtn.addEventListener("click", () => {
  const p = readQueryParams();
  // Keep mine=1 semantics if present.
  const keepMine = p.mine === "1" ? { mine: "1" } : {};

  setQueryParams({
    ...keepMine,
    q: "",
    type: "",
    location: "",
    provider_id: keepMine.mine && me?.role === "provider" ? String(me.id) : "",
    min_price: "",
    max_price: "",
    offset: 0,
    limit: limitEl.value || 20,
  });
  loadFormFromUrl();
  fetchAndRender();
});

queryEl.addEventListener("input", () => {
  clearTimeout(debounceTimer);
  debounceTimer = setTimeout(() => {
    setQueryParams({ offset: 0 });
    fetchAndRender();
  }, 350);
});

prevBtn.addEventListener("click", () => {
  const p = currentParams();
  const nextOffset = Math.max(0, p.offset - p.limit);
  setQueryParams({ offset: nextOffset });
  fetchAndRender();
});

nextBtn.addEventListener("click", () => {
  const p = currentParams();
  setQueryParams({ offset: p.offset + p.limit });
  fetchAndRender();
});

/* Init */
normalizeUrlState();
loadFormFromUrl();
fetchAndRender();
