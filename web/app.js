const $ = (sel) => document.querySelector(sel);

const state = {
  user: "",
  tab: "dashboard",
  lastId: 0,
  rows: [],
  filter: "",
  rulesLoaded: false,
  feedsLoaded: false,
};

async function api(url, opts) {
  const r = await fetch(url, Object.assign({ credentials: "same-origin" }, opts));
  const text = await r.text();
  let data = null;
  try { data = text ? JSON.parse(text) : null; } catch { data = { error: text }; }
  if (r.status === 401 && url !== "/api/login" && url !== "/api/me") {
    showLogin();
    throw new Error("não autenticado");
  }
  if (!r.ok) {
    throw new Error((data && data.error) || text || r.statusText);
  }
  return data;
}

function fmt(n) {
  return new Intl.NumberFormat("pt-BR").format(n || 0);
}

// Escapa dados que vêm de consultas DNS / feeds antes de ir para innerHTML.
// O qname é controlado por qualquer dispositivo da LAN; sem isto, um nome de
// consulta com HTML executa no painel do admin (XSS armazenado).
function esc(s) {
  return String(s == null ? "" : s).replace(/[&<>"']/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[c]));
}

function ago(ts) {
  if (!ts) return "ainda não sincronizado";
  const s = Math.max(0, Math.floor(Date.now() / 1000 - ts));
  if (s < 60) return "há segundos";
  if (s < 3600) return "há " + Math.floor(s / 60) + " min";
  if (s < 86400) return "há " + Math.floor(s / 3600) + " h";
  return "há " + Math.floor(s / 86400) + " d";
}

function reason(e) {
  if (e.action === "blocked_ip") return e.detail ? "IP " + e.detail : "IP na lista";
  if (e.detail) return "CNAME " + e.detail;
  return "domínio";
}

function showLogin() {
  $("#screen-login").hidden = false;
  $("#screen-app").hidden = true;
  state.user = "";
}

function showApp(user) {
  state.user = user || "admin";
  $("#account-user").textContent = state.user;
  $("#screen-login").hidden = true;
  $("#screen-app").hidden = false;
}

function logRows(rows) {
  return rows.map((e) => {
    const t = new Date(e.ts).toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
    return `<tr>
      <td class="mono">${esc(t)}</td>
      <td class="mono">${esc(e.client || "—")}</td>
      <td class="mono">${esc(e.qname)}</td>
      <td class="reason">${esc(reason(e))}</td>
      <td><button type="button" class="ghost" data-allow="${esc(e.qname)}">liberar</button></td>
    </tr>`;
  }).join("");
}

function renderLog() {
  const q = state.filter.trim().toLowerCase();
  const rows = q
    ? state.rows.filter((e) => (e.qname + " " + (e.client || "")).toLowerCase().includes(q))
    : state.rows;
  $("#empty").hidden = rows.length > 0;
  $("#log").innerHTML = logRows(rows);
}

function renderTop(el, top) {
  if (!top || !top.length) {
    el.innerHTML = "<li><span>sem dados ainda</span></li>";
    return;
  }
  el.innerHTML = top.map((r) => `<li><span>${esc(r.name)}</span><b>${fmt(r.count)}</b></li>`).join("");
}

function uptimeLabel(s) {
  s = s || 0;
  if (s < 60) return s + "s ligado";
  if (s < 3600) return Math.floor(s / 60) + " min ligado";
  return Math.floor(s / 3600) + "h ligado";
}

function renderMetrics(data) {
  const snap = data.snapshot || {};
  const blocked = (snap.blocked_domain || 0) + (snap.blocked_ip || 0);
  const q = snap.queries || 0;
  const pct = q ? Math.round((blocked / q) * 100) : 0;
  const feeds = data.feeds || 0;
  $("#metrics").textContent =
    `${fmt(blocked)} bloqueadas · ${fmt(q)} consultas · ${pct}% recusadas · ${fmt(snap.domain_rules)} domínios na lista · ${uptimeLabel(data.uptime_s)}`;
  $("#stat-queries").textContent = fmt(q);
  $("#stat-qrate").textContent = data.uptime_s ? "~" + fmt(Math.round(q / Math.max(data.uptime_s / 3600, 0.1))) + "/h" : "";
  $("#stat-blocked").textContent = fmt(blocked);
  $("#stat-pct").textContent = pct + "%";
  $("#stat-domains").textContent = fmt(snap.domain_rules);
  $("#stat-feeds").textContent = feeds + (feeds === 1 ? " feed" : " feeds");
  $("#stat-clients").textContent = fmt(data.clients);
  $("#dash-log").innerHTML = logRows((data.blocked || []).slice().reverse().slice(0, 8)).replace(/<td><button[\s\S]*?<\/td>/g, "");
  renderTop($("#dash-top"), data.top);
}

async function poll() {
  if (document.hidden || !state.user) return;
  try {
    const data = await api("/api/overview?since=" + state.lastId);
    $("#health").innerHTML = `<span class="dot"></span>online · ${data.sink_mode}`;
    $("#health").className = "pill";
    $("#meta").textContent = data.listen?.dns || "";
    renderMetrics(data);
    const incoming = data.blocked || [];
    if (state.lastId === 0) {
      state.rows = incoming.slice().reverse();
    } else if (incoming.length) {
      state.rows = incoming.slice().reverse().concat(state.rows).slice(0, 200);
    }
    if (data.last_id) state.lastId = data.last_id;
    renderLog();
  } catch {
    if (state.user) {
      $("#health").innerHTML = `<span class="dot"></span>offline`;
      $("#health").className = "pill bad";
    }
  }
}

function ruleRow(value, kind, cidr) {
  const q = cidr ? `cidr=${encodeURIComponent(value)}` : `name=${encodeURIComponent(value)}`;
  const path = cidr ? "/api/lists/cidr" : (kind === "allow" ? "/api/lists/allow" : "/api/lists/block");
  const label = kind === "allow" ? "liberar" : "bloquear";
  return `<div class="rule">
    <span><span class="tag ${esc(kind)}">${esc(label)}</span> <span class="mono">${esc(value)}</span></span>
    <button data-path="${esc(path)}?${q}" type="button">remover</button>
  </div>`;
}

async function loadRules() {
  const lists = await api("/api/lists");
  const rows = [];
  for (const d of lists.domains || []) rows.push(ruleRow(d.name, d.kind, false));
  for (const c of lists.cidrs || []) rows.push(ruleRow(c.cidr, c.kind, true));
  $("#rules").innerHTML = rows.join("") || "<p class='hint'>nenhuma regra local</p>";
  $("#rules-count").textContent = rows.length + (rows.length === 1 ? " regra" : " regras");
  state.rulesLoaded = true;
}

function feedMeta(f) {
  if (f.last_error) return "erro: " + f.last_error;
  if (!f.last_sync) return "pendente · ainda não sincronizado";
  const unit = f.format === "cidr" ? "prefixos" : "domínios";
  return fmt(f.last_count) + " " + unit + " · " + ago(f.last_sync);
}

async function loadFeeds() {
  const data = await api("/api/feeds");
  const feeds = data.feeds || [];
  const active = feeds.filter((f) => f.enabled);
  $("#feeds-count").textContent = active.length + (active.length === 1 ? " ativo" : " ativos");
  $("#feeds").innerHTML = feeds.length
    ? feeds.map((f) => `<div class="feed">
        <div class="meta">
          <div class="name"><span>${esc(f.name)}</span><span class="tag">${esc(f.category)}</span><span class="tag">${esc(f.format)}</span></div>
          <span class="url mono">${esc(f.url)}</span>
          <span class="mono muted">${esc(feedMeta(f))}</span>
        </div>
        <button type="button" data-feed-id="${esc(f.id)}">remover</button>
      </div>`).join("")
    : "<p class='hint'>nenhum feed incorporado</p>";
  state.feedsLoaded = true;
}

function setTab(tab) {
  state.tab = tab;
  ["dashboard", "blocked", "rules", "feeds"].forEach((name) => {
    const view = $("#view-" + name);
    if (view) view.hidden = name !== tab;
  });
  document.querySelectorAll(".tablist [role=tab]").forEach((btn) => {
    btn.setAttribute("aria-selected", btn.dataset.tab === tab ? "true" : "false");
  });
  if (tab === "rules" && !state.rulesLoaded) loadRules().catch(() => {});
  if (tab === "feeds" && !state.feedsLoaded) loadFeeds().catch(() => {});
  if (tab === "blocked" || tab === "dashboard") poll();
}

async function boot() {
  try {
    const me = await api("/api/me");
    showApp(me.user);
    poll();
  } catch {
    showLogin();
  }
}

$("#login-form").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  const err = $("#login-error");
  err.hidden = true;
  try {
    const data = await api("/api/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        username: $("#login-user").value.trim(),
        password: $("#login-pass").value,
      }),
    });
    showApp(data.user);
    state.lastId = 0;
    state.rows = [];
    state.rulesLoaded = false;
    state.feedsLoaded = false;
    poll();
  } catch (e) {
    err.textContent = e.message;
    err.hidden = false;
  }
});

