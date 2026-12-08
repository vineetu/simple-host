// Who is looking at a public page. It sets data-account="in" or "out" on
// <html>; the page's own markup says what each sees (data-when="signed-in" or
// "signed-out", shown by the style sheet), and a link marked data-sign-out
// signs the person out.
(function () {
  var root = document.documentElement;
  // Same-visit attribution travels only in links to pages on this origin.
  var arrival = new URLSearchParams(location.search);
  function carry(href) {
    var dest;
    try {
      dest = new URL(href, location.href);
    } catch {
      return href;
    }
    if (dest.origin !== location.origin || href[0] === "#") return href;
    ["utm_source", "utm_campaign"].forEach(function (key) {
      if (arrival.has(key) && !dest.searchParams.has(key)) dest.searchParams.set(key, arrival.get(key));
    });
    return dest.pathname + dest.search + dest.hash;
  }
  if (arrival.has("utm_source") || arrival.has("utm_campaign")) {
    document.querySelectorAll("a[href]").forEach(function (a) {
      a.setAttribute("href", carry(a.getAttribute("href")));
    });
  }
  fetch("/v1/me", { credentials: "same-origin" })
    .then(function (r) { root.dataset.account = r.ok ? "in" : "out"; })
    .catch(function () { root.dataset.account = "out"; });
  document.addEventListener("click", function (e) {
    var a = e.target.closest && e.target.closest("a");
    if (!a || !a.hasAttribute("data-sign-out")) return;
    e.preventDefault();
    fetch("/v1/auth/signout", { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SH-CSRF": "1" }, body: "{}" })
      .then(function (r) { if (r.ok) location.assign("/"); });
  });
})();
