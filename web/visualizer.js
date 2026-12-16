// Search visualizer (project document, Algorithm visualizer; objective O8). Two clicks pick a start and a destination;
// the server runs the search with tracing on and returns its ordered events, and a Player replays them on its own
// map: a vertex whose distance improves joins the frontier (yellow), an extracted vertex is settled (blue), and the
// final path is drawn in green once the replay ends. The counters show the live heap size, the key just extracted
// (the heap minimum) and the extraction and improvement counts, so O((V + E) log V) shows as numbers too. Split mode
// runs two algorithms (Dijkstra and A*, or A* and ALT) on the same query on two maps that pan and zoom together; the
// first ALT query waits a few seconds while the server builds its landmarks. Changing the algorithm, vehicle or
// step cap re-runs the last query, so the counters always match the form. The server records at most the chosen
// number of steps; a cut replay says so when it ends, because the path drawn comes from the whole search.
import { getJSON, latLonParam } from "./api.js";

const KARACHI = [24.89, 67.07];
const SETTLED = "#1971c2";
const FRONTIER = "#fab005";
const NAMES = { astar: "A*", dijkstra: "Dijkstra", alt: "ALT" };
const PAIRS = { split: ["dijkstra", "astar"], "split-alt": ["astar", "alt"] };

function newMap(id) {
  const map = L.map(id, { preferCanvas: true }).setView(KARACHI, 12);
  L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
    maxZoom: 19,
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
  }).addTo(map);
  return map;
}

class Player {
  constructor(map, counters) {
    this.map = map;
    this.counters = counters;
    this.layer = L.layerGroup().addTo(map);
    this.trace = null;
  }

  load(algo, trace) {
    this.algo = algo;
    this.trace = trace;
    this.restart();
  }

  restart() {
    this.layer.clearLayers();
    this.markers = new Map();
    Object.assign(this, { finished: false, next: 0, extracted: 0, improved: 0, heap: 0, minKey: null });
    this.show();
  }

  get done() { return !this.trace || this.next >= this.trace.steps.length; }

  advance(n) {
    for (let k = 0; k < n && !this.done; k++) this.apply(this.trace.steps[this.next++]);
    if (this.done && this.trace && !this.finished) {
      this.finished = true;
      if (this.trace.truncated) say(cutNotice(this.trace));
      const line = this.trace.path.coordinates.map(([lon, lat]) => [lat, lon]);
      L.polyline(line, { color: "#2f9e44", weight: 5 }).addTo(this.layer);
    }
    this.show();
  }

  apply(step) {
    let marker = this.markers.get(step.vertex);
    if (!marker) {
      marker = L.circleMarker([step.lat, step.lon], { radius: 2.5, stroke: false, fillOpacity: 0.8 }).addTo(this.layer);
      this.markers.set(step.vertex, marker);
    }
    this.heap = step.heapSize;
    if (step.kind === "extract") {
      this.extracted++;
      this.minKey = step.key;
      marker.settled = true;
      marker.setStyle({ fillColor: SETTLED });
    } else {
      this.improved++;
      if (!marker.settled) marker.setStyle({ fillColor: FRONTIER });
    }
  }

  show() {
    if (!this.trace) return;
    const t = this.trace;
    const rows = [
      ["Step", `${this.next.toLocaleString()} / ${t.steps.length.toLocaleString()}${t.truncated ? " (cut)" : ""}`],
      ["Heap size", this.heap.toLocaleString()],
      ["Minimum key", this.minKey === null ? "—" : `${this.minKey.toFixed(1)} s`],
      ["Extractions", this.extracted.toLocaleString()],
      ["Improvements", this.improved.toLocaleString()],
      ["Whole search", `${t.verticesExpanded.toLocaleString()} settled · ${t.relaxed.toLocaleString()} improved`],
      ["Travel time", `${(t.travelTimeSec / 60).toFixed(1)} min`],
      ["Search time", `${t.runtimeMs.toFixed(1)} ms`],
    ];
    const title = document.createElement("p");
    title.className = "counter-title";
    title.textContent = NAMES[this.algo];
    const list = document.createElement("dl");
    list.className = "stats";
    for (const [name, value] of rows) {
      const dt = document.createElement("dt");
      dt.textContent = name;
      const dd = document.createElement("dd");
      dd.textContent = value;
      list.append(dt, dd);
    }
    this.counters.replaceChildren(title, list);
  }
}

