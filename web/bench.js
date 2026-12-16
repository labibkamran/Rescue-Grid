// Benchmark view (project document, Benchmark view; objective O7): one card per comparison, each a log-log chart of
// median runtime against input size with the theoretical bound drawn dashed beside every series that has one. The
// bound is recovered from the data itself, g(n) = T(n) / ratio(n), and scaled by the series' median ratio, so the page
// needs no copy of the formulas. A straight measured line parallel to its dashed bound is the claim holding. Cards
// list the measured and expected slopes; algorithms measured at one size only get a table.
import { getJSON } from "./api.js";

const GROUPS = [
  ["n log n sorts", ["sort/merge", "sort/quick", "sort/heap"]],
  ["Quadratic sorts", ["sort/insertion", "sort/selection", "sort/bubble"]],
  ["Quicksort on sorted input", ["sort/quick-fixed-pivot-sorted", "sort/quick-randomized-sorted"]],
  ["Binary heap", ["heap/push-pop-all"]],
  ["All pairs: Floyd-Warshall vs Johnson", ["apsp/floyd-warshall", "apsp/johnson"]],
  ["Dispatch: LP vs greedy (n = units)", ["dispatch/lp", "dispatch/greedy"]],
  ["Dijkstra on growing Karachi subgraphs", ["dijkstra/karachi-all-vertices"]],
  ["Dijkstra: binary heap vs O(V^2) array", ["dijkstra-heap/karachi-small", "dijkstra-array/karachi-small"]],
  ["Re-routing 200 routes (n = workers)", ["reroute/karachi-200-routes"]],
  ["Point to point: 50 Karachi queries",
    ["dijkstra/karachi-50-queries", "astar/karachi-50-queries", "alt/karachi-50-queries"]],
  ["After each storm hour: A* again vs D* Lite repair", ["storm-reroute/astar", "storm-reroute/dstar-lite"]],
  ["After each road closure: A* again vs D* Lite repair", ["closure-reroute/astar", "closure-reroute/dstar-lite"]],
];
const COLORS = ["#1971c2", "#e8590c", "#2f9e44", "#862e9c"];
const SVG = "http://www.w3.org/2000/svg";
const W = 360, H = 220, PAD = { left: 52, right: 10, top: 10, bottom: 30 };

function svg(tag, attrs, text) {
  const el = document.createElementNS(SVG, tag);
  for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
  if (text !== undefined) el.textContent = text;
  return el;
}

function duration(ns) {
  if (ns >= 1e9) return `${(ns / 1e9).toPrecision(3)} s`;
  if (ns >= 1e6) return `${(ns / 1e6).toPrecision(3)} ms`;
  if (ns >= 1e3) return `${(ns / 1e3).toPrecision(3)} µs`;
  return `${ns.toFixed(0)} ns`;
}

function median(xs) {
  const s = [...xs].sort((a, b) => a - b);
  const mid = Math.floor(s.length / 2);
  return s.length % 2 ? s[mid] : (s[mid - 1] + s[mid]) / 2;
}

function theoryPoints(rows) {
  if (rows.some((r) => r.ratio === null || r.ratio === 0)) return null;
  const scale = median(rows.map((r) => r.ratio));
  return rows.map((r) => ({ n: r.n, ns: (r.medianNs / r.ratio) * scale }));
}

function logScale(values, from, to) {
  const lo = Math.log10(Math.min(...values)), hi = Math.log10(Math.max(...values));
  const span = hi - lo || 1;
  return { at: (v) => from + ((Math.log10(v) - lo) / span) * (to - from), lo, hi };
}

function axes(chart, x, y) {
  chart.append(svg("line", { x1: PAD.left, y1: H - PAD.bottom, x2: W - PAD.right, y2: H - PAD.bottom, stroke: "#adb5bd" }));
  chart.append(svg("line", { x1: PAD.left, y1: PAD.top, x2: PAD.left, y2: H - PAD.bottom, stroke: "#adb5bd" }));
  for (let p = Math.ceil(x.lo); p <= Math.floor(x.hi); p++) {
    chart.append(svg("text", { x: x.at(10 ** p), y: H - 10, "text-anchor": "middle", fill: "#5b6475" }, `1e${p}`));
  }
  for (let p = Math.ceil(y.lo); p <= Math.floor(y.hi); p++) {
    chart.append(svg("text", { x: PAD.left - 4, y: y.at(10 ** p) + 4, "text-anchor": "end", fill: "#5b6475" }, duration(10 ** p)));
  }
}

