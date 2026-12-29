// Scripted runs: the Run button plays the chosen scenario's script (demoscript.js) step by step in a card over the map.
// Every step does something real rather than describing it: it switches the rain source, runs simulated hours, turns
// layers on, rings the most urgent call or a busy unit, routes through the route panel's own controls and drags the
// timeline, so what the viewer sees is the live engine. The card says in plain words what is happening, how it works
// (the algorithm behind it), what to look at on the map, and the figures the step read; the panel or map part it
// talks about is outlined, and the map is fitted to what the step points at, clear of the card. The flood panel's own
// fields are set to the scenario's rain source.
//
// The runner owns the scenario clock while a run is on: it pauses the clock, and for a step with hours it starts the
// clock and stops it again as soon as that many "flood" events (one per simulated hour) have arrived, so the narration
// and the storm stay in step however long a viewer pauses. Pause stops both the script and the clock; Next skips the
// rest of a step, hours included; Stop, or the end, leaves the clock paused and the server's state as it is. Each
// step bumps a generation number, and the loop of an older step stops at its next check.
//
// Calls and units left from an earlier run stay on the server, so the steps that pick a call look only at calls
// numbered after the last one waiting when Run was pressed (the triage queue numbers calls in order).
import { getJSON, sendJSON } from "./api.js";
import { SCENARIOS, scriptFor } from "./demoscript.js";

const KARACHI = [24.89, 67.07];
const CALL_SEED = 1;
const POLL_MS = 100;
const MIN_TICK_SEC = 0.25;
const MAX_TICK_SEC = 4;
const ROUTE_TIMEOUT_MS = 15000;
const SORT_WAIT_MS = 2500;
const ALGO_NAME = { dijkstra: "Dijkstra", astar: "A*", alt: "ALT" };
const CUT_OFF = "no route: water has cut this place off for this vehicle";
const CLEAR_OF_CARD = { paddingTopLeft: [60, 90], paddingBottomRight: [450, 160] };
const calm = () => matchMedia("(prefers-reduced-motion: reduce)").matches;
const sleep = (ms) => new Promise((resolve) => { setTimeout(resolve, ms); });

export function setupDemo(map, panel, events, layers) {
  const card = buildCard(map);
  const select = panel.querySelector("#tour-scenario");
  for (const [key, s] of Object.entries(SCENARIOS)) select.append(new Option(s.label, key));

  const tour = { generation: 0, steps: [], at: 0, paused: false, clockOn: false, leave: null, hours: 0, target: 0 };
  const ctx = context(map, panel, layers, card);
  events.addEventListener("flood", () => {
    tour.hours += 1;
    if (tour.clockOn && tour.hours >= tour.target) setClock(false).catch((err) => ctx.note(err.message));
  });

  async function setClock(on, tickSec) {
    tour.clockOn = on;
    await (on ? sendJSON("POST", "/api/sim/start", { tickSec }) : sendJSON("POST", "/api/sim/stop"));
  }

  async function runHours(step, generation) {
    const target = tour.hours + (step.hours || 0);
    tour.target = target;
    const tickSec = step.tick ?? Math.min(MAX_TICK_SEC, Math.max(MIN_TICK_SEC, step.hold / (step.hours || 1)));
    let waited = 0;
    while (generation === tour.generation) {
      const left = target - tour.hours;
      const want = !tour.paused && left > 0;
      if (want !== tour.clockOn) {
        try {
          await setClock(want, tickSec);
        } catch (err) {
          ctx.note(err.message);
          tour.paused = true;
          card.paused(true);
        }
      }
      card.progress(step, Math.min(1, waited / (step.hold * 1000)), Math.max(left, 0));
      if (left <= 0 && waited >= step.hold * 1000) return true;
      await sleep(POLL_MS);
      if (!tour.paused) waited += POLL_MS;
    }
    return false;
  }

  async function play(i) {
    const generation = ++tour.generation;
    tour.leave?.();
    tour.leave = null;
    tour.at = i;
    const step = tour.steps[i];
    card.show(step, i, tour.steps.length, tour.paused);
    spotlight(step.spot);
    ctx.clearMarks();
    try {
      const leave = await step.run?.(ctx);
      if (generation === tour.generation) tour.leave = leave ?? null;
      else leave?.();
    } catch (err) {
      ctx.note(err.message);
    }
    if (await runHours(step, generation)) advance();
  }

  function advance() {
    if (tour.at + 1 < tour.steps.length) play(tour.at + 1);
    else finish();
  }

  async function finish() {
    tour.generation += 1;
    tour.leave?.();
    tour.leave = null;
    card.hide();
    spotlight([]);
    ctx.clearMarks();
    await setClock(false).catch((err) => { document.getElementById("status").textContent = err.message; });
  }

  async function start() {
    const scenario = SCENARIOS[select.value];
    tour.generation += 1;
    tour.steps = scriptFor(select.value);
    tour.paused = false;
    card.open(scenario.label);
    try {
      await setClock(false);
      ctx.firstStep = await lastStep();
      ctx.firstCall = await lastCallID();
      await sendJSON("POST", "/api/flood/mode", scenario.flood);
      showFloodChoice(panel.querySelector("#flood-form"), scenario.flood);
      await sendJSON("POST", "/api/sim/start", { seed: CALL_SEED });
      await setClock(false);
    } catch (err) {
      ctx.note(`Could not set up the scenario: ${err.message}`);
      return;
    }
    ctx.memo = {};
    play(0);
  }

  card.on("pause", () => {
    tour.paused = !tour.paused;
    card.paused(tour.paused);
  });
  card.on("next", advance);
  card.on("stop", finish);
  panel.querySelector("#tour-run").addEventListener("click", start);
}