$("#toggle-pass").addEventListener("click", () => {
  const input = $("#login-pass");
  const hide = input.type === "password";
  input.type = hide ? "text" : "password";
  $("#toggle-pass").textContent = hide ? "ocultar" : "mostrar";
});

$("#logout").addEventListener("click", async () => {
  try { await api("/api/logout", { method: "POST" }); } catch {}
  showLogin();
});

$("#open-account").addEventListener("click", () => {
  $("#password-error").hidden = true;
  $("#password-ok").hidden = true;
  $("#account-dialog").showModal();
});
$("#close-account").addEventListener("click", () => $("#account-dialog").close());

$("#password-form").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  const err = $("#password-error");
  const ok = $("#password-ok");
  err.hidden = true;
  ok.hidden = true;
  const fd = new FormData(ev.target);
  try {
    await api("/api/password", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ current: fd.get("current"), next: fd.get("next") }),
    });
    ev.target.reset();
    ok.hidden = false;
  } catch (e) {
    err.textContent = e.message;
    err.hidden = false;
  }
});

document.querySelectorAll(".tablist [role=tab]").forEach((btn) => {
  btn.addEventListener("click", () => setTab(btn.dataset.tab));
});

$("#q").addEventListener("input", (ev) => {
  state.filter = ev.target.value;
  renderLog();
});

