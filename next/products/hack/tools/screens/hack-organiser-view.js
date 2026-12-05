// Hand-written glue between the host bridge (apps/bridge.js) and the
// bundled organiser screens (hack-organiser-
// bundle.js: organiser-overview.js, organiser-people.js, organiser-
// judging.js and their shared _orgA-util.js). Not generated: this is the
// MCP-specific adapter, the same role hack-judge-view.js plays for the
// judge app.
//
// It gives each screen's render(ctx) a ctx shaped like the real website's
// (main, api, ui, event, me, params, go, refresh, alive), with api()
// backed by tools/call instead of fetch -- the frame holds no credential
// and the CSP's connectDomains is empty, so there is no other way for a
// screen to read or change anything. The route table below maps every
// REST path and method the three organiser screens call to the Simple Hack
// tool that does the same thing (the very tools a person's AI calls: the
// screen adds no powers, and every confirmation is the route's own);
// tools/screens_test.go checks every tool named here is in the table.
(function () {
  'use strict';
  window.__hackOrgOrigin = document.documentElement.dataset.origin;
  var screens = window.__HACKO.screens;
  var ui = window.__HACKO.ui;

  // --- organiser-scoped wrapper around the bridge ----------------------
  // Every tool this app ever has a reason to call, by name (same
  // allowlist discipline as the judge app). This does NOT stop an
  // attacker-injected script element or an onerror= handler -- the nonce
  // CSP (hack-organiser.html's script-src 'nonce-...') is the control
  // that actually holds against that, since injected code runs outside
  // this bundle's own nonced script block and cannot execute at all. What
  // this narrows is code that DOES already run inside this bundle: a bug in
  // this file, or a future edit to a reused screen, reaching a tool this
  // connection's role might otherwise be allowed to call (a judge's or
  // participant's own tools, or a later organiser phase's teams/results/
  // event-page tools that this view never opens) (Grok security review
  // finding 3, SIM-344 phase 2, correcting this comment's earlier
  // overstatement). The server is the real backstop regardless (every
  // REST call is independently role- and membership-checked no matter
  // which tool name reached it) -- this is defence in depth, not the
  // security boundary. Also caps concurrent calls at 4 and serialises
  // writes (plan section 6): an organiser tapping Approve on several
  // applications in a row, or ticking several score-affecting settings,
  // must not let a later tap's save overtake an earlier one.
  var ORGANISER_TOOLS = {
    hack_show_organiser: 1, hack_get_event: 1, hack_set_event_stage: 1,
    hack_get_people: 1, hack_decide_application: 1, hack_remove_person: 1, hack_remove_organiser: 1,
    hack_regenerate_code: 1, hack_set_registration: 1, hack_get_teams: 1,
    hack_get_rubric: 1, hack_set_rubric: 1, hack_get_judging_dashboard: 1, hack_set_judging_settings: 1,
    hack_set_conflict: 1, hack_assign_judges: 1, hack_delete_former_judge_scores: 1,
    hack_preview_results: 1, hack_publish_results: 1
  };
  var WRITE_TOOLS = {
    hack_set_event_stage: 1, hack_decide_application: 1, hack_remove_person: 1, hack_remove_organiser: 1,
    hack_regenerate_code: 1, hack_set_registration: 1, hack_set_rubric: 1, hack_set_judging_settings: 1,
    hack_set_conflict: 1, hack_assign_judges: 1, hack_delete_former_judge_scores: 1,
    hack_publish_results: 1
  };
  var MAX_CONCURRENT = 4;
  var inFlight = 0;
  var waiting = [];
  function acquireSlot() {
    if (inFlight < MAX_CONCURRENT) { inFlight++; return Promise.resolve(); }
    return new Promise(function (resolve) { waiting.push(resolve); });
  }
  function releaseSlot() {
    inFlight--;
    var next = waiting.shift();
    if (next) { inFlight++; next(); }
  }
  var writeQueue = Promise.resolve();
  var realCallTool = window.SHApp.callTool.bind(window.SHApp);
  var realCallToolResult = window.SHApp.callToolResult.bind(window.SHApp);
  // Shared by both bridge entry points below, same as the judge app's
  // guardedCall: the allowlist, concurrency cap and write-serialisation
  // apply the same way regardless of which one a caller used.
  function guardedCall(name, args, invoke) {
    if (!ORGANISER_TOOLS[name]) return Promise.reject(new Error(name + ' is not a tool the organiser app calls'));
    var run = function () { return acquireSlot().then(function () { return invoke(name, args).then(function (r) { releaseSlot(); return r; }, function (e) { releaseSlot(); throw e; }); }); };
    if (!WRITE_TOOLS[name]) return run();
    var result = writeQueue.then(run, run);
    writeQueue = result.then(function () {}, function () {});
    return result;
  }
  // Replaced in place, then locked (Grok security review finding 3,
  // SIM-344 phase 2) -- a shadow copy (Object.assign({}, window.SHApp,
  // {...})) left window.SHApp.callTool/callToolResult themselves
  // unguarded, reachable by any other code running inside this bundle
  // that reads window.SHApp directly instead of the local `app` this file
  // builds. writable:false, configurable:false stops that same code from
  // reassigning them back. Not a blanket Object.freeze(window.SHApp):
  // bridge.js's own start() later does `window.SHApp.hostCapabilities =
  // ...` (its one legitimate post-construction mutation, run from this
  // file's own app.start() call below) -- 'use strict' there turns that
  // assignment into a thrown TypeError the instant the whole object is
  // frozen, which breaks every connection; locking only the two methods
  // this allowlist exists for avoids that while still making them
  // tamper-proof.
  Object.defineProperty(window.SHApp, 'callTool', { value: function (name, args) { return guardedCall(name, args, realCallTool); }, writable: false, configurable: false });
  Object.defineProperty(window.SHApp, 'callToolResult', { value: function (name, args) { return guardedCall(name, args, realCallToolResult); }, writable: false, configurable: false });
  var app = window.SHApp;

  // --- route table: REST (method, path) -> tool ----------------------
  // args builds the tool's arguments from the path's captures, the body the
  // screen sent and its query; shape, when set, turns the tool's answer into
  // the one the screen reads. A read with no tool of its own is cut from the
  // tool whose answer holds it (the checklist and sign-up settings from
  // hack_get_event, conflicts and assignments from the judging dashboard,
  // waiting applications from hack_get_people).
  function route(method, pattern, tool, args, shape, successStatus) {
    return { method: method, re: new RegExp('^' + pattern + '$'), tool: tool, args: args, shape: shape || null, successStatus: successStatus || 200 };
  }
  var SEG = '([^/]+)';
  var E = '/v1/hack/events/' + SEG;
  function slugOnly(c) { return { slug: c[0] }; }
  function pick(b, keys) {
    var out = {};
    keys.forEach(function (k) { if (b && Object.prototype.hasOwnProperty.call(b, k)) out[k] = b[k]; });
    return out;
  }
  // The People screen combines both rosters and uses the website's display
  // name and approval labels. Applications is its pending-only list.
  function peopleRows(d) {
    return (d.organisers || []).map(function (p) {
      return Object.assign({}, p, { role: 'organiser', display_name: p.name });
    }).concat((d.people || []).map(function (p) {
      var approval = { waiting: 'pending', turned_down: 'rejected', in: 'approved' };
      return Object.assign({}, p, { display_name: p.name, approval_status: approval[p.status] });
    }));
  }
  var routes = [
    route('GET', E + '/checklist', 'hack_get_event', slugOnly, function (d) { return { checklist: d.checklist || { items: [], next: d.next_step || null } }; }),
    route('POST', E + '/stage', 'hack_set_event_stage', function (c, b) { return { slug: c[0], stage: (b && b.stage) || '' }; }),
    route('GET', E + '/people', 'hack_get_people', slugOnly, peopleRows),
    route('GET', E + '/applications', 'hack_get_people', slugOnly, function (d) {
      return peopleRows(d).filter(function (p) { return p.status === 'waiting'; }).map(function (p) { return Object.assign({}, p, { status: 'pending' }); });
    }),
    route('POST', E + '/applications/' + SEG + '/decision', 'hack_decide_application', function (c, b) { return { slug: c[0], user: c[1], decision: (b && b.decision) || '' }; }),
    route('DELETE', E + '/people/' + SEG, 'hack_remove_person', function (c) { return { slug: c[0], user: c[1] }; }),
    route('DELETE', E + '/organisers/' + SEG, 'hack_remove_organiser', function (c) { return { slug: c[0], user: c[1] }; }),
    route('POST', E + '/codes/' + SEG, 'hack_regenerate_code', function (c) { return { slug: c[0], kind: c[1] }; }),
    route('GET', E + '/registration', 'hack_get_event', slugOnly, function (d) { return d.settings || {}; }),
    route('PUT', E + '/registration', 'hack_set_registration', function (c, b) { return Object.assign({ slug: c[0] }, pick(b, ['questions', 'approval_required', 'applications_open'])); }),
    route('GET', E + '/teams', 'hack_get_teams', slugOnly),
    route('GET', E + '/rubric', 'hack_get_rubric', slugOnly),
    route('PUT', E + '/rubric', 'hack_set_rubric', function (c, b) { return { slug: c[0], criteria: (b && b.criteria) || [], confirm: !!(b && b.confirm_score_deletion) }; }),
    route('GET', E + '/judging/settings', 'hack_get_judging_dashboard', slugOnly, function (d) { return d.settings || {}; }),
    route('PATCH', E + '/judging/settings', 'hack_set_judging_settings', function (c, b) {
      return Object.assign({ slug: c[0] }, pick(b, ['assignment_mode', 'judges_per_team', 'score_mode', 'tie_criterion_id', 'organiser_judges', 'judging_ends_at', 'panels']));
    }),
    route('PATCH', E, 'hack_set_judging_settings', function (c, b) { return { slug: c[0], judging_ends_at: (b && b.judging_ends_at) || null }; },
      function (d) { return { event: d }; }),
    route('GET', E + '/judging/dashboard', 'hack_get_judging_dashboard', slugOnly),
    route('GET', E + '/conflicts', 'hack_get_judging_dashboard', slugOnly, function (d) { return { conflicts: d.conflicts || [] }; }),
    route('POST', E + '/conflicts', 'hack_set_conflict', function (c, b) { return { slug: c[0], team: (b && b.team_id) || '', judge: (b && b.judge_user_id) || '', on: true }; }),
    route('DELETE', E + '/conflicts/' + SEG, 'hack_set_conflict', function (c, b, q) { return { slug: c[0], team: c[1], judge: q.get('judge_user_id') || '', on: false }; }, null, 204),
    route('GET', E + '/assignments', 'hack_get_judging_dashboard', slugOnly, function (d) { return { assignments: d.assignments || [] }; }),
    route('POST', E + '/assignments/generate', 'hack_assign_judges', function (c) { return { slug: c[0], apply: true }; }),
    route('DELETE', E + '/judging/former-judges/' + SEG, 'hack_delete_former_judge_scores', function (c) { return { slug: c[0], user: c[1] }; }),
    route('GET', E + '/results', 'hack_preview_results', slugOnly),
    // The website has separate reads for published results and live standings.
    // Only its judging preview calls the live rows "results".
    route('GET', E + '/judging/preview', 'hack_preview_results', slugOnly, function (d) { return Object.assign({}, d, { results: d.standings }); }),
    route('POST', E + '/results/publish', 'hack_publish_results', function (c, b) { return Object.assign({ slug: c[0] }, pick(b, ['rank_overrides'])); })
  ];

  function matchRoute(method, path) {
    var parts = path.split('?');
    var clean = parts[0], query = parts[1] || '';
    for (var i = 0; i < routes.length; i++) {
      if (routes[i].method !== method) continue;
      var m = routes[i].re.exec(clean);
      if (m) return { def: routes[i], captures: m.slice(1), query: query };
    }
    return null;
  }

  // A refusal reaches here as the tool result's one text, "code: fix" (the
  // platform's form). The status is not carried, so a refusal that says the
  // event is gone or not the caller's is told by its code.
  var GONE = { sign_in: 401, not_your_role: 403, application_waiting: 403, application_turned_down: 403, event_not_found: 404, not_in_event: 404, event_taken_down: 410 };
  function parseToolError(err) {
    var msg = ((err && err.message) || 'Something went wrong.').split('\n')[0];
    var m = /^([a-z0-9_]+): (.*)$/.exec(msg);
    var code = m ? m[1] : '';
    return { status: GONE[code] || 0, code: code, error: (m ? m[2] : msg) || 'Something went wrong.' };
  }

  // After a write, the model is told what happened in one line this glue
  // writes itself -- never the raw organiser- or participant-written text
  // (an applicant's name, a rubric criterion, a judge's display name) the
  // action touched, both because app-only visibility does not keep that
  // text out of model context once it is repeated there (INTENT) and
  // because hostile text would otherwise become a prompt-injection path
  // straight into the organiser's chat (plan section 6). Every sentence
  // below is fixed; the only values ever interpolated are closed,
  // organiser-chosen enums (a code "kind" of join/judge, an application
  // "decision" of approved/rejected) -- never a name, title or free-text
  // field.
  var MODEL_CONTEXT_SUMMARY = {
    hack_regenerate_code: function (args) { return 'Made a new ' + (args.kind === 'judge' ? 'judge' : 'join') + ' link.'; },
    hack_set_event_stage: function () { return 'Changed the event stage.'; },
    hack_decide_application: function (args) { return args.decision === 'approved' ? 'Approved an application.' : 'Turned down an application.'; },
    hack_remove_person: function () { return 'Removed a person from the event.'; },
    hack_remove_organiser: function () { return 'Removed a co-organiser.'; },
    hack_set_registration: function () { return 'Saved sign-up questions and approval settings.'; },
    hack_set_rubric: function () { return 'Saved the judging rubric.'; },
    hack_set_judging_settings: function () { return 'Saved judging settings.'; },
    hack_set_conflict: function (args) { return args.on ? 'Recorded a judge conflict.' : 'Removed a judge conflict.'; },
    hack_assign_judges: function () { return 'Assigned judges.'; },
    hack_delete_former_judge_scores: function () { return "Deleted a departed judge's scores."; },
    hack_publish_results: function () { return 'Published the results.'; }
  };

  // The tool-backed api(): same {ok, status, data} shape as the website's
  // real api.js, so every reused screen's `if (!r.ok)` / `errText(r)` /
  // `r.status === ...` check works unchanged. Never rejects -- a REST
  // refusal resolves with ok:false, exactly like the real fetch-based one.
  async function api(method, path, body) {
    var matched = matchRoute(method, path);
    if (!matched) return { ok: false, status: 0, data: { error: 'This action is not available here.' } };
    var def = matched.def;
    var captures = matched.captures.map(function (x) { return decodeURIComponent(x); });
    var args = def.args(captures, body, new URLSearchParams(matched.query));
    try {
      var data = await app.callTool(def.tool, args);
      if (def.shape) data = def.shape(data || {}, captures);
      var summarize = MODEL_CONTEXT_SUMMARY[def.tool];
      if (summarize) app.updateModelContext(summarize(args)).catch(function () {});
      return { ok: true, status: def.successStatus, data: data };
    } catch (e) {
      var parsed = parseToolError(e);
      return { ok: false, status: parsed.status, data: { error: parsed.error, code: parsed.code } };
    }
  }
  function isSignedOut() { return false; }

  // --- in-frame routing -------------------------------------------------
  var IN_FRAME_VIEWS = { overview: 1, people: 1, judging: 1 };
  // VIEW_ORDER/VIEW_LABELS back the view switcher (addViewSwitcher, below):
  // the one-button Overview redesign (teams-redesign branch) removed every
  // in-frame link Overview used to carry into People or Judging ("Sign-up
  // questions", "Set up judging" -- both used to be `<a href="#v=...">`,
  // now a confirm-driven stage-change button that stays on Overview). With
  // no organic link left anywhere in the three reused screens (People and
  // Judging never linked to each other either -- see the click-handler
  // comment below), an organiser working from chat would otherwise have no
  // way to reach People or Judging without the model reopening the view
  // with a fresh hack_show_organiser call. This switcher is frame-level
  // chrome, not part of any reused screen, so it survives regardless of
  // what a given screen's own render() does with `main`.
  var VIEW_ORDER = ['overview', 'people', 'judging'];
  var VIEW_LABELS = { overview: 'Home', people: 'People', judging: 'Judging' };
  var root = document.getElementById('app');
  var main = root;
  // history is a tiny back-stack of {view, params}, pushed on every normal
  // navigation and popped by goBack() -- same purpose as the judge app's:
  // none of these three screens have a Back control of their own (that
  // normally comes from the shell this frame leaves out), so switching
  // People -> Judging and back has to actually return to People, not just
  // bounce to Overview.
  var state = { slug: '', orgData: null, view: '', params: {}, history: [] };
  // renderGeneration is the same "superseded navigation" guard as the real
  // app.js's own `turn === generation` (nav.js/app.js, see that file's
  // comment): bumped once per renderView() call, captured by ctxFor, so
  // organiser-overview.js's own `if (!ctx.alive()) return` after its async
  // /people and /applications fetch correctly aborts if a newer navigation
  // (another renderView() call) started before that fetch resolved.
  var renderGeneration = 0;
  function paramsObj(map) {
    return { get: function (key) { return Object.prototype.hasOwnProperty.call(map, key) ? map[key] : ''; } };
  }
  function ctxFor(view, params, generation) {
    return {
      main: main,
      api: { api: api, isSignedOut: isSignedOut },
      ui: ui,
      event: state.orgData || {},
      // ctx.me is GET E's me, when it carries one.
      me: Object.assign({ username: 'me', id: '', display_name: '' }, state.orgData && state.orgData.me),
      params: paramsObj(params || {}),
      alive: function () { return generation === renderGeneration; },
      // SIM-341: no announcements route here, so organiser-overview.js skips
      // its "Tell participants?" dialog; the AI app offers it instead.
      noAnnounce: true,
      refresh: function () { return renderView(state.view, state.params, { replace: true }); },
      go: function (path) {
        var q = (path.split('?')[1] || '');
        var parts = {};
        q.split('&').forEach(function (pair) {
          if (!pair) return;
          var kv = pair.split('=');
          parts[decodeURIComponent(kv[0])] = decodeURIComponent(kv[1] || '');
        });
        renderView(parts.s || view, parts);
      }
    };
  }
  function showError(message) {
    main.innerHTML = '';
    var note = document.createElement('div');
    note.className = 'note bad';
    note.setAttribute('role', 'alert');
    note.textContent = message;
    main.append(note);
  }
  // Builds the ctx.event shape from one hack_show_organiser answer ({slug,
  // view, event: GET E's answer}), with the website's names the screens use
  // (title, submission_deadline) -- shared by refreshEvent and the
  // bootstrap tool-result handler below, so the two never drift.
  function buildOrgData(data) {
    var view = data.event || {};
    var ev = Object.assign({ slug: data.slug }, view.event || {});
    if (ev.title === undefined) ev.title = ev.name;
    if (ev.submission_deadline === undefined) ev.submission_deadline = ev.deadline;
    return Object.assign({ role: 'organiser', can: {}, organiser: {}, me: {} }, view, {
      event: ev,
      needs_you: ('needs_you' in view && view.needs_you) || [],
      admin_view: 'admin_view' in view && view.admin_view === true
    });
  }
  // Re-reads the event through hack_show_organiser itself, the same
  // pattern (and the same reason) as the judge app's refreshEvent: called
  // before every render (including ctx.refresh(), used after a stage
  // change, a new join/judge link or ending the event), so a frame left
  // open across another organiser's own change -- or this one's own write
  // -- never shows stale state.
  //
  // Returns {status: 'ok'|'stale'|'refused'|'superseded', message?}:
  // 'ok' -- state.orgData was updated from a fresh, authoritative read.
  // 'stale' -- the read failed transiently (network blip, timeout); the
  //   last known state.orgData, if any, is left in place rather than
  //   blanking the screen over a one-off failure.
  // 'refused' -- the read failed with an AUTHORITATIVE refusal (401/403/
  //   404: no longer a member, the event is gone, the connection expired)
  //   -- state.orgData is cleared, since continuing to show old counts,
  //   links and write controls for an event the organiser no longer has
  //   would be actively misleading, not merely stale (Codex review
  //   finding 2, SIM-344 phase 2).
  // 'superseded' -- generation or slug no longer match what this call
  //   started with: a newer navigation (possibly a fresh hack_show_
  //   organiser open for a DIFFERENT event, which updates state.slug
  //   before this one's response arrives) already owns the frame, so this
  //   result must never be committed to state.orgData at all, not even to
  //   discard it as a refusal (Codex review finding 3, SIM-344 phase 2).
  async function refreshEvent(view, generation) {
    var expectedSlug = state.slug;
    var superseded = function () { return generation !== renderGeneration || state.slug !== expectedSlug; };
    try {
      var toolView = IN_FRAME_VIEWS[view] ? view : 'overview';
      var data = await app.callTool('hack_show_organiser', { view: toolView, slug: expectedSlug });
      if (superseded()) return { status: 'superseded' };
      if (!data) return { status: 'stale' };
      state.orgData = buildOrgData(data);
      return { status: 'ok' };
    } catch (e) {
      if (superseded()) return { status: 'superseded' };
      var parsed = parseToolError(e);
      if (parsed.status === 401 || parsed.status === 403 || parsed.status === 404 || parsed.status === 410) {
        state.orgData = null;
        return { status: 'refused', message: parsed.error || 'This event is no longer available.' };
      }
      return { status: 'stale' };
    }
  }
  async function renderView(view, params, opts) {
    opts = opts || {};
    if (!IN_FRAME_VIEWS[view]) view = 'overview';
    var generation = ++renderGeneration;
    if (!opts.replace && state.view && state.view !== view) {
      state.history.push({ view: state.view, params: state.params });
    }
    state.view = view; state.params = params || {};
    if (!opts.skipRefresh) {
      var refreshed = await refreshEvent(view, generation);
      if (refreshed.status === 'superseded' || generation !== renderGeneration) return;
      if (refreshed.status === 'refused') { showError(refreshed.message || 'Could not load this event. Ask the model to reopen the organiser view.'); return; }
      if (!state.orgData) { showError('Could not load this event. Ask the model to reopen the organiser view.'); return; }
    } else if (!state.orgData) {
      showError('Could not load this event. Ask the model to reopen the organiser view.'); return;
    }
      var guidance = await api('GET', '/v1/hack/events/' + encodeURIComponent(state.slug) + '/checklist');
      if (generation !== renderGeneration) return;
      if (guidance.ok && guidance.data.checklist) {
        state.orgData.checklist = guidance.data.checklist;
        // The card has a separate origin, so website-relative checklist links need the event origin.
        var links = (state.orgData.checklist.items || []).concat([state.orgData.checklist.next]).filter(Boolean);
        links.forEach(function (item) { if (item.link && item.link.href && item.link.href.startsWith('/')) item.link.href = window.__hackOrgOrigin + item.link.href; });
      }
    var screen = screens[view];
    if (!screen) { showError('That view is not available.'); return; }
    try {
      await screen.render(ctxFor(view, state.params, generation));
    } catch (e) {
      // A superseded render must never stomp whatever newer screen
      // already owns `main` with an error note of its own (Codex review
      // finding 4, SIM-344 phase 2): the unconditional catch used to do
      // exactly that when a stale People or Judging render, left running
      // past a newer navigation, queried an element the newer screen had
      // already removed and threw.
      if (generation !== renderGeneration) return;
      showError('Something went wrong showing this view. Try again.');
      return;
    }
    if (generation !== renderGeneration) return;
    if (state.history.length) addBackControl();
    addViewSwitcher();
  }
  function goBack() {
    var prev = state.history.pop();
    if (!prev) { renderView('overview', {}, { replace: true }); return; }
    renderView(prev.view, prev.params, { replace: true });
  }
  function addBackControl() {
    if (main.querySelector('[data-app-back]')) return;
    var back = document.createElement('button');
    back.type = 'button';
    back.className = 'btn sm';
    back.setAttribute('data-app-back', '');
    back.style.marginBottom = '14px';
    back.textContent = '‹ Back';
    back.addEventListener('click', goBack);
    main.insertBefore(back, main.firstChild);
  }
  // addViewSwitcher: always present (not gated on history, unlike Back),
  // since it is the organiser's only way into People or Judging now that
  // Overview carries no in-frame link to either -- see VIEW_ORDER's own
  // comment above. Re-added after every render() (each screen replaces
  // `main.innerHTML` wholesale, same reason addBackControl re-adds itself
  // every time), inserted above Back so the fixed "jump anywhere" row
  // always sits above the "go back one step" control.
  function addViewSwitcher() {
    if (main.querySelector('[data-app-view-switcher]')) return;
    var nav = document.createElement('nav');
    nav.setAttribute('data-app-view-switcher', '');
    nav.setAttribute('aria-label', 'Organiser app views');
    nav.style.display = 'flex';
    nav.style.gap = '8px';
    nav.style.marginBottom = '14px';
    VIEW_ORDER.forEach(function (v) {
      var btn = document.createElement('button');
      btn.type = 'button';
      var current = v === state.view;
      btn.className = 'btn sm' + (current ? ' primary' : '');
      btn.setAttribute('data-app-view', v);
      if (current) btn.setAttribute('aria-current', 'page');
      btn.textContent = VIEW_LABELS[v];
      btn.addEventListener('click', function () { if (v !== state.view) renderView(v, {}); });
      nav.appendChild(btn);
    });
    main.insertBefore(nav, main.firstChild);
  }
  // A legacy in-frame Sign-up link now opens its canonical Settings section.
  function openPeopleSignup() {
    app.openLink(window.__HACKO.resolve('o.signup', state.slug).href).catch(function () {});
  }
  // Same-role in-frame links, generalised past the judge app's narrower
  // version: an organiser-only hostless URL our own frame/organiser-nav.js
  // builds (nav.js's own href() shape, nothing this frame renders on its
  // own), a site-relative path a reused screen builds BY HAND rather than
  // through href() (organiser-judging.js's own "Score as a judge" link,
  // literally '/e/<slug>/judge'), and a plain https: link (every
  // target="_blank" external link these screens build, e.g. "Open public
  // page") all have to leave this sandboxed frame through the host's own
  // ui/open-link rather than attempt a real navigation the frame has no
  // top-navigation permission for in the first place (Codex review
  // pattern from the judge app, SIM-344).
  document.addEventListener('click', function (e) {
    var a = e.target.closest('a[href]');
    if (!a) return;
    var href = a.getAttribute('href');
    if (href.indexOf('#v=') === 0) {
      e.preventDefault();
      var rest = href.slice(3);
      var hashIdx = rest.indexOf('#');
      var view = hashIdx === -1 ? rest : rest.slice(0, hashIdx);
      var extra = hashIdx === -1 ? '' : rest.slice(hashIdx + 1);
      if (view === 'people' && extra === 'signup') { openPeopleSignup(); return; }
      renderView(view, {});
      return;
    }
    if (/^https:\/\//i.test(href)) { e.preventDefault(); app.openLink(href).catch(function () {}); return; }
    if (href.charAt(0) === '/') { e.preventDefault(); app.openLink(window.__hackOrgOrigin + href).catch(function () {}); return; }
  });

  // --- bootstrap ----------------------------------------------------
  app.on('tool-cancelled', function () { main = app.resetCard(root); showError('Loading was cancelled. Try again from the chat.'); });
  app.on('tool-result', function (result) {
    if (result.isError) { main = app.resetCard(root); showError((result.content && result.content[0] && result.content[0].text) || 'Could not open this view.'); return; }
    var data = result.structuredContent || {};
    state.slug = data.slug || '';
    state.history = [];
    state.orgData = buildOrgData(data);
    // replace: true, skipRefresh: true -- this is a fresh open (the model
    // called hack_show_organiser again), not an in-frame navigation, so it
    // must not refresh-then-overwrite the event it just received, and must
    // not push the previous view onto history.
    app.displayCard(root, state.orgData.event.title || state.slug, (data.event.next_step || {}).label || ('Event stage: ' + state.orgData.event.stage), function (workspace) { main = workspace; renderView(data.view || 'overview', {}, { replace: true, skipRefresh: true }); });
  });
  app.start().catch(function () { showError('Could not connect. Use the chat to try again.'); });
})();