function showFloodChoice(form, flood) {
  form.mode.value = flood.mode;
  if (flood.peakMMPerHour) form.peak.value = flood.peakMMPerHour;
  if (flood.replay) form.replay.value = flood.replay;
  form.mode.dispatchEvent(new Event("change"));
}

async function lastCallID() {
  const { calls } = await getJSON("/api/calls");
  return Math.max(0, ...calls.map((c) => c.id));
}

async function lastStep() {
  const { entries } = await getJSON("/api/timeline");
  return entries.at(-1)?.step ?? -1;
}

function context(map, panel, layers, card) {
  const marks = L.layerGroup().addTo(map);
  const routeStatus = panel.querySelector("#route-status");
  const timeline = map.getContainer();
  const ctx = {
    map, panel, layers, karachi: KARACHI, memo: {}, firstStep: -1, firstCall: 0,
    facts: (lines) => card.facts(lines),
    note: (text) => card.note(text),
    clearMarks: () => marks.clearLayers(),
    focus: (points, maxZoom) => map.flyToBounds(L.latLngBounds(points), { ...CLEAR_OF_CARD, maxZoom }),
    focusRoute() {
      const bounds = layers.routing.bounds();
      if (bounds.isValid()) map.flyToBounds(bounds, { ...CLEAR_OF_CARD, maxZoom: 15 });
    },
    mark(latlng, label) {
      const icon = L.divIcon({ className: "tour-mark", iconSize: [34, 34], iconAnchor: [17, 17] });
      L.marker(latlng, { icon, interactive: false, keyboard: false })
        .bindTooltip(label, { permanent: true, direction: "top", offset: [0, -16], className: "tour-label" })
        .addTo(marks);
    },
    async topCall() {
      const { calls } = await getJSON("/api/calls?sort=heap");
      return calls.find((c) => c.id > ctx.firstCall) ?? null;
    },
    async busyUnit() {
      const units = await getJSON("/api/units");
      const busy = units.filter((u) => u.status !== "idle" && !u.stuck);
      return busy.find((u) => u.kind === "boat") ?? busy[0] ?? null;
    },
    async nearest(latlng, vehicle) {
      panel.querySelector("#route-clear").click();
      panel.querySelector("select[name=vehicle]").value = vehicle;
      map.fire("click", { latlng: L.latLng(latlng) });
      panel.querySelector("[data-nearest=hospital]").click();
      await routed(routeStatus);
      return routeSummary(panel, routeStatus, true);
    },
    async between(from, to, algo, vehicle) {
      panel.querySelector("#route-clear").click();
      panel.querySelector(`input[name=algo][value=${algo}]`).checked = true;
      panel.querySelector("select[name=vehicle]").value = vehicle;
      map.fire("click", { latlng: L.latLng(from) });
      map.fire("click", { latlng: L.latLng(to) });
      await routed(routeStatus);
      return `${ALGO_NAME[algo]}: ${routeSummary(panel, routeStatus, false).replace(/ \(\w+\)$/, "")}`;
    },
    track: () => panel.querySelector("#route-track").click(),
    async setSort(name) {
      const sort = panel.querySelector("select[name=sort]");
      const status = panel.querySelector("#calls-status");
      const before = status.textContent;
      sort.value = name;
      sort.dispatchEvent(new Event("change"));
      const deadline = Date.now() + SORT_WAIT_MS;
      while (status.textContent === before && Date.now() < deadline) await sleep(POLL_MS);
      return status.textContent;
    },
    async rewindToPeak() {
      const { entries } = await getJSON("/api/timeline");
      let peak = entries.length - 1;
      entries.forEach((e, i) => { if (e.step > ctx.firstStep && e.closedRoads > entries[peak].closedRoads) peak = i; });
      const slider = timeline.querySelector(".timeline-slider");
      slider.value = String(peak);
      slider.dispatchEvent(new Event("input"));
    },
    live() {
      const live = timeline.querySelector(".timeline-live");
      if (!live.disabled) live.click();
    },
    async runSummary() {
      const { entries } = await getJSON("/api/timeline");
      return summarize(entries.filter((e) => e.step > ctx.firstStep), panel);
    },
  };
  return ctx;
}

async function routed(status) {
  const deadline = Date.now() + ROUTE_TIMEOUT_MS;
  while (status.textContent === "Routing…" && Date.now() < deadline) await sleep(POLL_MS);
}

