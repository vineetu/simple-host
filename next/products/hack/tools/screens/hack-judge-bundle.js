// Adapted from the legacy judge bundle for the current Simple Hack API and lifecycle.
// Entry: products/hack/mcp/apps/entry/judge.js, bundling products/hack/mcp/apps/legacy/{ui.js,screens/_judge-util.js,screens/public-judge.js,screens/judge-queue.js,screens/judge-scoring.js,screens/judge-rubric.js} with products/hack/mcp/apps/frame/{judge-nav.js,tour.js,platform.js} swapped in for nav.js/tour.js/platform.js.
(() => {
  var __defProp = Object.defineProperty;
  var __export = (target, all) => {
    for (var name in all)
      __defProp(target, name, { get: all[name], enumerable: true });
  };

  // products/hack/mcp/apps/legacy/ui.js
  var ui_exports = {};
  __export(ui_exports, {
    AGE_RANGE_LABELS: () => AGE_RANGE_LABELS,
    AI_SUGGESTIONS: () => AI_SUGGESTIONS,
    ERROR_MESSAGES: () => ERROR_MESSAGES,
    GENDER_LABELS: () => GENDER_LABELS,
    MATURITY: () => MATURITY,
    TOOL_SUGGESTIONS: () => TOOL_SUGGESTIONS,
    clearFormRegistrations: () => clearFormRegistrations,
    confirm: () => askConfirm,
    confirmDiscardForLeave: () => confirmDiscardForLeave,
    confirmFormLeave: () => confirmFormLeave,
    confirmTyped: () => confirmTyped,
    copyButton: () => copyButton,
    countdown: () => countdown,
    countryName: () => countryName,
    dateOnly: () => dateOnly,
    dateTime: () => dateTime,
    dialog: () => dialog,
    el: () => el,
    entryCard: () => entryCard,
    errText: () => errText,
    esc: () => esc,
    eventBoundaryDate: () => eventBoundaryDate,
    eventBoundaryInput: () => eventBoundaryInput,
    eventBoundaryValue: () => eventBoundaryValue,
    fetchBinary: () => fetchBinary,
    hostLabel: () => hostLabel,
    initials: () => initials,
    isLocalMidnight: () => isLocalMidnight,
    live: () => live,
    localInputValue: () => localInputValue,
    markInk: () => markInk,
    nextDeadline: () => nextDeadline,
    nextLocalMidnight: () => nextLocalMidnight,
    notePath: () => notePath,
    possessive: () => possessive,
    roleLabel: () => roleLabel,
    safeHref: () => safeHref,
    saved: () => saved,
    showImage: () => showImage,
    stageLabel: () => stageLabel,
    stages: () => stages,
    toast: () => toast,
    trackForm: () => trackForm,
    writeLockReason: () => writeLockReason,
    zoneAbbr: () => zoneAbbr
  });
  var esc = (value) => String(value ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
  var stages = { draft: "Not open yet", open: "Sign-up open", building: "Building", closed: "Entries closed", judging: "Judging", results: "Results", archived: "Ended", ended: "Ended" };
  var stageLabel = (stage) => stages[stage] || stage || "";
  var roleLabel = (role) => ({ organiser: "Organiser", participant: "Participant", judge: "Judge" })[role] || "";
  var initials = (name) => String(name || "").split(/\s+/).filter((w) => /[\p{L}\p{N}]/u.test(w)).slice(0, 2).map((w) => w.match(/[\p{L}\p{N}]/u)[0]).join("").toUpperCase();
  function yearInZone(d, zone) {
    if (!zone || !zoneKnown(zone)) return d.getFullYear();
    try {
      return Number(new Intl.DateTimeFormat("en-US", { timeZone: zone, year: "numeric" }).format(d));
    } catch {
      return d.getFullYear();
    }
  }
  function dateTime(value, event, options = {}) {
    if (!value || Number.isNaN(new Date(value).getTime())) return "";
    const d = new Date(value);
    const zone = typeof event === "string" ? event : event?.time_zone;
    const sameYear = yearInZone(d, zone) === yearInZone(/* @__PURE__ */ new Date(), zone);
    const valueIsDateOnly = typeof value === "string" && /^\d{4}-\d{2}-\d{2}$/.test(value);
    const dateOnlyWanted = valueIsDateOnly || options.dateOnly === true || "timeStyle" in options && options.timeStyle === void 0;
    const o = {
      weekday: "short",
      day: "numeric",
      month: "short",
      ...sameYear ? {} : { year: "numeric" },
      ...dateOnlyWanted ? {} : { hour: "numeric", minute: "2-digit", hourCycle: "h12" },
      ...valueIsDateOnly ? { timeZone: "UTC" } : zone ? { timeZone: zone } : {}
    };
    const base = new Intl.DateTimeFormat("en-GB", o).format(d).replace(/^(\S+),\s/, "$1 ");
    if (!options.zone || valueIsDateOnly) return base;
    const label = zoneAbbr(zone, d);
    return label ? base + " " + label : base;
  }
  function dateOnly(value, event) {
    return dateTime(value, event, { dateOnly: true });
  }
  function eventBoundaryInput(value, event) {
    const local = localInputValue(value, event);
    return { date: local.slice(0, 10), time: isLocalMidnight(value, event) ? "" : local.slice(11) };
  }
  function eventBoundaryValue(date, time) {
    return date ? date + "T" + (time || "00:00") : "";
  }
  function eventBoundaryDate(value, event) {
    return dateTime(value, event, { dateOnly: isLocalMidnight(value, event) });
  }
  function isLocalMidnight(value, event) {
    const p = zonedParts(value, typeof event === "string" ? event : event?.time_zone);
    return !!p && p.h === "00" && p.min === "00" && p.s === "00";
  }
  function nextLocalMidnight(value, event) {
    const zone = typeof event === "string" ? event : event?.time_zone;
    const p = zonedParts(value, zone);
    if (!p) return null;
    const z = zoneKnown(zone) ? zone || "UTC" : "UTC";
    const tomorrow = new Date(Date.UTC(Number(p.y), Number(p.m) - 1, Number(p.d) + 1));
    const guess = Date.UTC(tomorrow.getUTCFullYear(), tomorrow.getUTCMonth(), tomorrow.getUTCDate(), 0, 0, 0);
    const offset1 = offsetMinutes(z, new Date(guess));
    if (offset1 == null) return guess;
    let instant = guess - offset1 * 6e4;
    const offset2 = offsetMinutes(z, new Date(instant));
    if (offset2 != null && offset2 !== offset1) instant = guess - offset2 * 6e4;
    return instant;
  }
  var DEADLINES_BY_STAGE = {
    draft: ["Starts", "Entries close", "Ends"],
    open: ["Starts", "Entries close", "Ends"],
    building: ["Entries close", "Ends"],
    closed: ["Ends"],
    judging: ["Judging closes"]
  };
  function nextDeadline(event) {
    const now = Date.now();
    const wanted = DEADLINES_BY_STAGE[event?.stage] || [];
    return [["Starts", event?.starts_at], ["Entries close", event?.submission_deadline], ["Ends", event?.ends_at], ["Judging closes", event?.judging_ends_at]].filter(([label, value]) => wanted.includes(label) && value && !Number.isNaN(new Date(value).getTime())).map(([label, value]) => {
      const dateOnly2 = label !== "Entries close" && isLocalMidnight(value, event);
      const endOfDay = label === "Ends" && dateOnly2 ? nextLocalMidnight(value, event) : null;
      const until = endOfDay ?? new Date(value).getTime();
      return [label, value, dateOnly2, until];
    }).filter((r) => r[3] > now).sort((a, b) => a[3] - b[3]).map((r) => r.slice(0, 3))[0];
  }
  var TOAST_ROW = ".r, .row-flex, .field, .setting, .card, .sticky-foot, .ph, .acts";
  function placeToast(note, near) {
    const main = document.querySelector("main");
    const pageLevel = !near || near === main || near === document.body || main != null && typeof near.contains === "function" && near.contains(main);
    const row = !pageLevel && near.parentNode ? near.closest(TOAST_ROW) || near : null;
    if (row && !row.parentElement?.matches(".subnav-split")) {
      const existing = row.matches(".sticky-foot") ? row.previousElementSibling : row.nextElementSibling;
      if (existing && existing.matches("[data-toast]")) existing.remove();
      row.insertAdjacentElement(row.matches(".sticky-foot") ? "beforebegin" : "afterend", note);
      note.scrollIntoView({ block: "nearest" });
      return;
    }
    const host = near && near.nodeType === 1 && near.matches("main") ? near : main || document.getElementById("app");
    host.querySelectorAll("[data-toast]").forEach((n) => n.remove());
    const ph = host.querySelector(".ph");
    if (ph) ph.insertAdjacentElement("afterend", note);
    else host.insertBefore(note, host.firstChild);
    note.scrollIntoView({ block: "nearest" });
  }
  function toast(text, near, bad = false) {
    if (!text) return;
    const note = document.createElement("p");
    note.className = "note toast " + (bad ? "bad" : "ok");
    note.setAttribute("data-toast", "");
    note.setAttribute("role", bad ? "alert" : "status");
    const span = document.createElement("span");
    span.textContent = text;
    note.append(span);
    if (bad) {
      const dismiss = document.createElement("button");
      dismiss.type = "button";
      dismiss.className = "btn quiet sm";
      dismiss.textContent = "Dismiss";
      dismiss.setAttribute("aria-label", "Dismiss");
      dismiss.addEventListener("click", () => note.remove());
      note.append(dismiss);
    }
    placeToast(note, near);
    let gone = false;
    const keep = () => {
      if (!gone && !note.isConnected) placeToast(note, null);
    };
    setTimeout(keep, 0);
    setTimeout(keep, 400);
    setTimeout(keep, 1200);
    if (!bad) setTimeout(() => {
      gone = true;
      note.remove();
    }, 6e3);
    else note.querySelector("button")?.addEventListener("click", () => {
      gone = true;
    });
  }
  var saved = (near) => toast("Saved", near);
  function live(main) {
    return (msg, kind, near) => {
      if (msg) toast(msg, near || main, kind === "err" || kind === true);
    };
  }
  var ERROR_MESSAGES = {
    coc_required: "Please agree to the code of conduct.",
    invalid_display_name: "Enter your name on one line, without special formatting.",
    already_member: "You are already in this event.",
    admin_cannot_join: "The platform admin cannot join an event.",
    judging_closed: "Judging is closed for this event.",
    event_taken_down: "This event has been taken down.",
    invalid_code: "This link does not work any more.",
    event_closed: "This event has ended.",
    scores_locked: "Judging is locked.",
    scoring_not_open: "Scoring opens when judging starts.",
    judging_setup_locked: "Judging has started. Move the event back to Entries closed to change this.",
    team_not_found: "That team was not found.",
    judge_not_found: "That judge was not found.",
    conflict_not_found: "That conflict wasn't found. It may already be gone.",
    criterion_not_found: "That criterion is not in the event\u2019s current rubric.",
    invalid_request: "Something in that request wasn't right. Reload and try again.",
    rate_limited: "Too many changes at once. Wait a moment and try again.",
    team_finding_off: "Team finding is off.",
    team_action_unavailable: "This team action is not available.",
    invalid_looking_for: "Keep the looking-for note to one line, up to 120 characters.",
    invalid_intro: "Keep your intro to one line, up to 120 characters.",
    invalid_title: "The title must be one line, up to 80 characters.",
    invalid_tagline: "The tagline must be one line, up to 160 characters.",
    invalid_description: "The description is too long or has characters we can't keep.",
    invalid_team_name: "Give the team a name of up to 80 characters, on one line.",
    invalid_track: "Choose a listed track.",
    already_in_team: "You are already on a team.",
    team_full: "That team is full.",
    team_name_taken: "There is already a team with that name.",
    teams_locked: "Teams are fixed now.",
    invalid_url: "Enter a full link starting with https://",
    no_team: "Join or start a team first.",
    submissions_closed: "Entries are closed for your team. Ask the organiser if you need more time.",
    team_sites_not_ready: "Your team's address is still being set up. Try again in a few minutes.",
    image_too_large: "The screenshot must be 2 MB or smaller.",
    unsupported_image: "The screenshot must be a PNG, JPEG or WebP image.",
    team_site_taken_down: "The organiser has taken your team's site down.",
    deleted: "That no longer exists.",
    not_found: "That no longer exists.",
    invalid_events: "Choose at least one notification event.",
    too_many_notifications: "This site already has as many notifications as it can hold.",
    notification_access_ended: "Notifications for this site are no longer available.",
    notifications_not_enabled: "Notifications are unavailable on this server.",
    joining_closed: "Sign-up has closed for this event.",
    // Cosmetic #1 (retest 3): the event address check (GET /names/{slug} and
    // POST /events) wrote its own lowercase, comma-run sentences straight
    // into the help text -- friendly, capitalised copy for Create event's
    // address field.
    invalid_name: "Use 3 to 39 lowercase letters, numbers or hyphens. It can't start or end with a hyphen.",
    name_reserved: "That name is reserved.",
    name_taken: "That name is already in use.",
    name_check_unavailable: "Could not check whether this name is free. Try again.",
    answer_required: "Answer every required question.",
    invalid_answers: "Something in that request wasn't right. Reload and try again.",
    // Teams redesign (2026-10-31): admins, locking, the team link.
    team_admin_only: "Only the team's admins can do that.",
    team_locked: "This team isn't taking new people.",
    last_team_admin: "Make someone else admin first.",
    team_kept: "This team can't take new members.",
    team_link_not_found: "That link or code doesn't match a team in this event."
  };
  function errText(r, { codes, fallback } = {}) {
    const code = r && r.data && r.data.code;
    if (codes && code && codes[code]) return codes[code];
    if (r && r.status >= 500) return "Something went wrong. Try again.";
    if (r && r.data && typeof r.data.error === "string" && r.data.error) return r.data.error;
    return fallback || "Something went wrong.";
  }
  function writeLockReason(ev, adminView, opts = {}) {
    if (adminView) return "You are viewing as a platform admin. Nothing on this page can be changed.";
    if (ev && ev.taken_down) return "This event has been taken down. Nothing on this page can be changed.";
    if (ev && ev.stage === "archived") return opts.settings ? "This event has ended. Settings can't change any more." : "This event has ended. Nothing on this page changes any more.";
    return "";
  }
  function el(tag, attrs = {}) {
    const node = document.createElement(tag);
    for (const [key, value] of Object.entries(attrs)) {
      if (key === "text") node.textContent = value;
      else node.setAttribute(key, value);
    }
    return node;
  }
  function zoneKnown(tz) {
    try {
      new Intl.DateTimeFormat("en-US", { timeZone: tz || "UTC" }).format(0);
      return true;
    } catch {
      return false;
    }
  }
  var ZONE_ABBR = {
    "Asia/Jakarta": "WIB",
    "Asia/Pontianak": "WIB",
    "Asia/Makassar": "WITA",
    "Asia/Jayapura": "WIT",
    "Asia/Tokyo": "JST",
    "Asia/Seoul": "KST",
    "Asia/Singapore": "SGT",
    "Asia/Kolkata": "IST",
    "Asia/Calcutta": "IST"
  };
  var AU_ZONES = {
    "Australia/Sydney": ["AEST", "AEDT"],
    "Australia/Melbourne": ["AEST", "AEDT"],
    "Australia/Hobart": ["AEST", "AEDT"],
    "Australia/Canberra": ["AEST", "AEDT"],
    "Australia/Brisbane": ["AEST"],
    "Australia/Adelaide": ["ACST", "ACDT"],
    "Australia/Darwin": ["ACST"],
    "Australia/Perth": ["AWST"]
  };
  var CET_ZONES = ["Europe/Paris", "Europe/Berlin", "Europe/Madrid", "Europe/Rome", "Europe/Amsterdam", "Europe/Brussels", "Europe/Vienna", "Europe/Prague", "Europe/Warsaw", "Europe/Zurich", "Europe/Stockholm", "Europe/Copenhagen", "Europe/Budapest", "Europe/Luxembourg"];
  function offsetMinutes(zone, date) {
    try {
      const parts = new Intl.DateTimeFormat("en-US", { timeZone: zone, timeZoneName: "shortOffset" }).formatToParts(date);
      const raw = (parts.find((p) => p.type === "timeZoneName") || {}).value || "";
      const m = raw.match(/GMT([+-]\d{1,2})(?::?(\d{2}))?/);
      if (!m) return null;
      const sign = m[1].startsWith("-") ? -1 : 1;
      return sign * (Math.abs(Number(m[1])) * 60 + Number(m[2] || 0));
    } catch {
      return null;
    }
  }
  function gmtOffsetLabel(zone, date) {
    const mins = offsetMinutes(zone, date);
    if (mins == null) return "";
    if (mins === 0) return "GMT";
    const sign = mins < 0 ? "-" : "+";
    const abs = Math.abs(mins);
    const h = Math.floor(abs / 60), m = abs % 60;
    return "GMT" + sign + h + (m ? ":" + String(m).padStart(2, "0") : "");
  }
  function inDaylight(zone, date) {
    const jan = offsetMinutes(zone, new Date(date.getFullYear(), 0, 1, 12));
    const cur = offsetMinutes(zone, date);
    return jan != null && cur != null && cur !== jan;
  }
  function zoneAbbr(zone, date = /* @__PURE__ */ new Date()) {
    zone = zone || Intl.DateTimeFormat().resolvedOptions().timeZone;
    if (!zoneKnown(zone)) return "";
    let raw = "";
    try {
      const parts = new Intl.DateTimeFormat("en-US", { timeZone: zone, timeZoneName: "short" }).formatToParts(date);
      raw = ((parts.find((p) => p.type === "timeZoneName") || {}).value || "").trim();
      if (raw && !/^(GMT|UTC)?[+-]\d/.test(raw)) return raw;
    } catch {
    }
    if (ZONE_ABBR[zone]) return ZONE_ABBR[zone];
    if (zone === "Europe/London" || zone === "Europe/Dublin") return inDaylight(zone, date) ? zone === "Europe/Dublin" ? "IST" : "BST" : "GMT";
    if (CET_ZONES.includes(zone)) return inDaylight(zone, date) ? "CEST" : "CET";
    if (AU_ZONES[zone]) {
      const [std, dst] = AU_ZONES[zone];
      if (!dst) return std;
      const jan = offsetMinutes(zone, new Date(date.getFullYear(), 0, 1, 12));
      const jul = offsetMinutes(zone, new Date(date.getFullYear(), 6, 1, 12));
      const cur = offsetMinutes(zone, date);
      return jan != null && jul != null && cur != null && cur > Math.min(jan, jul) ? dst : std;
    }
    return gmtOffsetLabel(zone, date) || raw;
  }
  var AGE_RANGE_LABELS = { under_18: "Under 18", "18_24": "18-24", "25_34": "25-34", "35_plus": "35+" };
  var GENDER_LABELS = { woman: "Woman or girl", man: "Man or boy", non_binary: "Non-binary", another: "Another gender", prefer_not_to_say: "Prefer not to say" };
  function countryName(code) {
    if (!code) return "";
    try {
      return new Intl.DisplayNames([navigator.language], { type: "region" }).of(code) || code;
    } catch {
      try {
        return new Intl.DisplayNames(["en"], { type: "region" }).of(code) || code;
      } catch {
        return code;
      }
    }
  }
  function possessive(name) {
    const s = String(name || "");
    if (!s) return "";
    return s + (/s$/i.test(s) ? "\u2019" : "\u2019s");
  }
  function zonedParts(iso, tz) {
    const d = new Date(iso);
    if (!iso || Number.isNaN(d.getTime())) return null;
    const zone = zoneKnown(tz) ? tz || "UTC" : "UTC";
    const o = {};
    try {
      new Intl.DateTimeFormat("en-US", { timeZone: zone, year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", second: "2-digit", hourCycle: "h23" }).formatToParts(d).forEach((p) => {
        o[p.type] = p.value;
      });
    } catch {
      return null;
    }
    if (!o.year || !o.month || !o.day || !o.hour || !o.minute) return null;
    return { y: o.year, m: o.month, d: o.day, h: o.hour === "24" ? "00" : o.hour, min: o.minute, s: o.second || "00" };
  }
  function localInputValue(iso, eventOrZone, { dateOnly: dateOnly2 = false } = {}) {
    const zone = typeof eventOrZone === "string" ? eventOrZone : eventOrZone?.time_zone;
    const p = zonedParts(iso, zone);
    if (!p) return "";
    return dateOnly2 ? `${p.y}-${p.m}-${p.d}` : `${p.y}-${p.m}-${p.d}T${p.h}:${p.min}`;
  }
  async function fetchBinary(ctx, path) {
    const headers = {};
    const key = ctx.api.apiKey();
    if (key) headers["X-API-Key"] = key;
    let res;
    try {
      res = await fetch(path, { headers });
    } catch {
      return { ok: false, status: 0 };
    }
    if (res.status === 401) {
      await ctx.refresh();
      return { ok: false, status: 401, signedOut: true };
    }
    if (!res.ok) {
      let data = {};
      try {
        data = await res.json();
      } catch {
      }
      return { ok: false, status: res.status, data };
    }
    const blob = await res.blob();
    const dataURL = await new Promise((resolve2) => {
      const reader = new FileReader();
      reader.onload = () => resolve2(typeof reader.result === "string" ? reader.result : "");
      reader.onerror = () => resolve2("");
      reader.readAsDataURL(blob);
    });
    return { ok: true, status: res.status, blob, dataURL };
  }
  async function showImage(ctx, img, path) {
    const r = await fetchBinary(ctx, path);
    if (r.signedOut || !r.ok || !r.dataURL) {
      img.hidden = true;
      return;
    }
    img.src = r.dataURL;
    img.hidden = false;
  }
  function markInk(color) {
    const n = parseInt(color.slice(1), 16);
    const f = (v) => {
      v /= 255;
      return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
    };
    const lum = 0.2126 * f(n >> 16) + 0.7152 * f(n >> 8 & 255) + 0.0722 * f(n & 255);
    return lum > 0.45 ? "#2b2925" : "#fff";
  }
  function safeHref(url) {
    const s = String(url || "").trim();
    return /^https?:\/\//i.test(s) ? s : "";
  }
  function hostLabel(url) {
    const href2 = safeHref(url);
    if (!href2) return "";
    try {
      return new URL(href2).hostname;
    } catch {
      return "";
    }
  }
  function copyButton(text, label = "Copy") {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "btn sm";
    button.textContent = label;
    button.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(text);
        button.textContent = "Copied";
        setTimeout(() => button.textContent = label, 2e3);
      } catch {
        toast("Could not copy. Select the text and copy it.", button, true);
      }
    });
    return button;
  }
  var FOCUSABLE_SEL = "a[href],button,input,select,textarea,[tabindex]";
  function focusablesIn(box) {
    return Array.from(box.querySelectorAll(FOCUSABLE_SEL)).filter((el2) => !el2.disabled && el2.tabIndex !== -1 && !el2.hidden);
  }
  var dialogSequence = 0;
  function dialog({ title: title5, body, buttons, escapeValue = false, focus = 0 }) {
    return new Promise((resolve2) => {
      const previous = document.activeElement;
      const scrim = document.createElement("div");
      scrim.className = "scrim";
      const box = document.createElement("div");
      box.className = "dialog";
      box.setAttribute("role", "dialog");
      box.setAttribute("aria-modal", "true");
      const h2 = document.createElement("h2");
      h2.id = "dialog-title-" + ++dialogSequence;
      h2.textContent = title5;
      box.setAttribute("aria-labelledby", h2.id);
      box.append(h2);
      const nodes = body == null ? [] : Array.isArray(body) ? body : body instanceof Node ? [body] : [Object.assign(document.createElement("p"), { id: h2.id + "-body", textContent: body })];
      if (!Array.isArray(body) && !(body instanceof Node) && body != null) box.setAttribute("aria-describedby", h2.id + "-body");
      box.append(...nodes);
      const acts = document.createElement("div");
      acts.className = "acts";
      const els = buttons.map((b) => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = b.className || "btn";
        btn.textContent = b.label;
        for (const [k, v] of Object.entries(b.attrs || {})) btn.setAttribute(k, v);
        btn.addEventListener("click", () => done(b.value));
        return btn;
      });
      acts.append(...els);
      box.append(acts);
      scrim.append(box);
      function done(value) {
        document.removeEventListener("keydown", keydown, true);
        scrim.remove();
        previous?.focus();
        resolve2(value);
      }
      function primaryButton() {
        return els.find((b) => b.classList.contains("primary")) || els[els.length - 1];
      }
      function keydown(e) {
        if ([...document.querySelectorAll(".scrim")].at(-1) !== scrim) return;
        if (e.key === "Escape") {
          e.preventDefault();
          done(escapeValue);
          return;
        }
        if (e.key === "Tab") {
          const list = focusablesIn(box);
          if (!list.length) return;
          e.preventDefault();
          const index = list.indexOf(document.activeElement);
          const next = index === -1 ? 0 : (index + (e.shiftKey ? list.length - 1 : 1)) % list.length;
          list[next].focus();
          return;
        }
        if (e.key === "Enter" && !e.shiftKey) {
          const t = document.activeElement;
          if (t && t.tagName === "INPUT" && !["checkbox", "radio", "file"].includes(t.type)) {
            e.preventDefault();
            primaryButton()?.click();
          }
        }
      }
      scrim.addEventListener("click", (e) => {
        if (e.target === scrim) done(escapeValue);
      });
      document.addEventListener("keydown", keydown, true);
      document.body.append(scrim);
      if (focus === "first-field") {
        const list = focusablesIn(box);
        const field = list.find((el2) => !acts.contains(el2));
        (field || els[0])?.focus();
      } else {
        els[focus]?.focus();
      }
    });
  }
  function askConfirm({ title: title5, body, confirmLabel = "Continue", cancelLabel = "Cancel", danger = false, focus = "cancel" }) {
    return dialog({
      title: title5,
      body,
      buttons: [
        { label: cancelLabel, value: false, attrs: { "data-cancel": "" } },
        { label: confirmLabel, value: true, className: "btn " + (danger ? "danger" : "primary"), attrs: { "data-confirm": "" } }
      ],
      escapeValue: false,
      focus: focus === "confirm" ? 1 : 0
    });
  }
  function confirmTyped({ title: title5, body, matchText, confirmLabel = "Confirm", cancelLabel = "Cancel", fieldLabel, danger = true }) {
    return new Promise((resolve2) => {
      const previous = document.activeElement;
      const scrim = document.createElement("div");
      scrim.className = "scrim";
      const box = document.createElement("div");
      box.className = "dialog";
      box.setAttribute("role", "dialog");
      box.setAttribute("aria-modal", "true");
      box.setAttribute("aria-labelledby", "ct-h");
      const h2 = document.createElement("h2");
      h2.id = "ct-h";
      h2.textContent = title5;
      box.append(h2);
      const nodes = body == null ? [] : Array.isArray(body) ? body : body instanceof Node ? [body] : [Object.assign(document.createElement("p"), { textContent: body })];
      box.append(...nodes);
      const field = document.createElement("div");
      field.className = "field";
      const inputId = "ct-input";
      const label = document.createElement("label");
      label.htmlFor = inputId;
      label.textContent = fieldLabel || `Type ${matchText} to confirm`;
      const input = document.createElement("input");
      input.className = "input mono";
      input.id = inputId;
      input.type = "text";
      field.append(label, input);
      box.append(field);
      const acts = document.createElement("div");
      acts.className = "acts";
      const cancelBtn = document.createElement("button");
      cancelBtn.type = "button";
      cancelBtn.className = "btn";
      cancelBtn.textContent = cancelLabel;
      const okBtn = document.createElement("button");
      okBtn.type = "button";
      okBtn.className = "btn " + (danger ? "danger" : "primary");
      okBtn.textContent = confirmLabel;
      okBtn.disabled = true;
      acts.append(cancelBtn, okBtn);
      box.append(acts);
      scrim.append(box);
      function done(value) {
        document.removeEventListener("keydown", keydown, true);
        scrim.remove();
        previous?.focus();
        resolve2(value);
      }
      function sync() {
        okBtn.disabled = input.value.trim() !== matchText;
      }
      input.addEventListener("input", sync);
      cancelBtn.addEventListener("click", () => done(false));
      okBtn.addEventListener("click", () => {
        if (!okBtn.disabled) done(true);
      });
      function keydown(e) {
        if (e.key === "Escape") {
          e.preventDefault();
          done(false);
          return;
        }
        if (e.key === "Tab") {
          const list = focusablesIn(box);
          if (!list.length) return;
          e.preventDefault();
          const i = list.indexOf(document.activeElement);
          list[(i + (e.shiftKey ? list.length - 1 : 1) + list.length) % list.length].focus();
        }
      }
      scrim.addEventListener("click", (e) => {
        if (e.target === scrim) done(false);
      });
      document.addEventListener("keydown", keydown, true);
      document.body.append(scrim);
      input.focus();
    });
  }
  var forms = /* @__PURE__ */ new Set();
  var guardBound = false;
  var leavePending = null;
  var replayingLink = false;
  var lastPath = typeof location !== "undefined" ? location.pathname + location.search + location.hash : "";
  function notePath(path) {
    lastPath = path ?? location.pathname + location.search + location.hash;
  }
  function serializeForm(root) {
    return JSON.stringify(Array.from(root.querySelectorAll('input, textarea, select, [role="radio"], [data-dirty-value]')).filter((n) => !n.closest("[data-no-dirty]") && !["button", "submit", "reset", "image"].includes(n.type)).map((n) => [
      n.tagName,
      n.id,
      n.name,
      n.type,
      n.matches("[data-dirty-value]") ? n.dataset.dirtyValue : n.matches('[role="radio"]') ? n.getAttribute("aria-checked") : n.type === "file" ? Array.from(n.files || [], (f) => f.name) : n.type === "checkbox" || n.type === "radio" ? [n.value, n.checked] : n.tagName === "SELECT" ? Array.from(n.selectedOptions, (o) => o.value) : n.value
    ]));
  }
  function trackForm(ctx, root) {
    const registration = { ctx, root, baseline: serializeForm(root) };
    forms.add(registration);
    bindGuardOnce();
    return { snapshot() {
      return serializeForm(root);
    }, reset(snap) {
      registration.baseline = snap ?? serializeForm(root);
    } };
  }
  function currentDirty() {
    for (const f of forms) if (!f.root.isConnected || f.ctx?.alive && !f.ctx.alive()) forms.delete(f);
    return Array.from(forms).some((f) => serializeForm(f.root) !== f.baseline);
  }
  function clearFormRegistrations() {
    forms.clear();
  }
  async function confirmFormLeave() {
    if (replayingLink) return true;
    if (!currentDirty()) return true;
    if (!leavePending) leavePending = dialog({
      title: "Leave without saving?",
      buttons: [
        { label: "Stay", value: false },
        { label: "Leave", value: true, className: "btn danger primary" }
      ],
      escapeValue: false,
      focus: 0
    }).finally(() => {
      leavePending = null;
    });
    return leavePending;
  }
  function bindGuardOnce() {
    if (guardBound) return;
    guardBound = true;
    document.addEventListener("click", onGuardClick, true);
    window.addEventListener("beforeunload", (e) => {
      if (currentDirty()) {
        e.preventDefault();
        e.returnValue = "";
      }
    });
  }
  async function onGuardClick(e) {
    if (replayingLink || !currentDirty()) return;
    const a = e.target.closest("a[href]");
    if (!a || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || a.target || a.hasAttribute("download") || a.closest('[aria-disabled="true"], [data-menu], [disabled]')) return;
    const url = new URL(a.href, location.href);
    if (!["http:", "https:"].includes(url.protocol)) return;
    if (url.origin !== location.origin) return;
    if (url.pathname === location.pathname && url.search === location.search && url.hash && !a.hasAttribute("data-signout")) return;
    e.preventDefault();
    e.stopPropagation();
    if (await confirmFormLeave()) {
      if (a.hasAttribute("data-signout")) clearFormRegistrations();
      replayingLink = true;
      try {
        if (a.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, view: window }))) clearFormRegistrations();
      } finally {
        replayingLink = false;
      }
    }
  }
  var AI_SUGGESTIONS = ["Claude", "ChatGPT", "Gemini", "Lovable", "Copilot", "Cursor"];
  var TOOL_SUGGESTIONS = ["Canva", "Google Sheets", "Figma", "Supabase", "Python", "Airtable"];
  var AI_SUGGESTIONS_LOWER = AI_SUGGESTIONS.map((s) => s.toLowerCase());
  var MATURITY = {
    working: { label: "Demo-ready", note: "works end to end", cls: "mat-working" },
    partial: { label: "Partly working", note: "some parts are mocked", cls: "mat-partial" },
    concept: { label: "Concept", note: "designs or a plan, nothing runs yet", cls: "mat-concept" }
  };
  function entryCard(entry, opts = {}) {
    const e = entry || {};
    const art = document.createElement("article");
    art.className = "entry-card" + (opts.compact ? " compact" : "");
    const head = document.createElement("div");
    head.className = "ec-head";
    const t = document.createElement("div");
    t.className = "t";
    const h = document.createElement(opts.compact ? "h3" : "h2");
    h.textContent = e.title || "Untitled";
    t.append(h);
    if (e.team_name) {
      const p = document.createElement("p");
      p.className = "ec-team";
      p.textContent = e.team_name + (e.team_members ? " \xB7 " + e.team_members : "");
      t.append(p);
    }
    head.append(t);
    const pills = document.createElement("div");
    pills.className = "ec-pills";
    if (e.track && e.track.name) pills.append(el("span", { class: "pill stage", text: e.track.name + " track" }));
    if (opts.incomplete) pills.append(el("span", { class: "pill warn", text: "Incomplete" }));
    if (pills.childNodes.length) head.append(pills);
    art.append(head);
    const dl = document.createElement("dl");
    dl.className = "ec-rows";
    function row(label, valueNode, isBlank) {
      dl.append(el("dt", { text: label }));
      const dd = document.createElement("dd");
      if (isBlank) {
        dd.className = "missing";
        dd.textContent = "Not filled in yet";
      } else if (typeof valueNode === "string") dd.textContent = valueNode;
      else dd.append(valueNode);
      dl.append(dd);
    }
    row("Problem", e.problem, !e.problem);
    row("Solution", e.tagline, !e.tagline);
    row("For", e.audience, !e.audience);
    const tools = Array.isArray(e.tools) ? e.tools.filter(Boolean) : [];
    if (tools.length) {
      const ul = document.createElement("ul");
      ul.className = "tags";
      tools.forEach((tool) => {
        const li = document.createElement("li");
        li.className = "tag" + (AI_SUGGESTIONS_LOWER.includes(String(tool).toLowerCase()) ? " ai" : "");
        li.textContent = tool;
        ul.append(li);
      });
      row("Tools & AI", ul, false);
    } else row("Tools & AI", "", true);
    if (e.maturity && MATURITY[e.maturity]) {
      const span = document.createElement("span");
      const m = MATURITY[e.maturity];
      const pill = el("span", { class: "pill " + m.cls, text: m.label });
      const note = el("span", { class: "muted small", text: " " + m.note });
      span.append(pill, note);
      row("Works today", span, false);
    } else row("Works today", "", true);
    art.append(dl);
    return art;
  }
  function countdown(el2, deadline, serverNow, opts = {}) {
    if (!el2) return;
    const target = deadline ? new Date(deadline).getTime() : NaN;
    if (!deadline || Number.isNaN(target)) {
      el2.textContent = "";
      return;
    }
    const skew = serverNow ? new Date(serverNow).getTime() - Date.now() : 0;
    const HOUR = 36e5, DAY = 864e5;
    let timer = null;
    function fmt(ms) {
      if (ms <= 0) return "0 s";
      let s = Math.round(ms / 1e3);
      const d = Math.floor(s / 86400);
      s -= d * 86400;
      const h = Math.floor(s / 3600);
      s -= h * 3600;
      const m = Math.floor(s / 60);
      s -= m * 60;
      if (d >= 2) return d + " days";
      if (d === 1) return "1 d " + h + " h " + m + " m";
      if (h > 0) return h + " h " + m + " m";
      if (m > 0) return m + " m " + String(s).padStart(2, "0") + " s";
      return s + " s";
    }
    function tick() {
      if (!el2.isConnected) {
        if (timer) clearTimeout(timer);
        return;
      }
      const ms = target - (Date.now() + skew);
      const slot = el2.querySelector(".v") || el2;
      slot.textContent = fmt(ms);
      const urgent = !opts.quiet && ms > 0 && ms <= HOUR;
      const soon = !opts.quiet && ms > 0 && !urgent && ms <= DAY;
      el2.classList.toggle("urgent", urgent);
      el2.classList.toggle("soon", soon);
      if (ms <= 0) {
        if (timer) clearTimeout(timer);
        return;
      }
      timer = setTimeout(tick, ms <= HOUR ? 1e3 : 6e4);
    }
    tick();
  }
  async function confirmDiscardForLeave() {
    const target = location.pathname + location.search + location.hash;
    const from = lastPath;
    if (!await confirmFormLeave()) {
      history.pushState({}, "", from);
      return false;
    }
    clearFormRegistrations();
    lastPath = target;
    return true;
  }

  // products/hack/mcp/apps/legacy/screens/public-judge.js
  var public_judge_exports = {};
  __export(public_judge_exports, {
    render: () => render,
    title: () => title
  });

  // products/hack/mcp/apps/legacy/screens/_judge-util.js
  var errText2 = (r, fallback) => errText(r, { codes: ERROR_MESSAGES, fallback });
  var safeHref2 = safeHref;
  function newTabLink(url, label, cls) {
    const href2 = safeHref2(url);
    if (!href2) return "";
    const host = hostLabel(href2);
    const shown = host ? `${label} (${host})` : label;
    return `<a class="${cls || "btn"}" href="${esc(href2)}" target="_blank" rel="noopener noreferrer">${esc(shown)}</a>`;
  }
  function siteHref(row) {
    if (!row) return "";
    if (row.pinned_url) return safeHref2(row.pinned_url);
    if (row.site_exists && row.site_url) return safeHref2(row.site_url);
    return "";
  }
  function scoreTotals(scores, rubric) {
    const max = (rubric || []).reduce((sum, c) => sum + (Number(c.max_points) || 0), 0);
    const points = (scores || []).reduce((sum, s) => sum + (Number(s.points) || 0), 0);
    return { points, max };
  }
  function dateRange(uiArg, info) {
    if (!info || !info.starts_at) return "";
    const shim = { time_zone: info.time_zone };
    const at = (v) => uiArg.dateTime(v, shim, { dateOnly: uiArg.isLocalMidnight(v, shim), zone: true });
    const start = at(info.starts_at);
    const end = info.ends_at ? at(info.ends_at) : "";
    return end ? `${start} \u2013 ${end}` : start;
  }
  function paragraphs(text) {
    return String(text || "").split(/\n{2,}|\r\n\r\n/).map((s) => s.trim()).filter(Boolean);
  }

  // products/hack/mcp/apps/frame/platform.js
  function replaceUrl(url) {
    try {
      history.replaceState({}, "", url);
    } catch (e) {
    }
  }
  function judgeCode() {
    return window.__hackJudgeCode || "";
  }
  function judgeJoined(slug) {
    window.__hackJudgeJoined(slug);
  }
  function onSubmit(form, button, handler) {
    button.addEventListener("click", handler);
  }

  // products/hack/mcp/apps/legacy/screens/public-judge.js
  function title() {
    return "Judge invite";
  }
  async function render(ctx) {
    const { main, api: client, ui, me, events } = ctx;
    const api = client.api;
    const code = judgeCode();
    const signedIn = !!(me && (me.username || me.email));
    main.innerHTML = `<div class="pub"><p class="muted">Loading\u2026</p></div>`;
    const badLink = `<div class="pub"><section class="hero"><h1>This judge link doesn\u2019t work</h1></section><section class="card"><p class="sub">The organiser may have made a new judge link, or this one was copied wrong. Ask the organiser to send it again.</p><div class="row-flex"><a class="btn primary" href="${signedIn ? "/events" : "/"}">${signedIn ? "Go to your events" : "Go to Simple Hack"}</a></div></section></div>`;
    if (!code) {
      main.innerHTML = badLink;
      return;
    }
    let r;
    try {
      r = await api("GET", `/v1/hack/judge/${encodeURIComponent(code)}`);
    } catch (e) {
      if (client.isSignedOut(e)) return;
      main.innerHTML = `<div class="pub"><div class="note bad" role="alert">Cannot reach the server. Try the link again in a moment.</div></div>`;
      return;
    }
    if (r.status === 404 || r.data && r.data.code === "invalid_code") {
      main.innerHTML = badLink;
      return;
    }
    if (!r.ok) {
      main.innerHTML = `<div class="pub"><div class="note bad" role="alert">${ui.esc(errText2(r))}</div></div>`;
      return;
    }
    const info = r.data;
    document.title = `Judge ${info.title || "this event"} \xB7 Simple Hack`;
    const eventHref = ui.esc("/e/" + encodeURIComponent(info.slug));
    if (info.joinable === false) {
      const sentence = info.stage === "draft" ? "This event is not open yet." : info.stage === "archived" ? "This event is over." : "This judge invite isn\u2019t open any more.";
      main.innerHTML = `<div class="pub"><section class="hero"><h1>${ui.esc(sentence.replace(/\.$/, ""))}</h1><p>${ui.esc(info.title || "")}</p></section><p><a class="btn" href="${eventHref}">See the event page</a></p></div>`;
      return;
    }
    if (signedIn && (events || []).some((e) => e.slug === info.slug)) {
      let mine;
      try {
        mine = await client.getEvent(info.slug);
      } catch (e) {
        mine = { ok: false };
      }
      if (mine.ok) {
        main.innerHTML = `<div class="pub"><section class="hero"><h1>You\u2019re already in ${ui.esc(info.title || "this event")}</h1><p>Role: ${ui.esc(mine.data.role || "judge")}</p></section><p><a class="btn primary" href="${eventHref}/judge">Open it</a></p></div>`;
        return;
      }
    }
    const dates = dateRange(ui, info);
    const meta = [info.organiser_name ? info.organiser_name + (info.organisation ? " \xB7 " + info.organisation : "") : "", dates].filter(Boolean).join(" \xB7 ");
    const extraCoc = String(info.coc_text || "").trim();
    const accountName = (typeof info.account_name === "string" ? info.account_name : me && me.display_name || "").trim();
    const hasName = !!accountName;
    const nameHTML = hasName ? `<p class="help">You'll appear as <b>${ui.esc(accountName)}</b>. Change it on <a href="/account">Account</a>.</p>` : `<div class="field"><label for="pj-name">Your name</label><input class="input" id="pj-name" type="text" maxlength="100" required><p class="help">Saved to your account and shown in every event you join.</p></div>`;
    main.innerHTML = `<div class="pub"><section class="hero"><h1>You\u2019re invited to judge</h1><p>${ui.esc(info.title || "")}</p>${meta ? `<p>${ui.esc(meta)}</p>` : ""}${info.tagline ? `<p>${ui.esc(info.tagline)}</p>` : ""}<p><a href="${eventHref}">See the event page</a></p></section><section class="card"><h2>Code of conduct</h2><p>${ui.esc(info.coc_default || "")}</p>${extraCoc ? `<p>${ui.esc(extraCoc)}</p>` : ""}</section>` + (signedIn ? `<section class="card" id="pj-accept"><h2>Accept invitation</h2><form id="pj-form">${nameHTML}<label class="check"><input type="checkbox" id="pj-coc" required><span>I agree to the code of conduct</span></label><p class="help" id="pj-err"></p><div class="form-actions"><button class="btn primary" type="submit" id="pj-submit">Join as judge</button></div></form></section>` : `<div class="card"><p>Read the invitation, then sign in to accept.</p><div class="form-actions"><a class="btn primary lg" href="${ui.esc("/signin?next=" + encodeURIComponent(location.pathname))}">Sign in</a></div></div>`) + `</div>`;
    const form = main.querySelector("#pj-form");
    if (!form) return;
    const trackedForm = ui.trackForm(ctx, form);
    onSubmit(form, main.querySelector("#pj-submit"), async (e) => {
      e.preventDefault();
      const errBox = main.querySelector("#pj-err");
      errBox.textContent = "";
      if (!main.querySelector("#pj-coc").checked) {
        errBox.textContent = "Please agree to the code of conduct.";
        return;
      }
      const nameInput = main.querySelector("#pj-name");
      const name = nameInput ? nameInput.value.trim() : "";
      if (!hasName && !name) {
        errBox.textContent = "Enter your name.";
        if (nameInput) nameInput.focus();
        return;
      }
      const submit = main.querySelector("#pj-submit");
      submit.disabled = true;
      const body = { accept_coc: true, answers: {} };
      if (!hasName) body.display_name = name;
      let jr;
      try {
        jr = await api("POST", `/v1/hack/judge/${encodeURIComponent(code)}`, body);
      } catch (err) {
        if (!client.isSignedOut(err)) errBox.textContent = "Cannot reach the server.";
        submit.disabled = false;
        return;
      }
      if (jr.data && jr.data.code === "already_member") {
        main.querySelector("#pj-accept").outerHTML = `<section class="card"><h2>You\u2019re already in ${ui.esc(info.title || "this event")}</h2><p><a class="btn primary" href="${ui.esc("/e/" + encodeURIComponent(info.slug) + "/judge")}">Open it</a></p></section>`;
        return;
      }
      if (!jr.ok) {
        errBox.textContent = errText2(jr);
        submit.disabled = false;
        return;
      }
      trackedForm.reset();
      if (!hasName && me) me.display_name = name;
      const slug = jr.data && (jr.data.slug || jr.data.event && jr.data.event.slug) || info.slug;
      judgeJoined(slug);
    });
  }

  // products/hack/mcp/apps/legacy/screens/judge-queue.js
  var judge_queue_exports = {};
  __export(judge_queue_exports, {
    render: () => render2,
    title: () => title2
  });

  // products/hack/mcp/apps/legacy/checklist.js
  async function bindAcknowledgement(ctx, { node = ctx.main, id, label, role, after, version, help = "", doneText = "" }) {
    const { ui, api, event } = ctx;
    if (id !== "j.conflicts" && !version) return;
    const base = `/v1/hack/events/${encodeURIComponent(event.event.slug)}/checklist`;
    const r = await api.api("GET", base + (role ? "?role=" + role : ""));
    if (ctx.alive && !ctx.alive()) return;
    if (!r.ok) {
      ui.live(node)(ui.errText(r), "err");
      return;
    }
    const item = r.data.checklist?.items.find((i) => i.id === id);
    if (!item || item.id === id && item.state === "done" && (!version || item.version === version) || !version && !item.version && id !== "j.conflicts") return;
    const displayedVersion = version ?? item.version;
    const button = ui.el("button", { class: "btn", type: "button", text: label });
    button.disabled = !!ui.writeLockReason(event.event, event.admin_view);
    const row = ui.el("div", { class: "ack-row" });
    const note = ui.el("span", { class: "small muted", text: help });
    row.append(note, button);
    node.append(row);
    button.addEventListener("click", async () => {
      button.disabled = true;
      try {
        const result = await api.api("POST", base + "/acknowledgements/" + id, displayedVersion ? { version: displayedVersion } : {});
        if (ctx.alive && !ctx.alive()) return;
        if (!result.ok) {
          ui.live(node)(ui.errText(result), "err", button);
          if (result.data?.code === "stale_checklist_version" && ctx.refresh) await ctx.refresh();
          else button.disabled = false;
          return;
        }
        if (doneText) {
          note.textContent = doneText;
          button.remove();
        } else {
          button.textContent = "Done";
          ui.live(node)("Saved", "ok", button);
        }
        if (after) await after();
      } catch (_) {
        button.disabled = false;
        ui.live(node)("Cannot reach the server.", "err", button);
      }
    });
  }

  // products/hack/mcp/apps/frame/judge-nav.js
  function href(role, slug, section) {
    return "#v=" + section;
  }

  // products/hack/mcp/apps/legacy/screens/judge-queue.js
  function title2() {
    return "My teams";
  }
  async function render2(ctx) {
    const { main, api: client, ui, event: detail } = ctx;
    const api = client.api;
    const ev = detail.event;
    const slug = ev.slug;
    main.innerHTML = `<div class="ph"><div class="t"><h1>My teams</h1><p>Teams you are scoring.</p></div></div><p class="muted">Loading\u2026</p>`;
    let queueRes, confRes, rubricRes;
    try {
      ;
      [queueRes, confRes, rubricRes] = await Promise.all([
        api("GET", `/v1/hack/events/${encodeURIComponent(slug)}/judge/queue`),
        api("GET", `/v1/hack/events/${encodeURIComponent(slug)}/conflicts?mine=1`),
        api("GET", `/v1/hack/events/${encodeURIComponent(slug)}/rubric`)
      ]);
    } catch (e) {
      if (client.isSignedOut(e)) return;
      main.innerHTML += `<div class="note bad" role="alert">Cannot reach the server.</div>`;
      return;
    }
    if (!queueRes.ok || !confRes.ok) {
      main.innerHTML = `<div class="ph"><div class="t"><h1>My teams</h1></div></div><div class="note bad" role="alert">${ui.esc(errText2(queueRes.ok ? confRes : queueRes))}</div><p><a href="${ui.esc(href("judge", slug, "home"))}">Back to Overview</a></p>`;
      return;
    }
    const queue = queueRes.data.queue || [];
    const conflicts = confRes.data.conflicts || [];
    const locked = !!ev.judging_locked_at;
    const resultsOut = !!ev.results_published && !ev.scoring_open;
    if (!ev.scoring_open && !locked && !resultsOut) {
      main.innerHTML = `<div class="ph"><div class="t"><h1>My teams</h1></div></div><section class="locked"><h2>Scoring not open</h2><p>Scoring opens when the organiser starts judging.</p><p><a href="${ui.esc(href("judge", slug, "home"))}">Back to Overview</a></p></section>`;
      return;
    }
    const toScore = queue.filter((r) => !r.done);
    const scored = queue.filter((r) => r.done);
    const rubricMax = (rubricRes.ok ? rubricRes.data.criteria || [] : []).reduce((s, c) => s + (Number(c.max_points) || 0), 0);
    const totals = {};
    await Promise.all(scored.map(async (row) => {
      try {
        const r = await api("GET", `/v1/hack/events/${encodeURIComponent(slug)}/judge/scores/${encodeURIComponent(row.team_id)}`);
        if (r.ok) totals[row.team_id] = scoreTotals(r.data.scores, []);
      } catch (e) {
      }
    }));
    const hadScore = {};
    for (const c of conflicts) hadScore[c.team_id] = !!c.had_score;
    let banner = "";
    if (resultsOut) banner = `<div class="note ok"><p><b>Results are out.</b></p></div>`;
    else if (locked) banner = `<div class="note warn"><p><b>Scoring is locked.</b> Scores can no longer be changed.</p></div>`;
    function scoreLabel(row) {
      const t = totals[row.team_id];
      return t ? `${t.points}/${rubricMax}` : "";
    }
    function subLine(row) {
      const submitted = row.incomplete ? "Not complete at the deadline" : row.submitted_at || row.updated_at ? "Submitted " + ui.dateTime(row.submitted_at || row.updated_at, ev) : "";
      const tagline = String(row.tagline || "").trim();
      const teamName = row.title && row.title !== row.team.name ? row.team.name : "";
      return [teamName, submitted, tagline].filter(Boolean).join(" \xB7 ");
    }
    function rowFor(row, mode2, isFirst) {
      const title5 = row.title || row.team.name || "Entry";
      const sub = subLine(row);
      const openBtn = newTabLink(siteHref(row), "Open site", "btn sm") || newTabLink(row.video && row.video.url, "Watch video", "btn sm");
      const shotBtn = row.has_screenshot ? `<button type="button" class="btn sm" data-shot="${ui.esc(row.team_id)}" data-slug="${ui.esc(row.team.slug)}">View screenshot</button>` : "";
      const shotFrame = row.has_screenshot ? `<div class="site-frame" id="shot-${ui.esc(row.team_id)}" hidden><img alt="Screenshot of ${ui.esc(row.team.name || title5)}" hidden></div>` : "";
      const scoreHref = `/e/${encodeURIComponent(slug)}/judge?s=scoring&team=${encodeURIComponent(row.team_id)}`;
      let action = "";
      if (mode2 === "readonly") {
        action = row.done ? `<span class="pill ok">Your score: ${ui.esc(scoreLabel(row))}</span>` : `<span class="pill">Not scored</span>`;
      } else if (mode2 === "scored") {
        action = `<a class="btn sm" href="${ui.esc(scoreHref)}">Edit your score</a><span class="pill ok">Scored ${ui.esc(scoreLabel(row))}</span>`;
      } else {
        action = `<a class="btn sm${isFirst ? " primary" : ""}" href="${ui.esc(scoreHref)}">Score this team</a>`;
      }
      const flag = row.incomplete ? '<span class="pill warn">Incomplete</span>' : "";
      const mat = ui.MATURITY[row.maturity];
      const pills = (row.track && row.track.name ? `<span class="pill stage">${ui.esc(row.track.name)} track</span>` : "") + (mat ? `<span class="pill ${ui.esc(mat.cls)}">${ui.esc(mat.label)}</span>` : "");
      return `<div class="r"><span class="main"><b>${ui.esc(title5)}</b>${sub ? `<span>${ui.esc(sub)}</span>` : ""}</span><span class="r-end">${pills}${flag}${openBtn}${shotBtn}${action}</span></div>${shotFrame}`;
    }
    function emptyToScore() {
      if (scored.length) return "Nothing left \u2014 you\u2019ve scored everyone assigned to you.";
      if (queueRes.data.candidates?.length > 0 && !queue.length) return "Nothing to score \u2014 you know someone on every team on your list.";
      if (queueRes.data.assignment_mode && queueRes.data.assignment_mode !== "open") return "Nothing to score yet. No team with an entry is on your list.";
      return "Nothing to score yet. No team has an entry to judge.";
    }
    const mode = resultsOut || locked ? "readonly" : "open";
    const toScorePanel = toScore.length ? '<div class="list">' + toScore.map((r, i) => rowFor(r, mode === "readonly" ? "readonly" : "to-score", i === 0)).join("") + "</div>" : `<div class="note">${ui.esc(emptyToScore())}</div>`;
    const scoredPanel = scored.length ? '<div class="list">' + scored.map((r) => rowFor(r, mode === "readonly" ? "readonly" : "scored")).join("") + "</div>" : `<div class="note">No teams scored yet.</div>`;
    const candidates = [...new Map([...queueRes.data.candidates || queue.map((r) => ({ team_id: r.team_id, team_name: r.team.name })), ...conflicts].map((c) => [c.team_id, c])).values()];
    const conflictsPanel = '<div class="list" id="conflicts">' + candidates.map((c) => {
      const own = conflicts.find((x) => x.team_id === c.team_id);
      return `<div class="r"><span class="main"><b>${ui.esc(c.team_name)}</b>${own ? "<span>You know someone on this team</span>" : ""}</span>${locked || resultsOut ? "" : own ? `<button type="button" class="btn sm" data-remove-conflict="${ui.esc(c.team_id)}" data-name="${ui.esc(c.team_name)}">I don\u2019t know this team after all</button>` : `<button type="button" class="btn quiet sm" data-declare-conflict="${ui.esc(c.team_id)}" data-name="${ui.esc(c.team_name)}">Know this team?</button>`}</div>`;
    }).join("") + (candidates.length ? "" : '<p class="muted">No teams to review yet.</p>') + "</div>";
    const tabs = [
      { id: "to-score", label: "To score", count: toScore.length, panel: toScorePanel },
      { id: "scored", label: "Scored", count: scored.length, panel: scoredPanel },
      { id: "conflicts", label: "Teams I know", count: conflicts.length, panel: conflictsPanel }
    ];
    const active = tabs.find((t) => t.id === ctx.params.get("tab")) || tabs.find((t) => t.count > 0) || tabs[0];
    main.innerHTML = `<div class="ph"><div class="t"><h1>My teams</h1><p>Teams you are scoring.</p></div></div>` + banner + `<nav class="subtabs" aria-label="My teams filters">${tabs.map((t) => `<a href="#" data-tab="${t.id}"${t.id === active.id ? ' aria-current="page"' : ""}>${ui.esc(t.label)} <span class="count">${t.count}</span></a>`).join("")}</nav>` + tabs.map((t) => `<section data-panel="${t.id}"${t.id === active.id ? "" : " hidden"}>${t.panel}</section>`).join("");
    if (!locked && !resultsOut) {
      await bindAcknowledgement(ctx, { node: main.querySelector("#conflicts"), id: "j.conflicts", label: "I don't know any of these teams", role: "judge", help: "Checked the list and know nobody on it? Say so once.", doneText: "Saved: you don't know anyone on these teams." });
      if (ctx.alive && !ctx.alive()) return;
    }
    main.querySelectorAll("[data-tab]").forEach((a) => a.addEventListener("click", (e) => {
      e.preventDefault();
      main.querySelectorAll("[data-tab]").forEach((x) => x.removeAttribute("aria-current"));
      a.setAttribute("aria-current", "page");
      const id = a.getAttribute("data-tab");
      main.querySelectorAll("[data-panel]").forEach((x) => {
        x.hidden = x.getAttribute("data-panel") !== id;
      });
    }));
    main.querySelectorAll("[data-shot]").forEach((btn) => btn.addEventListener("click", async () => {
      const frame = main.querySelector("#shot-" + btn.getAttribute("data-shot"));
      if (!frame) return;
      if (!frame.hidden) {
        frame.hidden = true;
        btn.textContent = "View screenshot";
        return;
      }
      frame.hidden = false;
      btn.textContent = "Hide screenshot";
      const img = frame.querySelector("img");
      if (!img.getAttribute("data-blob")) {
        await ui.showImage(ctx, img, `/v1/hack/events/${encodeURIComponent(slug)}/teams/${encodeURIComponent(btn.getAttribute("data-slug"))}/screenshot`);
      }
    }));
    main.querySelectorAll("[data-declare-conflict]").forEach((btn) => btn.addEventListener("click", async () => {
      const ok = await ui.confirm({ title: "Know someone on " + btn.dataset.name + "?", body: "You won't score this team. Any scores you gave it won't count while the conflict is declared.", confirmLabel: "Declare conflict" });
      if (!ok || !ctx.alive()) return;
      btn.disabled = true;
      const r = await api("POST", `/v1/hack/events/${encodeURIComponent(slug)}/conflicts`, { team_id: btn.dataset.declareConflict });
      if (!ctx.alive()) return;
      if (!r.ok) {
        ui.toast(errText2(r), btn, true);
        btn.disabled = false;
        return;
      }
      return render2(ctx);
    }));
    main.querySelectorAll("[data-remove-conflict]").forEach((btn) => btn.addEventListener("click", async () => {
      const teamId = btn.getAttribute("data-remove-conflict");
      const name = btn.getAttribute("data-name") || "this team";
      const body = hadScore[teamId] ? `Your score for ${name} will count again.` : `You'll be able to score them.`;
      const ok = await ui.confirm({ title: `Score ${name} again?`, body, confirmLabel: "Score again" });
      if (!ok) return;
      btn.disabled = true;
      let r;
      try {
        r = await api("DELETE", `/v1/hack/events/${encodeURIComponent(slug)}/conflicts/${encodeURIComponent(teamId)}`);
      } catch (e) {
        if (!client.isSignedOut(e)) ui.toast("Cannot reach the server.", btn, true);
        btn.disabled = false;
        return;
      }
      if (r.status !== 204) {
        ui.toast(errText2(r), btn, true);
        btn.disabled = false;
        return;
      }
      return render2(ctx);
    }));
  }

  // products/hack/mcp/apps/legacy/screens/judge-scoring.js
  var judge_scoring_exports = {};
  __export(judge_scoring_exports, {
    render: () => render3,
    title: () => title3
  });

  // products/hack/mcp/apps/frame/tour.js
  function startTour() {
  }

  // products/hack/mcp/apps/legacy/screens/judge-scoring.js
  function title3() {
    return "Score entry";
  }
  var autoTourTried = false;
  var keyAbort = null;
  async function render3(ctx) {
    const { main, api: client, ui, event: detail } = ctx;
    const api = client.api;
    const ev = detail.event;
    const slug = ev.slug;
    let teamID = ctx.params.get("team") || "";
    main.innerHTML = `<p class="muted" style="padding:22px 28px">Loading\u2026</p>`;
    let queueRes, rubricRes;
    try {
      ;
      [queueRes, rubricRes] = await Promise.all([
        api("GET", `/v1/hack/events/${encodeURIComponent(slug)}/judge/queue`),
        api("GET", `/v1/hack/events/${encodeURIComponent(slug)}/rubric`)
      ]);
    } catch (e) {
      if (client.isSignedOut(e)) return;
      main.innerHTML = `<div class="page"><div class="note bad" role="alert">Cannot reach the server.</div></div>`;
      return;
    }
    if (!queueRes.ok) {
      main.innerHTML = `<div class="page"><div class="note bad" role="alert">${ui.esc(errText2(queueRes))}</div><p><a href="${ui.esc(href("judge", slug, "queue"))}">Back to My teams</a></p></div>`;
      return;
    }
    const queue = queueRes.data.queue || [];
    if (teamID) {
      const selected = queue.find((r) => r.team_id === teamID);
      if (!selected) {
        main.innerHTML = '<p role="alert">This team is unavailable in your judging queue.</p>';
        return;
      }
      teamID = selected.team_id;
    } else {
      const pick = queue.find((r) => !r.done) || queue[0];
      if (!pick) {
        main.innerHTML = `<div class="page"><div class="note">Nothing assigned to you yet. Check back once the organiser assigns judges.</div><p><a href="${ui.esc(href("judge", slug, "queue"))}">Back to My teams</a></p></div>`;
        return;
      }
      teamID = pick.team_id;
      const url = new URL(location.href);
      url.searchParams.set("team", teamID);
      replaceUrl(url);
    }
    const orderKey = "sh-judge-order-" + slug;
    let order = [];
    try {
      order = JSON.parse(sessionStorage.getItem(orderKey) || "[]");
    } catch (e) {
      order = [];
    }
    if (!Array.isArray(order)) order = [];
    const presentIds = new Set(queue.map((r) => r.team_id));
    order = order.filter((id) => presentIds.has(id));
    queue.forEach((r) => {
      if (!order.includes(r.team_id)) order.push(r.team_id);
    });
    try {
      sessionStorage.setItem(orderKey, JSON.stringify(order));
    } catch (e) {
    }
    const orderedQueue = order.map((id) => queue.find((r) => r.team_id === id)).filter(Boolean);
    const index = orderedQueue.findIndex((r) => r.team_id === teamID);
    const row = orderedQueue[index];
    const rubric = rubricRes.ok && rubricRes.data.criteria || [];
    if (!rubric.length) {
      main.innerHTML = `<div class="page"><div class="note">The organiser has not set a rubric yet.</div><p><a href="${ui.esc(href("judge", slug, "queue"))}">Back to My teams</a></p></div>`;
      return;
    }
    const resultsOut = !!ev.results_published && !ev.scoring_open;
    if (!ev.scoring_open && !ev.judging_locked_at && !resultsOut) {
      main.innerHTML = `<div class="page"><section class="locked"><h2>Scoring not open</h2><p>Scoring opens when the organiser starts judging.</p><p><a href="${ui.esc(href("judge", slug, "queue"))}">Back to My teams</a></p></section></div>`;
      return;
    }
    const locked = !!ev.judging_locked_at || resultsOut || !ev.scoring_open;
    let scoresRes;
    try {
      scoresRes = await api("GET", `/v1/hack/events/${encodeURIComponent(slug)}/judge/scores/${encodeURIComponent(teamID)}`);
    } catch (e) {
      if (client.isSignedOut(e)) return;
      main.innerHTML = `<div class="page"><div class="note bad" role="alert">Cannot reach the server.</div></div>`;
      return;
    }
    if (!scoresRes.ok) {
      main.innerHTML = `<div class="page"><div class="note bad" role="alert">${ui.esc(errText2(scoresRes))}</div><p><a href="${ui.esc(href("judge", slug, "queue"))}">Back to My teams</a></p></div>`;
      return;
    }
    const scores = {};
    (scoresRes.data.scores || []).forEach((s) => {
      scores[s.criterion_id] = s.points;
    });
    let comment = scoresRes.ok && scoresRes.data.comment || "";
    let savedComment = comment;
    let commentTimer = 0;
    let commentSave = null;
    const title5 = row.title || row.team.name || "Entry";
    const desc = String(row.description || "").trim();
    const teamName = row.team.name || title5;
    const noFrames = !!ctx.noFrames;
    const judgeFirst = (queueRes.data && queueRes.data.judge_first) === "site" ? "site" : "video";
    const card = ui.entryCard({
      // The team line names the team only when the entry has its own title,
      // so a team without one doesn't read "SafeRoute / SafeRoute" (UX-1 A2).
      title: row.title || row.team.name,
      team_name: row.title && row.title !== row.team.name ? row.team.name : "",
      team_members: "",
      track: row.track,
      problem: row.problem,
      tagline: row.tagline,
      audience: row.audience,
      tools: row.tools,
      maturity: row.maturity
    }, { incomplete: !!row.incomplete });
    card.setAttribute("data-tour", "card");
    const cardH = card.querySelector("h2");
    if (cardH) {
      const h1 = document.createElement("h1");
      h1.textContent = cardH.textContent;
      cardH.replaceWith(h1);
    }
    const cardHost = document.createElement("div");
    cardHost.append(card);
    const cardHTML = cardHost.innerHTML;
    const incompleteNote = row.incomplete ? '<p class="small muted">Not complete at the deadline. Judge it as it is.</p>' : "";
    const video = row.video && ui.safeHref(row.video.url) ? row.video : null;
    const site = row.site || null;
    const siteOpen = siteHref(row);
    const codeHref = ui.safeHref(row.code_url);
    const embedURL = video && !noFrames && typeof video.embed_url === "string" && /^https:\/\/(www\.youtube-nocookie\.com\/embed\/|player\.vimeo\.com\/video\/|www\.loom\.com\/embed\/|drive\.google\.com\/file\/d\/)/.test(video.embed_url) ? video.embed_url : "";
    const framed = site && site.frameable && !noFrames && ui.safeHref(site.preview_url) && ui.hostLabel(site.preview_url) === String(site.host || "").toLowerCase() && /^https:/.test(site.preview_url) ? site.preview_url : "";
    function videoBlock() {
      if (!video) return "";
      const host = video.host || ui.hostLabel(video.url);
      const openLink = `<a class="btn quiet sm" href="${ui.esc(ui.safeHref(video.url))}" target="_blank" rel="noopener noreferrer">Open on ${ui.esc(host)} \u2197</a>`;
      if (embedURL) {
        return `<section class="media" id="jsc-video" data-tour="video"><div class="mbar"><b>Demo video</b><span class="host">${ui.esc(host)}</span><span class="grow"></span>${openLink}</div><button type="button" class="video-box" id="jsc-play" aria-label="Play the ${ui.esc(teamName)} demo video here"><span class="play"></span><span class="cap">Plays here \xB7 nothing loads until you press play</span></button></section>`;
      }
      return `<section class="media" id="jsc-video" data-tour="video"><div class="mbar"><b>Demo video</b><span class="host">${ui.esc(host)}</span></div><a class="video-link" href="${ui.esc(ui.safeHref(video.url))}" target="_blank" rel="noopener noreferrer"><span class="play"></span><span><b>Watch the demo video</b><br><span class="small muted">Opens ${ui.esc(host)} in a new tab</span></span></a></section>`;
    }
    const WHY = {
      passcode: "This site asks visitors for a passcode, so it can\u2019t show here.",
      viewers: "Only people the team named can open this site, so it can\u2019t show here.",
      offline: "The team took this site offline.",
      taken_down: "The organiser took this site down.",
      not_ready: "This site can\u2019t show here."
    };
    function siteBlock() {
      const shot = row.has_screenshot ? `<div class="site-frame"><img id="jsc-shot" alt="Screenshot of ${ui.esc(teamName)}" hidden></div>` : "";
      if (!site && !siteOpen) {
        return shot ? `<section class="media" id="jsc-site"><div class="mbar"><b>Screenshot</b></div><div class="media-body">${shot}</div></section>` : "";
      }
      const label = row.pinned_version != null ? "Website \xB7 as submitted" : "Website";
      const host = site && site.host || ui.hostLabel(siteOpen);
      const openHref = siteOpen;
      const bar = `<div class="mbar"><b>${ui.esc(label)}</b><span class="host">${ui.esc(host)}</span><span class="grow"></span>${openHref ? `<a class="btn quiet sm" href="${ui.esc(openHref)}" target="_blank" rel="noopener noreferrer">Open \u2197</a>` : ""}</div>`;
      if (framed) {
        return `<section class="media" id="jsc-site" data-tour="site">${bar}<div class="site-preview"><iframe id="jsc-site-frame" title="${ui.esc(teamName)} website" loading="lazy" referrerpolicy="no-referrer" sandbox="allow-scripts allow-forms allow-same-origin allow-popups allow-popups-to-escape-sandbox"></iframe></div></section>`;
      }
      const why = noFrames ? "" : WHY[site && site.not_frameable_why] || "";
      const body = openHref ? `${shot}${why ? `<p class="small muted">${ui.esc(why)}</p>` : ""}<p><a class="btn primary" data-tour="site" href="${ui.esc(openHref)}" target="_blank" rel="noopener noreferrer">Open website \u2197</a></p>` : `${shot}<p class="muted">${site && site.not_frameable_why === "taken_down" ? ui.esc(WHY.taken_down) : "Nothing published."}</p>`;
      return `<section class="media" id="jsc-site">${bar}<div class="media-body">${body}</div></section>`;
    }
    function codeBlock() {
      if (!codeHref) return "";
      const host = ui.hostLabel(codeHref);
      return `<section class="media" id="jsc-code"><div class="mbar"><b>Code</b><span class="host">${ui.esc(host)}</span><span class="grow"></span><a class="btn quiet sm" href="${ui.esc(codeHref)}" target="_blank" rel="noopener noreferrer">Open \u2197</a></div></section>`;
    }
    const media = judgeFirst === "site" ? siteBlock() + codeBlock() + videoBlock() : videoBlock() + siteBlock() + codeBlock();
    const left = `<div class="jhead"><a class="muted small" href="${ui.esc(href("judge", slug, "queue"))}">\u2190 My teams</a><span class="grow"></span><span class="small muted">Team ${index + 1} of ${orderedQueue.length}</span></div>` + cardHTML + incompleteNote + `<p class="small jump"><a href="#score" id="jsc-goscore">Go to scoring \u2193</a></p>` + media + (desc ? `<details class="card"><summary>More detail from the team</summary><p>${ui.esc(desc)}</p></details>` : "");
    const weightSum = rubric.reduce((sum, c) => sum + (Number(c.weight) || 0), 0);
    function weightPct(crit) {
      const w = Number(crit.weight);
      if (!weightSum || crit.weight == null || Number.isNaN(w)) return "";
      return Math.round(w / weightSum * 100) + "%";
    }
    function critHead(crit) {
      const pct = weightPct(crit);
      return `<div class="t-row"><b>${ui.esc(crit.name)}</b>${pct ? `<span class="w">${ui.esc(pct)}</span>` : ""}</div>` + (crit.description ? `<p class="small muted">${ui.esc(crit.description)}</p>` : "");
    }
    function critRow(crit, isFirst) {
      const current = scores[crit.id];
      const maxPoints = Number(crit.max_points) || 0;
      if (locked) {
        return `<div class="crit">${critHead(crit)}<p>Your score: <b>${current == null ? "\u2014" : Number(current) || 0} / ${maxPoints}</b></p></div>`;
      }
      let chips = "";
      for (let p = 0; p <= maxPoints; p++) {
        chips += `<span role="radio" tabindex="0" aria-checked="${current === p ? "true" : "false"}" class="${current === p ? "on" : ""}" data-crit="${ui.esc(crit.id)}" data-points="${p}">${p}</span>`;
      }
      return `<div class="crit" data-crit-row="${ui.esc(crit.id)}">${critHead(crit)}<div class="scale" role="radiogroup" aria-label="${ui.esc(crit.name)}"${isFirst ? ' data-tour="score"' : ""}>${chips}</div></div>`;
    }
    document.title = `Score: ${title5} \xB7 Simple Hack`;
    const hasScore = Object.keys(scores).length > 0;
    const last = index >= orderedQueue.length - 1;
    const nextLabel = last ? "Save & finish" : "Save & next";
    const doneCount = () => orderedQueue.filter((q) => q.done).length;
    const progressHTML = () => {
      const n = doneCount(), m = orderedQueue.length;
      return `<div class="row-flex"><span class="small muted">${n} of ${m} scored</span><span class="grow"></span><a class="small muted" href="${ui.esc(href("judge", slug, "rubric"))}">Rubric &amp; brief</a></div><div class="bar" style="margin:6px 0 10px" role="img" aria-label="${n} of ${m} scored"><i style="width:${m ? Math.round(n / m * 100) : 0}%"></i></div>`;
    };
    const right = `<div id="jsc-progress">${progressHTML()}</div><h2 id="score">Score</h2>` + (locked ? `<div class="note warn"><b>Scoring is locked.</b> Your scores are read-only.</div>` : "") + `<div id="jsc-criteria">${rubric.map((crit, i) => critRow(crit, i === 0)).join("")}</div>` + (locked ? `<div class="field"><span class="lab">Comment for the team</span><p>${comment ? ui.esc(comment) : '<span class="muted">No comment.</span>'}</p><p class="help">Not shown with your name.</p></div>` : `<div class="field"><label for="jsc-comment">Comment for the team</label><textarea class="input" id="jsc-comment" data-tour="comment" maxlength="1000" rows="3" placeholder="Share useful feedback">${ui.esc(comment)}</textarea><p class="help" id="jsc-comment-help">${hasScore ? "Optional. Not shown with your name. Saves automatically." : "Optional. Not shown with your name. Saves once you tap a score."}</p><p class="small muted" id="jsc-saved" aria-live="polite">${hasScore ? "" : "Tap a score. It saves straight away."}</p></div>`) + (locked ? "" : `<div class="danger-zone"><h2>Know this team?</h2><div class="setting"><button type="button" class="btn danger sm" id="jsc-conflict" data-tour="conflict">I know someone on this team</button></div></div>`) + `<div class="note warn next-guard" id="jsc-guard" role="status" hidden></div><div class="sticky-foot"><button type="button" class="btn" id="jsc-prev" data-tour="prev"${index <= 0 ? " disabled" : ""}>Previous</button>${locked ? "" : `<button type="button" class="btn primary" id="jsc-next" data-tour="save-next">${nextLabel}</button>`}<span class="small muted kbd-hint">${locked ? "" : '<span class="kbd">N</span> next \xB7 '}<span class="kbd">P</span> previous</span></div>`;
    main.innerHTML = `<div class="page wide" style="padding:0;height:100%"><div class="focus"><section class="left">${left}</section><section class="right">${right}</section></div></div>`;
    const shotImg = main.querySelector("#jsc-shot");
    if (shotImg) {
      ui.showImage(ctx, shotImg, `/v1/hack/events/${encodeURIComponent(slug)}/teams/${encodeURIComponent(row.team.slug)}/screenshot`);
    }
    const siteFrame = main.querySelector("#jsc-site-frame");
    if (siteFrame && framed) siteFrame.src = framed;
    const play = main.querySelector("#jsc-play");
    if (play && embedURL) {
      play.addEventListener("click", () => {
        const frame = document.createElement("iframe");
        frame.className = "video-frame";
        frame.title = `${teamName} demo video`;
        frame.setAttribute("sandbox", "allow-scripts allow-same-origin allow-presentation allow-popups");
        frame.setAttribute("allow", "fullscreen; picture-in-picture");
        frame.setAttribute("allowfullscreen", "");
        frame.setAttribute("referrerpolicy", "strict-origin-when-cross-origin");
        frame.src = embedURL;
        play.replaceWith(frame);
      });
    }
    const goscore = main.querySelector("#jsc-goscore");
    if (goscore) goscore.addEventListener("click", (e) => {
      e.preventDefault();
      main.querySelector("#score").scrollIntoView({ behavior: "smooth", block: "start" });
    });
    function goTeam(id) {
      ctx.go(`/e/${encodeURIComponent(slug)}/judge?s=scoring&team=${encodeURIComponent(id)}`);
    }
    async function flushComment() {
      clearTimeout(commentTimer);
      if (commentSave) await commentSave;
      const box = main.querySelector("#jsc-comment");
      if (!box) return true;
      const val = box.value;
      if (val === savedComment) return true;
      if (!Object.keys(scores).some((k) => scores[k] != null)) return true;
      const pending = (async () => {
        let r;
        try {
          r = await api("PUT", `/v1/hack/events/${encodeURIComponent(slug)}/judge/scores/${encodeURIComponent(teamID)}`, { scores: [], comment: val });
        } catch (e) {
          if (!client.isSignedOut(e)) ui.toast("Cannot reach the server.", box, true);
          return false;
        }
        if (!r.ok) {
          ui.toast(errText2(r), box, true);
          return false;
        }
        comment = val;
        savedComment = val;
        return true;
      })();
      commentSave = pending;
      try {
        return await pending;
      } finally {
        if (commentSave === pending) commentSave = null;
      }
    }
    const scoreChain = {};
    function enqueueScoreWrite(critID, run) {
      const prev = scoreChain[critID] || Promise.resolve();
      const next = prev.then(run, run);
      scoreChain[critID] = next;
      return next;
    }
    async function flushScores() {
      await Promise.allSettled(Object.values(scoreChain));
    }
    let guardUntil = 0;
    function hideGuard() {
      const guard = main.querySelector("#jsc-guard");
      if (guard) guard.hidden = true;
      guardUntil = 0;
    }
    if (!locked) {
      const commentBox = main.querySelector("#jsc-comment");
      commentBox.addEventListener("input", () => {
        clearTimeout(commentTimer);
        if (Object.keys(scores).length) commentTimer = setTimeout(flushComment, 900);
      });
      main.querySelector("#jsc-criteria").addEventListener("click", (e) => {
        const chip = e.target.closest("[role=radio]");
        if (chip && chip.getAttribute("aria-disabled") !== "true") choose(chip);
      });
      main.querySelector("#jsc-criteria").addEventListener("keydown", (e) => {
        if (e.key !== "Enter" && e.key !== " ") return;
        const chip = e.target.closest("[role=radio]");
        if (!chip || chip.getAttribute("aria-disabled") === "true") return;
        e.preventDefault();
        choose(chip);
      });
      async function choose(chip) {
        const critID = chip.getAttribute("data-crit");
        const points = Number(chip.getAttribute("data-points"));
        const rowEl = chip.closest("[data-crit-row]");
        const prev = scores[critID];
        scores[critID] = points;
        rowEl.querySelectorAll("[role=radio]").forEach((s) => {
          const on = s === chip;
          s.classList.toggle("on", on);
          s.setAttribute("aria-checked", on ? "true" : "false");
        });
        chip.setAttribute("aria-disabled", "true");
        const outcome = await enqueueScoreWrite(critID, async () => {
          try {
            return { r: await api("PUT", `/v1/hack/events/${encodeURIComponent(slug)}/judge/scores/${encodeURIComponent(teamID)}`, { scores: [{ criterion_id: critID, points }] }) };
          } catch (e) {
            return { err: e };
          }
        });
        chip.removeAttribute("aria-disabled");
        if (outcome.err) {
          if (!client.isSignedOut(outcome.err)) ui.toast("Cannot reach the server. Try again.", rowEl, true);
          return;
        }
        const r = outcome.r;
        if (!r.ok) {
          if (scores[critID] === points) {
            scores[critID] = prev;
            rowEl.querySelectorAll("[role=radio]").forEach((s) => {
              const p = Number(s.getAttribute("data-points"));
              const on = p === prev;
              s.classList.toggle("on", on);
              s.setAttribute("aria-checked", on ? "true" : "false");
            });
          }
          ui.toast(errText2(r), rowEl, true);
          return;
        }
        row.done = !!(r.data && r.data.complete);
        const prog = main.querySelector("#jsc-progress");
        if (prog) prog.innerHTML = progressHTML();
        if (rubric.every((c) => scores[c.id] != null)) hideGuard();
        const box = main.querySelector("#jsc-comment");
        main.querySelector("#jsc-comment-help").textContent = "Optional. Not shown with your name. Saves automatically.";
        const saved2 = main.querySelector("#jsc-saved");
        if (saved2) saved2.textContent = "Score saved";
        if (box.value !== savedComment) flushComment();
      }
      const conflictBtn = main.querySelector("#jsc-conflict");
      conflictBtn.addEventListener("click", async () => {
        const teamName2 = row.team.name || title5;
        const scoredNow = Object.keys(scores).some((k) => scores[k] != null);
        const ok = await ui.confirm({
          title: `You know someone on ${teamName2}?`,
          body: scoredNow ? "This team leaves your list and your score for it stops counting. You can undo this from My teams." : `You won't score this team.`,
          confirmLabel: "Yes, I know this team",
          cancelLabel: "Cancel",
          danger: true
        });
        if (!ok) return;
        conflictBtn.disabled = true;
        let r;
        try {
          r = await api("POST", `/v1/hack/events/${encodeURIComponent(slug)}/conflicts`, { team_id: teamID });
        } catch (e) {
          if (!client.isSignedOut(e)) ui.toast("Cannot reach the server.", conflictBtn, true);
          conflictBtn.disabled = false;
          return;
        }
        if (!r.ok) {
          ui.toast(errText2(r), conflictBtn, true);
          conflictBtn.disabled = false;
          return;
        }
        const remaining = orderedQueue.filter((q) => q.team_id !== teamID);
        if (!remaining.length) {
          ctx.go(`/e/${encodeURIComponent(slug)}/judge?s=queue`);
          return;
        }
        const nextRow = remaining[Math.min(index, remaining.length - 1)];
        goTeam(nextRow.team_id);
      });
      main.querySelector("#jsc-next").addEventListener("click", async () => {
        const unscored = rubric.filter((c) => scores[c.id] == null);
        if (unscored.length && Date.now() > guardUntil) {
          const names = unscored.map((c) => c.name);
          const list = names.length === 1 ? names[0] : names.slice(0, -1).join(", ") + " and " + names[names.length - 1];
          const guard = main.querySelector("#jsc-guard");
          guard.textContent = `${list} ${names.length === 1 ? "has" : "have"} no score yet. Press again to move on.`;
          guard.hidden = false;
          guardUntil = Date.now() + 1e4;
          return;
        }
        const ok = await flushComment();
        if (!ok) return;
        await flushScores();
        if (last) {
          ctx.go(`/e/${encodeURIComponent(slug)}/judge?s=queue`);
          return;
        }
        goTeam(orderedQueue[index + 1].team_id);
      });
    }
    main.querySelector("#jsc-prev").addEventListener("click", async () => {
      if (index <= 0) return;
      if (!locked) {
        const ok = await flushComment();
        if (!ok) return;
        await flushScores();
      }
      goTeam(orderedQueue[index - 1].team_id);
    });
    if (keyAbort) keyAbort.abort();
    keyAbort = new AbortController();
    const ownRoot = main.querySelector(".focus");
    const signal = keyAbort.signal;
    document.addEventListener("keydown", (e) => {
      if (!ownRoot.isConnected) {
        keyAbort.abort();
        return;
      }
      if (e.defaultPrevented || e.altKey || e.ctrlKey || e.metaKey || e.repeat) return;
      const t = e.target;
      if (t && t.closest('input, textarea, select, [contenteditable=""], [contenteditable="true"]')) return;
      if (document.querySelector('dialog[open], [role="dialog"], [role="alertdialog"]')) return;
      const k = e.key.toLowerCase();
      const btn = k === "n" ? main.querySelector("#jsc-next") : k === "p" ? main.querySelector("#jsc-prev") : null;
      if (!btn || btn.disabled) return;
      e.preventDefault();
      btn.click();
    }, { signal });
    const openWalk = ctx.params.get("walkthrough") === "1";
    if (openWalk) startTour("judgeScoring", ctx, { force: true });
    else if (!locked && !autoTourTried) {
      autoTourTried = true;
      startTour("judgeScoring", ctx);
    }
  }

  // products/hack/mcp/apps/legacy/screens/judge-rubric.js
  var judge_rubric_exports = {};
  __export(judge_rubric_exports, {
    render: () => render4,
    title: () => title4
  });
  function title4() {
    return "Rubric & brief";
  }
  async function render4(ctx) {
    const { main, api: client, ui, event: detail } = ctx;
    const api = client.api;
    const ev = detail.event;
    main.innerHTML = `<div class="ph"><div class="t"><h1>Rubric &amp; brief</h1><p>What each score means.</p></div></div><p class="muted">Loading\u2026</p>`;
    let r;
    try {
      r = await api("GET", `/v1/hack/events/${encodeURIComponent(ev.slug)}/rubric`);
    } catch (e) {
      if (client.isSignedOut(e)) return;
      main.innerHTML += `<div class="note bad" role="alert">Cannot reach the server.</div>`;
      return;
    }
    if (ctx.alive && !ctx.alive()) return;
    if (!r.ok) {
      main.innerHTML = `<div class="ph"><div class="t"><h1>Rubric &amp; brief</h1></div></div><div class="note bad" role="alert">${ui.esc(r.data && r.data.error || "Could not load the rubric.")}</div>`;
      return;
    }
    const criteria = r.data.criteria || [];
    const total = criteria.reduce((s, c) => s + (Number(c.max_points) || 0), 0);
    const rubricCard = !criteria.length ? `<section class="card"><h2>Rubric</h2><div class="note">The organiser hasn\u2019t published a rubric yet. Check back closer to judging.</div></section>` : `<section class="card"><h2>Rubric</h2><p class="sub">${criteria.length} ${criteria.length === 1 ? "criterion" : "criteria"} \xB7 ${total} points total</p>${criteria.map((c) => `<div class="crit"><div class="row-flex"><b>${ui.esc(c.name)}</b><span class="pill">${Number(c.max_points) || 0} points</span></div>${c.description ? `<p class="small muted">${ui.esc(c.description)}</p>` : ""}</div>`).join("")}</section>`;
    const about = paragraphs(ev.about).map((p) => `<p>${ui.esc(p)}</p>`).join("");
    const rules = paragraphs(ev.rules).map((p) => `<p>${ui.esc(p)}</p>`).join("");
    const prizes = paragraphs(ev.prizes).map((p) => `<p>${ui.esc(p)}</p>`).join("");
    const aboutCard = about || rules || prizes ? `<section class="card">${about ? `<h3>About this event</h3>${about}` : ""}${rules ? `<hr class="rule"><h3>Rules</h3>${rules}` : ""}${prizes ? `<hr class="rule"><h3>Prizes</h3>${prizes}` : ""}</section>` : "";
    main.innerHTML = `<div class="ph"><div class="t"><h1>Rubric &amp; brief</h1><p>What each score means.</p></div></div>${rubricCard}${aboutCard}`;
    await bindAcknowledgement(ctx, { node: main.querySelector(".card"), id: "j.rubric", label: "I've read it", role: "judge", version: "version" in r.data ? r.data.version : undefined });
  }

  // products/hack/mcp/apps/entry/judge.js
  window.__HACKJ = { ui: ui_exports, screens: { invite: public_judge_exports, queue: judge_queue_exports, score: judge_scoring_exports, rubric: judge_rubric_exports } };
})();
