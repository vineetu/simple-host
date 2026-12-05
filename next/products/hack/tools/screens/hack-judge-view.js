// Hand-written glue between the host bridge (apps/bridge.js) and the
// bundled judge screens (hack-judge-bundle.js). Not
// generated: this is the MCP-specific adapter, the same role my-sites.js
// and passcode.js play for the other apps.
//
// It gives each screen's render(ctx) a ctx shaped like the real website's
// (main, api, ui, event, params, go), with api() backed by tools/call
// instead of fetch -- the frame holds no credential and the CSP's
// connectDomains is empty, so there is no other way for a screen to read
// or change anything. The route table below maps each REST path and
// method the judge screens call to the Simple Hack tool that does the same
// thing (the very tools a person's AI calls: the screen adds no powers);
// tools/screens_test.go checks every tool named here is in the table.
(function () {
  'use strict';
  var screens = window.__HACKJ.screens;
  var ui = window.__HACKJ.ui;

  // --- judge-scoped wrapper around the bridge --------------------------
  // Every tool this app ever has a reason to call, by name. This does NOT
  // stop an attacker-injected script element or an onerror= handler --
  // the nonce CSP (hack-judge.html's script-src 'nonce-...') is the
  // control that actually holds against that, since injected code runs
  // outside this bundle's own nonced script block and cannot execute at
  // all. What this narrows is code that DOES already run inside this
  // bundle: a bug in this file, or a future edit to a reused screen,
  // reaching a tool this connection's role might otherwise be allowed to
  // call (hack_set_event_stage, hack_publish_results, anything from the
  // organiser or participant surfaces) (Grok security review finding 3,
  // SIM-344 phase 2, correcting this comment's earlier overstatement). The
  // server is the real backstop regardless (every REST call is
  // independently role- and membership-checked no matter which tool name
  // reached it); this is defence in depth, not the security boundary.
  // Also caps concurrent calls at 4 and serialises writes (plan section
  // 6): a judge tapping several score chips in a burst must not let a
  // later tap's save overtake an earlier one.
  //
  var JUDGE_TOOLS = {
    hack_show_judge: 1, hack_preview_link: 1, hack_accept_link: 1, hack_get_event: 1,
    hack_get_entry_screenshot: 1, hack_get_judge_queue: 1, hack_get_rubric: 1, hack_score_team: 1, hack_set_conflict: 1
  };
  var WRITE_TOOLS = { hack_accept_link: 1, hack_score_team: 1, hack_set_conflict: 1 };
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
  // Shared by both bridge entry points below: the allowlist, concurrency
  // cap and write-serialisation apply the same way regardless of which
  // one a caller used -- callToolResult (used only by refreshEvent, to
  // reach a result's _meta) is exactly as capable of calling an arbitrary
  // tool as callTool is, so it gets exactly the same gate.
  function guardedCall(name, args, invoke) {
    if (!JUDGE_TOOLS[name]) return Promise.reject(new Error(name + ' is not a tool the judge app calls'));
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
  // args builds the tool's arguments from the path's captures and the body
  // the screen sent; shape, when set, turns the tool's answer into the one
  // the screen reads. A read with no tool of its own (one team's scores, my
  // conflicts) is cut from hack_get_judge_queue's answer, which holds both.
  function route(method, pattern, tool, args, shape, successStatus) {
    return { method: method, re: new RegExp('^' + pattern + '$'), tool: tool, args: args, shape: shape || null, successStatus: successStatus || 200 };
  }
  var SEG = '([^/]+)';
  var E = '/v1/hack/events/' + SEG;
  // The queue and entry screens share a website card shape: unpack the entry
  // fields, decode its tools list, resolve the track slug and adapt evidence links.
  function judgeQueue(data) {
    var tracks = state.event && state.event.tracks || [];
    return Object.assign({}, data, { queue: (data.queue || []).map(function (row) {
      var fields = row.fields || {}, evidence = row.evidence || {};
      var tools = fields.tools ? JSON.parse(fields.tools) : [];
      return Object.assign({}, fields, row, {
        tagline: row.one_line, tools: tools || [],
        track: tracks.find(function (t) { return t.slug === row.track; }),
        video: evidence.video_url ? { url: evidence.video_url } : null,
        code_url: evidence.code_url
      });
    }) });
  }
  function points(list) {
    var out = {};
    (list || []).forEach(function (s) { if (s && s.criterion_id) out[s.criterion_id] = s.points; });
    return out;
  }
  var routes = [
    // The invite screen reads event facts at the top level and prints the organiser byline verbatim.
    route('GET', '/v1/hack/judge/' + SEG, 'hack_preview_link', function (c) { return { kind: 'judge', code: c[0] }; },
      function (d) { var ev = d.event || {}; return Object.assign({ slug: ev.slug, title: ev.title || ev.name }, d, { organiser_name: d.organiser_name ? "Organised by " + d.organiser_name : "" }); }),
    route('POST', '/v1/hack/judge/' + SEG, 'hack_accept_link', function (c, b) { return { kind: 'judge', code: c[0], accept_coc: !!(b && b.accept_coc) }; },
      function (d) { var ev = d.event || {}; return Object.assign({ slug: ev.slug }, d); }),
    route('GET', E + '/judge/queue', 'hack_get_judge_queue', function (c) { return { slug: c[0] }; }, judgeQueue),
    route('GET', E + '/teams/' + SEG + '/screenshot', 'hack_get_entry_screenshot', function (c) { return { slug: c[0], team: c[1] }; }),
    route('GET', E + '/rubric', 'hack_get_rubric', function (c) { return { slug: c[0] }; }),
    route('GET', E, 'hack_get_event', function (c) { return { slug: c[0] }; }),
    route('GET', E + '/judge/scores/' + SEG, 'hack_get_judge_queue', function (c) { return { slug: c[0] }; }, function (d, c) {
      var mine = (d.scores || []).filter(function (s) { return s.team_id === c[1]; })[0];
      return mine || { team_id: c[1], scores: [], comment: '' };
    }),
    route('PUT', E + '/judge/scores/' + SEG, 'hack_score_team', function (c, b) {
      var args = { slug: c[0], team: c[1], points: points(b && b.scores) };
      if (b && Object.prototype.hasOwnProperty.call(b, 'comment')) args.comment = b.comment;
      return args;
    }),
    route('GET', E + '/conflicts', 'hack_get_judge_queue', function (c) { return { slug: c[0] }; }, function (d) { return { conflicts: d.conflicts || [] }; }),
    route('POST', E + '/conflicts', 'hack_set_conflict', function (c, b) { return { slug: c[0], team: (b && b.team_id) || '', on: true }; }),
    route('DELETE', E + '/conflicts/' + SEG, 'hack_set_conflict', function (c) { return { slug: c[0], team: c[1], on: false }; }, null, 204)
  ];

  function matchRoute(method, path) {
    var clean = path.split('?')[0];
    for (var i = 0; i < routes.length; i++) {
      if (routes[i].method !== method) continue;
      var m = routes[i].re.exec(clean);
      if (m) return { def: routes[i], captures: m.slice(1) };
    }
    return null;
  }

  // A refusal reaches here as the tool result's one text, "code: fix" (the
  // platform's form); the status is not carried.
  function parseToolError(err) {
    var msg = ((err && err.message) || 'Something went wrong.').split('\n')[0];
    var m = /^([a-z0-9_]+): (.*)$/.exec(msg);
    return { status: 0, code: m ? m[1] : '', error: (m ? m[2] : msg) || 'Something went wrong.' };
  }

  // After a write, the model is told what happened in one line this glue
  // writes itself -- never the raw participant text (a team name, an
  // entry's title) the action touched, both because app-only visibility
  // does not keep that text out of model context once it is repeated
  // there (INTENT) and because a hostile team/entry string otherwise
  // becomes a prompt-injection path straight into the organiser's or
  // judge's chat (plan section 6).
  var MODEL_CONTEXT_SUMMARY = {
    hack_accept_link: function () { return 'Accepted the judge invitation.'; },
    hack_score_team: function (args) {
      var n = Object.keys(args.points || {}).length;
      return n ? 'Saved ' + n + ' criterion score' + (n === 1 ? '' : 's') + ' for an entry.' : 'Saved a comment for an entry.';
    },
    hack_set_conflict: function (args) { return args.on ? 'Declared a conflict with a team; this judge will not score it.' : 'Removed a conflict; that team can be scored again.'; }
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
    var args = def.args(captures, body);
    try {
      var data = await app.callTool(def.tool, args);
      if (def.shape) data = def.shape(data || {}, captures);
      // The website supplies public-judge with its membership list. The
      // frame has no shell/list loader, so check the previewed event here.
      if (def.tool === 'hack_preview_link' && data.slug) {
        var membership = await getEvent(data.slug);
        state.memberships.splice(0, state.memberships.length);
        if (membership.ok) state.memberships.push({ slug: data.slug });
      }
      var summarize = MODEL_CONTEXT_SUMMARY[def.tool];
      if (summarize) app.updateModelContext(summarize(args)).catch(function () {});
      return { ok: true, status: def.successStatus, data: data };
    } catch (e) {
      var parsed = parseToolError(e);
      return { ok: false, status: parsed.status, data: { error: parsed.error, code: parsed.code } };
    }
  }
  function isSignedOut() { return false; }
  // Used only by public-judge.js's "already a member?" check (the single
  // call site in this app), which reads just .ok and .data.role -- never
  // .data.organiser, which hack_get_event's own output includes only when
  // the caller is ALSO that event's organiser (Grok security review,
  // SIM-344: a co-organiser previewing their own judge invite must not
  // have their event's join_code/judge_code pulled into this frame just
  // to check membership). Stripped here rather than left for the screen
  // not to read, since the data would otherwise sit in this frame's JS
  // heap regardless of whether anything used it.
  function getEvent(slug) {
    return api('GET', '/v1/hack/events/' + encodeURIComponent(slug)).then(function (r) {
      if (r.ok && r.data && r.data.organiser) {
        var data = Object.assign({}, r.data);
        delete data.organiser;
        return { ok: r.ok, status: r.status, data: data };
      }
      return r;
    });
  }

  // showImage/fetchBinary in the real ui.js read bytes over fetch with the
  // API key header -- no network at all reaches this frame. The judge
  // screenshot tool already returns base64 bytes directly; this shadows
  // just that one export, over the bundle's otherwise-untouched ui module.
  // content_type is checked against a fixed whitelist (Grok security
  // review, SIM-344) before it is trusted as the type half of a data: URL
  // -- the server already only accepts these three on upload (see
  // memberScreenshotTool's own description), so this is defence in depth,
  // not a behaviour change for a legitimate screenshot.
  var ALLOWED_IMAGE_TYPES = { 'image/png': 1, 'image/jpeg': 1, 'image/webp': 1 };
  var uiShim = Object.assign({}, ui, {
    showImage: async function (ctx, img, path) {
      var r = await api('GET', path);
      if (!r.ok || !r.data || !r.data.content_base64 || !ALLOWED_IMAGE_TYPES[r.data.content_type]) { img.hidden = true; return; }
      img.src = 'data:' + r.data.content_type + ';base64,' + r.data.content_base64;
      img.hidden = false;
    }
  });

  // --- in-frame routing -------------------------------------------------
  // The reused screens' own links (judge-queue.js's hand-built scoreHref,
  // and every href('judge', slug, <section>) call) use the website's
  // section names -- home, queue, scoring, rubric -- not this frame's
  // four view keys (invite, queue, score, rubric; there is no "home"
  // view here, see hack_apps.go's hack_show_judge). Normalized once,
  // here, rather than in both the stub and the click handler.
  var VIEW_ALIAS = { scoring: 'score', home: 'queue' };
  function normalizeView(view) { return VIEW_ALIAS[view] || view; }
  var root = document.getElementById('app');
  var main = root;
  // history is a tiny back-stack of {view, params}, pushed on every normal
  // navigation and popped by goBack() (wired to the rubric's own Back
  // control -- the reused judge-rubric.js screen has no return link of its
  // own; on the website that comes from the shell this frame leaves out).
  // Not persisted anywhere, not shown to the model: purely so "What do the
  // scores mean?" from a team's scoring screen can return to that same
  // team (Codex review, SIM-344).
  var state = { slug: '', event: null, view: '', params: {}, history: [], memberships: [] };
  function paramsObj(map) {
    return { get: function (key) { return Object.prototype.hasOwnProperty.call(map, key) ? map[key] : ''; } };
  }
  function ctxFor(view, params) {
    return {
      main: main,
      alive: function () { return state.view === view && state.params === params && app.hostContext.displayMode === 'fullscreen'; },
      refresh: function () { return renderView(view, params); },
      api: { api: api, isSignedOut: isSignedOut, getEvent: getEvent },
      ui: uiShim,
      event: { event: state.event },
      events: state.memberships,
      // The invite needs a signed-in marker. The preview supplies the caller's actual account_name.
      me: { username: 'me', display_name: '' },
      params: paramsObj(params || {}),
      // This frame's own CSP is frame-src 'none': judge-scoring.js shows the
      // entry's video and website as links here, never as embeds.
      noFrames: true,
      go: function (path) {
        var q = (path.split('?')[1] || '');
        var parts = {};
        q.split('&').forEach(function (pair) {
          if (!pair) return;
          var kv = pair.split('=');
          parts[decodeURIComponent(kv[0])] = decodeURIComponent(kv[1] || '');
        });
        renderView(normalizeView(parts.s || view), parts);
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
  // eventOf is the event the screens read, from hack_show_judge's answer:
  // GET E's event with the website's names the screens use (title,
  // submission_deadline). Older event payloads take scoring_open from the queue.
  function eventOf(data) {
    var view = (data && data.event) || {};
    var ev = Object.assign({ slug: data.slug }, view.event || view);
    if (ev.title === undefined) ev.title = ev.name;
    if (ev.submission_deadline === undefined) ev.submission_deadline = ev.deadline;
    if (ev.scoring_open === undefined && data.queue && data.queue.scoring_open !== undefined) ev.scoring_open = data.queue.scoring_open;
    return ev;
  }
  // Re-reads the event through hack_show_judge before every event-backed
  // render: a judge's frame can sit open across an organiser moving the
  // stage or publishing results. On a failure it keeps the last state.
  async function refreshEvent(view, params) {
    try {
      var args = { slug: state.slug };
      if (params && params.team) args.team = params.team;
      var data = await app.callTool('hack_show_judge', args);
      if (data && data.event) state.event = eventOf(data);
      return true;
    } catch (e) {
      return !!state.event; // keep showing the last known state if we have one
    }
  }
  async function renderView(view, params, opts) {
    view = normalizeView(view);
    opts = opts || {};
    if (!opts.replace && state.view && state.view !== view) {
      state.history.push({ view: state.view, params: state.params });
    }
    state.view = view; state.params = params || {};
    if (view !== 'invite' && !opts.skipRefresh) {
      var fresh = await refreshEvent(view, state.params);
      if (!fresh || !state.event) { showError('Could not load this event. Ask the model to reopen the judge view.'); return; }
    } else if (view !== 'invite' && !state.event) {
      showError('Could not load this event. Ask the model to reopen the judge view.'); return;
    }
    var screen = screens[view];
    if (!screen) { showError('That view is not available.'); return; }
    try {
      await screen.render(ctxFor(view, state.params));
    } catch (e) {
      showError('Something went wrong showing this view. Try again.');
      return;
    }
    if (view === 'rubric') addBackControl();
  }
  function goBack() {
    var prev = state.history.pop();
    if (!prev) { renderView('queue', {}, { replace: true }); return; }
    renderView(prev.view, prev.params, { replace: true });
  }
  function addBackControl() {
    if (!state.history.length || main.querySelector('[data-app-back]')) return;
    var back = document.createElement('button');
    back.type = 'button';
    back.className = 'btn sm';
    back.setAttribute('data-app-back', '');
    back.style.marginBottom = '14px';
    back.textContent = '‹ Back';
    back.addEventListener('click', goBack);
    main.insertBefore(back, main.firstChild);
  }
  // Called by public-judge.js's accept-invite handler through the
  // platform adapter (products/hack/mcp/apps/frame/platform.js's
  // judgeJoined):
  // the website's own success path is
  // `location.assign('/e/<slug>/judge')`, a real page navigation this
  // sandboxed frame cannot make (no allow-top-navigation) and should not
  // even if it could -- it would drop the judge out of the app they just
  // joined through, onto a 404 on this frame's own throwaway serving
  // origin (Codex review, SIM-344). This is the same hand-off
  // __hackJudgeJoined / the judge-path click handler below both use:
  // adopt the slug, then open its queue for real, in-frame.
  window.__hackJudgeJoined = function (slug) {
    state.slug = slug;
    renderView('queue', {});
  };
  // Same-role in-frame links. Three shapes reach here: href() above (the
  // nav.js stand-in) returns '#v=<view>' for every link it builds; but
  // judge-scoring.js's own "Score this team" link in judge-queue.js, and
  // public-judge.js's "Open it" (already a member) link, are both literal
  // `/e/<slug>/judge[?s=<view>&team=<id>]` paths, built by hand rather
  // than through href() -- the real app's app.js (left out of this frame;
  // see the file header) is what catches those normally, by intercepting
  // every same-document link, not just ones it built itself. This does
  // the same, narrowly: any href matching the judge app's own path shape
  // is treated as an in-frame view switch too, resolving the slug from
  // the link itself (Codex review, SIM-344: "Open it" used to fall back
  // to whatever view was already showing -- the invite -- since it carries
  // no ?s= at all, and that view's own cached event was never set in the
  // first place). Anything else (an external https: link, a target=_blank
  // new tab) is left alone.
  var JUDGE_PATH_RE = /^\/e\/([^/]+)\/judge(?:\?(.*))?$/;
  document.addEventListener('click', function (e) {
    var a = e.target.closest('a[href]');
    if (!a) return;
    var href = a.getAttribute('href');
    // newTabLink() (screens/_judge-util.js) always builds https: links
    // this way: the team's site, a video or code URL, every one of them
    // typed by a participant. A sandboxed frame without allow-popups
    // cannot open a real new tab at all, so these go through the host's
    // own ui/open-link instead, which shows the destination before
    // leaving (plan section 6, "Links").
    if (a.target === '_blank') {
      e.preventDefault();
      if (/^https:\/\//i.test(href)) app.openLink(href).catch(function () {});
      return;
    }
    if (href.indexOf('#v=') === 0) {
      e.preventDefault();
      renderView(href.slice(3), {});
      return;
    }
    var m = JUDGE_PATH_RE.exec(href);
    if (!m) return;
    e.preventDefault();
    var slug = decodeURIComponent(m[1]);
    var parts = {};
    (m[2] || '').split('&').forEach(function (pair) {
      if (!pair) return;
      var kv = pair.split('=');
      parts[decodeURIComponent(kv[0])] = decodeURIComponent(kv[1] || '');
    });
    state.slug = slug;
    renderView(parts.s || 'queue', parts);
  });

  // --- bootstrap ----------------------------------------------------
  app.on('tool-cancelled', function () { main = app.resetCard(root); showError('Loading was cancelled. Try again from the chat.'); });
  app.on('tool-result', function (result) {
    if (result.isError) { main = app.resetCard(root); showError((result.content && result.content[0] && result.content[0].text) || 'Could not open this view.'); return; }
    var data = result.structuredContent || {};
    state.slug = data.slug || '';
    state.event = data.event ? eventOf(data) : null;
    state.history = [];
    var params = {};
    var team = data.view === 'score' ? data.team : '';
    if (team) {
      var selected = ((data.queue && data.queue.queue) || []).find(function (row) {
        return row.team_id === data.team || (row.team && row.team.slug === data.team);
      });
      if (!selected) { main = app.resetCard(root); showError('This team is unavailable in your judging queue.'); return; }
      params.team = selected.team_id;
    }
    // replace: true -- this is a fresh open (the model called
    // hack_show_judge again), not an in-frame navigation.
    app.displayCard(root, (state.event && state.event.title) || state.slug, team ? 'Requested team: ' + team : ((data.queue && data.queue.left) || 0) + ' teams left to score.', function (workspace) { main = workspace; renderView(data.view || 'queue', params, { replace: true, skipRefresh: true }); });
  });
  app.start().catch(function () { showError('Could not connect. Use the chat to try again.'); });
})();