function routeSummary(panel, status, withFacility) {
  const field = (key) => panel.querySelector(`[data-route="${key}"]`).textContent;
  if (field("time") === "—") return /reachable/.test(status.textContent) ? CUT_OFF : status.textContent || "no route";
  const where = withFacility ? `${field("facility")}, ` : "";
  return `${where}${field("time")}, ${field("length")}, ${field("expanded")} junctions checked, ${field("runtime")}`;
}

function summarize(entries, panel) {
  if (entries.length === 0) return ["No simulated hours ran in this run."];
  const peak = entries.reduce((a, b) => (b.closedRoads > a.closedRoads ? b : a));
  const when = new Date(peak.simTime).toLocaleString([], { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" });
  const sent = entries.reduce((sum, e) => sum + e.sent, 0);
  return [
    `${entries.length} simulated hours`,
    `Peak: ${peak.closedRoads.toLocaleString()} closed and ${peak.slowRoads.toLocaleString()} slow roads, at ${when}`,
    `Most calls waiting at once: ${Math.max(...entries.map((e) => e.waiting)).toLocaleString()}`,
    `Units sent: ${sent.toLocaleString()}; calls still waiting at the end: ${entries.at(-1).waiting.toLocaleString()}`,
    `LP plan better than greedy by: ${panel.querySelector('[data-dispatch="session"]').textContent}`,
  ];
}

function spotlight(selectors) {
  for (const el of document.querySelectorAll(".spotlight")) el.classList.remove("spotlight");
  for (const selector of selectors ?? []) {
    const target = document.querySelector(selector);
    if (!target) continue;
    const box = target.closest("#panel section") || target;
    box.classList.add("spotlight");
    if (box.closest("#panel")) box.scrollIntoView({ behavior: calm() ? "auto" : "smooth", block: "nearest" });
  }
}

function buildCard(map) {
  const el = document.createElement("div");
  el.className = "tour-card";
  el.hidden = true;
  el.setAttribute("role", "dialog");
  el.setAttribute("aria-label", "Scenario run");
  el.innerHTML = `
    <div class="tour-head"><span class="tour-progress"></span><span class="tour-hours"></span></div>
    <div class="tour-bar" aria-hidden="true"><span></span></div>
    <h2 class="tour-title"></h2>
    <p class="tour-text"></p>
    <p class="tour-algo"><strong>How it works:</strong> <span></span></p>
    <h3 class="tour-look-head">On the map</h3>
    <ul class="tour-look"></ul>
    <ul class="tour-facts"></ul>
    <p class="tour-note" role="status"></p>
    <div class="tour-buttons">
      <button type="button" data-tour="pause">Pause</button>
      <button type="button" data-tour="next">Next</button>
      <button type="button" data-tour="stop" class="quiet">Stop</button>
    </div>`;
  map.getContainer().append(el);
  L.DomEvent.disableClickPropagation(el);
  L.DomEvent.disableScrollPropagation(el);
  const part = (cls) => el.querySelector(cls);
  const list = (ul, items) => ul.replaceChildren(...items.map((text) => {
    const li = document.createElement("li");
    li.textContent = text;
    return li;
  }));
  let label = "";

  return {
    on: (name, fn) => part(`[data-tour=${name}]`).addEventListener("click", fn),
    open(scenario) {
      label = scenario;
      el.hidden = false;
      part(".tour-progress").textContent = `${label} · setting up`;
      part(".tour-title").textContent = "Setting up the scenario…";
      for (const cls of [".tour-text", ".tour-note", ".tour-hours"]) part(cls).textContent = "";
      list(part(".tour-look"), []);
      list(part(".tour-facts"), []);
      part(".tour-look-head").hidden = part(".tour-algo").hidden = true;
    },
    show(step, i, total, paused) {
      part(".tour-progress").textContent = `${label} · step ${i + 1} of ${total}`;
      part(".tour-title").textContent = step.title;
      part(".tour-text").textContent = step.text;
      part(".tour-algo span").textContent = step.algo ?? "";
      part(".tour-algo").hidden = !step.algo;
      part(".tour-note").textContent = "";
      list(part(".tour-look"), step.look ?? []);
      part(".tour-look-head").hidden = !step.look?.length;
      list(part(".tour-facts"), []);
      part("[data-tour=next]").textContent = i === total - 1 ? "Finish" : "Next";
      this.paused(paused);
    },
    progress(step, share, hoursLeft) {
      part(".tour-bar span").style.width = `${(share * 100).toFixed(1)}%`;
      let hours = "clock paused";
      if (step.hours) hours = hoursLeft > 0 ? `${hoursLeft} of ${step.hours} simulated h to go` : `${step.hours} simulated h done`;
      part(".tour-hours").textContent = hours;
    },
    paused(on) {
      part("[data-tour=pause]").textContent = on ? "Resume" : "Pause";
      el.classList.toggle("is-paused", on);
    },
    facts: (lines) => list(part(".tour-facts"), lines),
    note: (text) => { part(".tour-note").textContent = text; },
    hide: () => { el.hidden = true; },
  };
}