function cutNotice(t) {
  return `Replay stopped at the ${t.steps.length.toLocaleString()}-step recording cap. The search itself went on ` +
    `to settle ${t.verticesExpanded.toLocaleString()} vertices, which is where the green path comes from. ` +
    "Raise Steps recorded to watch all of it.";
}

const form = document.getElementById("viz-form");
const say = (text) => { document.getElementById("viz-status").textContent = text; };
const maps = [newMap("map-a"), newMap("map-b")];
const boxes = [document.createElement("div"), document.createElement("div")];
document.getElementById("viz-counters").append(...boxes);
const players = maps.map((map, i) => new Player(map, boxes[i]));
const pins = maps.map((map) => L.layerGroup().addTo(map));
let from = null;
let to = null;
let playing = false;

function syncViews() {
  let moving = false;
  maps.forEach((map, i) => map.on("move", () => {
    if (moving) return;
    moving = true;
    maps[1 - i].setView(map.getCenter(), map.getZoom(), { animate: false });
    moving = false;
  }));
}

function layout(split) {
  document.querySelector(".viz-maps").classList.toggle("split", split);
  document.getElementById("map-b").hidden = !split;
  boxes[1].hidden = !split;
  if (!split) {
    players[1].trace = null;
    players[1].layer.clearLayers();
  }
  maps.forEach((map) => map.invalidateSize());
}

async function search() {
  const algos = PAIRS[form.elements.algo.value] || [form.elements.algo.value];
  layout(algos.length === 2);
  say("Searching…");
  const query = (algo) => `/api/route/trace?from=${latLonParam(from)}&to=${latLonParam(to)}&algo=${algo}` +
    `&vehicle=${form.elements.vehicle.value}&maxSteps=${form.elements.maxSteps.value}`;
  try {
    const traces = await Promise.all(algos.map((algo) => getJSON(query(algo))));
    traces.forEach((trace, i) => players[i].load(algos[i], trace));
    say("Press Play, or Step through the search.");
  } catch (err) {
    say(err.message);
  }
}

function pick(e) {
  if (from && pins[0].getLayers().length === 2) {
    pins.forEach((layer) => layer.clearLayers());
    from = null;
    to = null;
  }
  pins.forEach((layer) => L.circleMarker(e.latlng, { radius: 7, color: "#212529", fillOpacity: 1 }).addTo(layer));
  if (!from) {
    from = e.latlng;
    say("Now click the destination.");
    return;
  }
  to = e.latlng;
  search();
}

function frame() {
  const active = players.filter((p) => p.trace);
  active.forEach((p) => p.advance(Number(document.getElementById("viz-speed").value)));
  if (playing && active.some((p) => !p.done)) {
    requestAnimationFrame(frame);
  } else {
    setPlaying(false);
  }
}

function setPlaying(on) {
  playing = on;
  document.getElementById("viz-play").textContent = on ? "Pause" : "Play";
}

document.getElementById("viz-play").addEventListener("click", () => {
  setPlaying(!playing);
  if (playing) requestAnimationFrame(frame);
});
document.getElementById("viz-step").addEventListener("click", () => {
  setPlaying(false);
  players.filter((p) => p.trace).forEach((p) => p.advance(1));
});
document.getElementById("viz-reset").addEventListener("click", () => {
  setPlaying(false);
  players.forEach((p) => p.trace && p.restart());
});
maps.forEach((map) => map.on("click", pick));
form.addEventListener("change", () => {
  if (!to) return;
  setPlaying(false);
  search();
});
syncViews();
