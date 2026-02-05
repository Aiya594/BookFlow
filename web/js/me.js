import { getMe, logout } from "./api.js";
import { qs, setText, toast } from "./ui.js";

export async function initHeader() {
  const userEl = qs("[data-user]");
  const authLinks = qs("[data-auth-links]");
  const authedLinks = qs("[data-authed-links]");
  const logoutBtn = qs("[data-logout]");

  let me = null;
  try {
    me = await getMe();
  } catch {
    // not logged in or session expired; header shows public
  }

  if (!me) {
    authLinks?.classList.remove("hidden");
    authedLinks?.classList.add("hidden");
    setText(userEl, "Guest");
    return null;
  }

  authLinks?.classList.add("hidden");
  authedLinks?.classList.remove("hidden");

  const display = `${me.name || "User"} • ${me.role || "-"}`;
  setText(userEl, display);

  // role-based nav
  const clientOnly = document.querySelectorAll("[data-role='client']");
  const providerOnly = document.querySelectorAll("[data-role='provider']");
  clientOnly.forEach((el) =>
    el.classList.toggle("hidden", me.role !== "client"),
  );
  providerOnly.forEach((el) =>
    el.classList.toggle("hidden", me.role !== "provider"),
  );

  if (logoutBtn) {
    logoutBtn.onclick = async () => {
      try {
        await logout();
        toast("success", "Signed out", "You have been logged out.");
        location.href = "services.html";
      } catch (e) {
        toast("error", "Logout failed", e.message || "Please try again.");
      }
    };
  }

  return me;
}