function line(points, x, y, attrs) {
  return svg("polyline", { points: points.map((p) => `${x.at(p.n)},${y.at(p.ns)}`).join(" "), fill: "none", ...attrs });
}

function chart(series) {
  const all = series.flatMap((s) => [...s.rows.map((r) => ({ n: r.n, ns: r.medianNs })), ...(s.theory || [])]);
  const x = logScale(all.map((p) => p.n), PAD.left, W - PAD.right);
  const y = logScale(all.map((p) => p.ns), H - PAD.bottom, PAD.top);
  const root = svg("svg", { viewBox: `0 0 ${W} ${H}`, role: "img" });
  axes(root, x, y);
  series.forEach((s) => {
    if (s.theory) root.append(line(s.theory, x, y, { stroke: s.color, "stroke-dasharray": "4 3", opacity: 0.6 }));
    root.append(line(s.rows.map((r) => ({ n: r.n, ns: r.medianNs })), x, y, { stroke: s.color, "stroke-width": 2 }));
    for (const r of s.rows) root.append(svg("circle", { cx: x.at(r.n), cy: y.at(r.medianNs), r: 2.5, fill: s.color }));
  });
  return root;
}

function cell(text, numeric) {
  const td = document.createElement("td");
  td.textContent = text;
  if (numeric) td.className = "num";
  return td;
}

function labels(series) {
  const suffixes = series.map((s) => s.name.split("/").pop());
  const clash = new Set(suffixes).size < suffixes.length;
  return clash ? series.map((s) => s.name.split("/")[0]) : suffixes;
}

function table(series) {
  const t = document.createElement("table");
  const head = document.createElement("tr");
  for (const [h, num] of [["Algorithm"], ["Bound"], ["Slope", true], ["Expected", true], ["Largest n", true]]) {
    const th = document.createElement("th");
    th.textContent = h;
    if (num) th.className = "num";
    head.append(th);
  }
  t.append(head);
  const names = labels(series);
  series.forEach((s, i) => {
    const last = s.rows[s.rows.length - 1];
    const tr = document.createElement("tr");
    const name = cell(names[i]);
    const key = document.createElement("span");
    key.className = "series-key";
    key.style.background = s.color;
    name.prepend(key);
    const fixed = (v) => (v === null ? "—" : v.toFixed(2));
    tr.append(name, cell(last.theory), cell(fixed(last.measuredSlope), true), cell(fixed(last.expectedSlope), true),
      cell(`${last.n.toLocaleString()} · ${duration(last.medianNs)}`, true));
    t.append(tr);
  });
  return t;
}

function card(title, series) {
  const box = document.createElement("section");
  box.className = "card";
  const h = document.createElement("h2");
  h.textContent = title;
  box.append(h);
  if (series.some((s) => s.rows.length > 1)) box.append(chart(series));
  box.append(table(series));
  return box;
}

async function main() {
  const cards = document.getElementById("bench-cards");
  try {
    const { environment, rows } = await getJSON("/api/bench/latest");
    document.getElementById("bench-env").textContent = environment.join(" · ");
    const byAlgorithm = Map.groupBy(rows, (r) => r.algorithm);
    const grouped = new Set(GROUPS.flatMap(([, names]) => names));
    const groups = [...GROUPS, ...[...byAlgorithm.keys()].filter((a) => !grouped.has(a)).map((a) => [a, [a]])];
    for (const [title, names] of groups) {
      const series = names.filter((n) => byAlgorithm.has(n)).map((n, i) => ({
        name: n, rows: byAlgorithm.get(n), theory: theoryPoints(byAlgorithm.get(n)), color: COLORS[i % COLORS.length],
      }));
      if (series.length) cards.append(card(title, series));
    }
  } catch (err) {
    cards.textContent = `Could not load benchmark results: ${err.message}`;
  }
}

main();
