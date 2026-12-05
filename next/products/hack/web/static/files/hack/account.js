document.addEventListener("click", async (event) => {
  if (!event.target.closest("[data-sign-out]")) return;
  const response = await fetch("/v1/auth/signout", { method: "POST", headers: { "X-SH-CSRF": "1" } });
  if (response.ok) location.reload();
});
window.addEventListener("pageshow", (event) => { if (event.persisted) location.reload(); });