$("#log").addEventListener("click", async (ev) => {
  const btn = ev.target.closest("[data-allow]");
  if (!btn) return;
  btn.disabled = true;
  try {
    await api("/api/lists/allow", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: btn.dataset.allow, kind: "allow" }),
    });
    state.rulesLoaded = false;
  } catch (e) {
    btn.disabled = false;
    alert(e.message);
  }
});

$("#rules").addEventListener("click", async (ev) => {
  const btn = ev.target.closest("button[data-path]");
  if (!btn) return;
  await api(btn.dataset.path, { method: "DELETE" });
  loadRules();
});

$("#add-form").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  const err = $("#form-error");
  err.hidden = true;
  const fd = new FormData(ev.target);
  const kind = fd.get("kind");
  const value = String(fd.get("value") || "").trim();
  if (!value) return;
  let url = "/api/lists/block";
  let body = { name: value, kind: "block" };
  if (kind === "allow") {
    url = "/api/lists/allow";
    body = { name: value, kind: "allow" };
  } else if (kind === "cidr") {
    url = "/api/lists/cidr";
    body = { cidr: value, kind: "block" };
  }
  try {
    await api(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    ev.target.reset();
    ev.target.querySelector('input[name="kind"][value="block"]').checked = true;
    loadRules();
  } catch (e) {
    err.textContent = e.message;
    err.hidden = false;
  }
});

$("#reload").addEventListener("click", async () => {
  const btn = $("#reload");
  btn.disabled = true;
  try { await api("/api/reload", { method: "POST" }); }
  finally { btn.disabled = false; }
});

$("#feed-form").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  const err = $("#feed-error");
  err.hidden = true;
  const fd = new FormData(ev.target);
  try {
    await api("/api/feeds", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        name: fd.get("name"),
        url: fd.get("url"),
        format: fd.get("format"),
        category: fd.get("category"),
      }),
    });
    ev.target.reset();
    ev.target.querySelector('input[name="format"][value="hosts"]').checked = true;
    ev.target.querySelector('input[name="category"][value="malware"]').checked = true;
    await loadFeeds();
  } catch (e) {
    err.textContent = e.message;
    err.hidden = false;
  }
});

$("#feeds").addEventListener("click", async (ev) => {
  const btn = ev.target.closest("[data-feed-id]");
  if (!btn) return;
  await api("/api/feeds?id=" + encodeURIComponent(btn.dataset.feedId), { method: "DELETE" });
  loadFeeds();
});

$("#sync-feeds").addEventListener("click", async () => {
  const btn = $("#sync-feeds");
  btn.disabled = true;
  try {
    await api("/api/reload", { method: "POST" });
    await loadFeeds();
  } finally {
    btn.disabled = false;
  }
});

document.addEventListener("visibilitychange", () => {
  if (!document.hidden && state.user) poll();
});

boot();
setInterval(poll, 2000);
