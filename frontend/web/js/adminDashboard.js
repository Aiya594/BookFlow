import { initHeader } from "./me.js";
import { adminDeleteUser, adminListUsers } from "./api.js";
import { qs, toast } from "./ui.js";

const me = await initHeader();

if (!me) {
  location.href = `/auth.html?returnTo=${encodeURIComponent("admin-dashboard.html")}`;
  throw new Error("redirecting to auth");
}
if (me.role !== "admin") {
  toast("error", "Access denied", "This page is for admins only.");
  location.href = "services.html";
  throw new Error("redirecting to services");
}

const listEl = qs("#list");
const metaEl = qs("#meta");
const pageMetaEl = qs("#pageMeta");

const searchForm = qs("#searchForm");
const searchInp = qs("#search");
const limitSel = qs("#limit");
const resetBtn = qs("#resetBtn");
const prevBtn = qs("#prevBtn");
const nextBtn = qs("#nextBtn");

let search = "";
let limit = 50;
let offset = 0;
let lastPageSize = 0;

function setPagerState() {
  prevBtn.disabled = offset <= 0;
  nextBtn.disabled = lastPageSize < limit;
  pageMetaEl.textContent = `Offset: ${offset} • Showing: ${lastPageSize}`;
}

function render(items) {
  if (!items.length) {
    listEl.innerHTML = `<p class="muted">No users found.</p>`;
    return;
  }

  listEl.innerHTML = `
    <div class="service-list">
      ${items
        .map((u) => {
          const id = u.id ?? u.ID ?? u.user_id ?? u.userId;
          const role = u.role ?? "-";
          const badge = role === "admin" ? "badge" : "badge";
          const verified = u.email_verified ? "Verified" : "Not verified";
          return `
            <div class="card" style="box-shadow:none;">
              <div class="card-body">
                <div class="row" style="align-items:flex-start; gap:12px;">
                  <div style="min-width:0;">
                    <h3 style="margin:0;">${escapeHtml(u.name || "(no name)")}</h3>
                    <p class="muted" style="margin:6px 0 0; word-break:break-word;">
                      ${escapeHtml(u.email || "-")}
                    </p>
                    <p class="hint" style="margin:6px 0 0;">
                      ID: ${id} • Role: ${escapeHtml(role)} • ${verified}
                    </p>
                  </div>
                  <div style="display:flex; flex-direction:column; align-items:flex-end; gap:10px;">
                    <span class="${badge}">${escapeHtml(role)}</span>
                    <button class="btn btn-danger btn-sm" data-del="${encodeURIComponent(
                      String(id),
                    )}" ${role === "admin" ? "disabled" : ""}>
                      Delete
                    </button>
                  </div>
                </div>
              </div>
            </div>
          `;
        })
        .join("")}
    </div>
  `;

  listEl.querySelectorAll("button[data-del]").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const id = decodeURIComponent(btn.getAttribute("data-del") || "");
      if (!id) return;

      const ok = confirm(
        "Are you sure you want to delete this user? This action cannot be undone.",
      );
      if (!ok) return;

      const prev = btn.textContent;
      btn.disabled = true;
      btn.textContent = "Deleting…";
      try {
        await adminDeleteUser(id);
        toast("success", "Deleted", "User has been deleted.");
        await load();
      } catch (err) {
        toast("error", "Delete failed", err?.message || "Try again.");
      } finally {
        btn.textContent = prev;
        btn.disabled = false;
      }
    });
  });
}

async function load() {
  listEl.innerHTML = "Loading…";
  metaEl.textContent = "";

  try {
    const data = await adminListUsers({ search, limit, offset });
    const items = Array.isArray(data) ? data : data.items || [];
    lastPageSize = items.length;

    metaEl.textContent = `Limit: ${limit} • Search: ${search ? `"${search}"` : "-"}`;
    render(items);
    setPagerState();
  } catch (err) {
    toast("error", "Failed to load users", err?.message || "Try again.");
    listEl.innerHTML = `<p class="muted">Could not load users.</p>`;
    lastPageSize = 0;
    setPagerState();
  }
}

searchForm?.addEventListener("submit", (e) => {
  e.preventDefault();
  search = String(searchInp?.value || "").trim();
  limit = Number(limitSel?.value || 50) || 50;
  offset = 0;
  void load();
});

resetBtn?.addEventListener("click", () => {
  if (searchInp) searchInp.value = "";
  if (limitSel) limitSel.value = "50";
  search = "";
  limit = 50;
  offset = 0;
  void load();
});

prevBtn?.addEventListener("click", () => {
  offset = Math.max(0, offset - limit);
  void load();
});

nextBtn?.addEventListener("click", () => {
  offset = offset + limit;
  void load();
});

function escapeHtml(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

await load();
