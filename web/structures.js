// Data-structure player (project document, Frontend and visualizer): replays the triage heap (insert, sift up,
// extract, sift down) and the simplex tableau pivot by pivot, from steps the engine's own MaxQueue and simplex solver
// recorded (/api/viz/heap, /api/viz/simplex). Each step is a full snapshot, so Back is as cheap as Step. Values are
// numbers from the server and are inserted with textContent.
import { getJSON } from "./api.js";

const SVG = "http://www.w3.org/2000/svg";
const NODE_R = 21, LEVEL_H = 68, TREE_W = 760;

const panel = document.getElementById("panel");
const form = document.getElementById("demo-form");
const status = document.getElementById("demo-status");
const caption = document.getElementById("caption");
const counters = document.getElementById("counters");
let demo = null, frame = 0, timer = null;

function el(tag, attrs = {}, text = "") {
  const node = tag === "svg" || ["circle", "line", "text", "g"].includes(tag)
    ? document.createElementNS(SVG, tag) : document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, v);
  if (text !== "") node.textContent = text;
  return node;
}

function num(v) {
  const r = Math.round(v * 100) / 100;
  return Object.is(r, -0) ? "0" : String(r);
}

function heapDemo(data) {
  const calls = new Map(data.calls.map((c) => [c.id, c]));
  const describe = {
    insert: (s) => `Insert call ${s.id} (score ${num(calls.get(s.id).score)}) at slot ${s.i}, the end of the array.`,
    sift_up: (s) => `Sift up: call ${s.id} outranks its parent, so slots ${s.i} and ${s.j} swap.`,
    extract: (s) => `Extract max: call ${s.id} (score ${num(calls.get(s.id).score)}) is served; the last call moves to the root.`,
    sift_down: (s) => `Sift down: call ${s.id} is outranked by a child, so slots ${s.i} and ${s.j} swap.`,
  };
  return {
    view: "heap-view",
    length: data.steps.length,
    render(k) {
      const step = data.steps[k];
      drawTree(step);
      drawSlots(step);
      caption.textContent = describe[step.op](step);
      const done = data.steps.slice(0, k + 1);
      const count = (...ops) => done.filter((s) => ops.includes(s.op)).length;
      showCounters([
        ["Step", `${k + 1} / ${data.steps.length}`], ["Heap size", step.slots.length],
        ["Inserts", count("insert")], ["Extracts", count("extract")], ["Swaps", count("sift_up", "sift_down")],
        ["Root (max)", step.slots.length ? `call ${step.slots[0].id}` : "—"],
      ]);
    },
  };
}

function marks(step) {
  if (step.op === "insert") return new Map([[step.i, "mark-new"]]);
  if (step.op === "extract") return new Map([[0, "mark-out"]]);
  return new Map([[step.i, "mark-swap"], [step.j, "mark-swap"]]);
}

function nodeXY(i) {
  const depth = Math.floor(Math.log2(i + 1));
  const across = i + 1 - 2 ** depth;
  return [(across + 0.5) * TREE_W / 2 ** depth, NODE_R + 6 + depth * LEVEL_H];
}

function drawTree(step) {
  const svg = document.getElementById("heap-tree");
  const depth = step.slots.length ? Math.floor(Math.log2(step.slots.length)) : 0;
  svg.setAttribute("viewBox", `0 0 ${TREE_W} ${(depth + 1) * LEVEL_H}`);
  svg.replaceChildren();
  const marked = marks(step);
  step.slots.forEach((_, i) => {
    if (i === 0) return;
    const [x1, y1] = nodeXY(Math.floor((i - 1) / 2)), [x2, y2] = nodeXY(i);
    svg.append(el("line", { x1, y1, x2, y2, class: "edge" }));
  });
  step.slots.forEach((slot, i) => {
    const [x, y] = nodeXY(i);
    const g = el("g", { class: `node ${marked.get(i) ?? ""}` });
    g.append(el("circle", { cx: x, cy: y, r: NODE_R }), el("text", { x, y: y - 2, class: "key" }, num(slot.key)),
      el("text", { x, y: y + 10, class: "id" }, `#${slot.id}`));
    svg.append(g);
  });
}

function drawSlots(step) {
  const marked = marks(step);
  document.getElementById("heap-slots").replaceChildren(...step.slots.map((slot, i) => {
    const box = el("div", { class: `slot ${marked.get(i) ?? ""}` });
    box.append(el("span", { class: "index" }, i), el("strong", {}, num(slot.key)), el("span", {}, `#${slot.id}`));
    return box;
  }));
}

function simplexDemo(data) {
  const example = document.getElementById("simplex-example");
  example.replaceChildren(...data.example.map((line) => el("li", {}, line)));
  return {
    view: "simplex-view",
    length: data.steps.length,
    render(k) {
      const step = data.steps[k];
      drawTableau(data.columns, step);
      caption.textContent = simplexCaption(data, step, k === data.steps.length - 1);
      showCounters([
        ["Step", `${k + 1} / ${data.steps.length}`], ["Phase", step.phase],
        ["Pivots so far", data.steps.slice(0, k).filter((s) => s.enter >= 0 && s.leave >= 0).length],
        ["Objective z", num(step.objective.at(-1))], ["Pivots in all", data.pivots],
      ]);
    },
  };
}

function simplexCaption(data, step, last) {
  const col = (j) => data.columns[j];
  if (step.enter >= 0 && step.leave >= 0) {
    return `Phase ${step.phase}: ${col(step.enter)} enters (lowest-index negative entry in row z, Bland's rule); ` +
      `${col(step.basis[step.leave])} leaves (smallest ratio of RHS to the pivot column).`;
  }
  if (step.enter >= 0) return `Phase ${step.phase}: ${col(step.enter)} could rise forever; the problem is unbounded.`;
  const end = last ? ` Optimum ${num(data.value)} after ${data.pivots} pivots.` : " Phase 2 starts from this basis.";
  return `Phase ${step.phase} done: no negative entry left in row z.${end}`;
}

function drawTableau(columns, step) {
  const table = document.getElementById("tableau");
  const head = el("tr");
  head.append(el("th", {}, "Basis"), ...columns.map((c, j) => el("th", { class: j === step.enter ? "mark-new" : "" }, c)),
    el("th", {}, "RHS"));
  const rows = step.rows.map((row, r) => {
    const tr = el("tr", { class: r === step.leave ? "mark-swap" : "" });
    tr.append(el("th", {}, columns[step.basis[r]]), ...row.map((v, j) => {
      const pivot = r === step.leave && j === step.enter;
      return el("td", { class: pivot ? "mark-out" : j === step.enter ? "mark-new" : "" }, num(v));
    }));
    return tr;
  });
  const z = el("tr", { class: "objective" });
  z.append(el("th", {}, "z"), ...step.objective.map((v, j) => el("td", { class: j === step.enter ? "mark-new" : "" }, num(v))));
  table.replaceChildren(el("thead"), el("tbody"));
  table.tHead.append(head);
  table.tBodies[0].append(...rows, z);
}

function showCounters(rows) {
  counters.replaceChildren(...rows.flatMap(([k, v]) => [el("dt", {}, k), el("dd", {}, v)]));
}

function show(k) {
  frame = Math.max(0, Math.min(k, demo.length - 1));
  demo.render(frame);
}

function stop() {
  clearInterval(timer);
  timer = null;
  document.getElementById("play").textContent = "Play";
}

function play() {
  if (timer) return stop();
  if (frame >= demo.length - 1) show(0);
  document.getElementById("play").textContent = "Pause";
  timer = setInterval(() => (frame >= demo.length - 1 ? stop() : show(frame + 1)),
    Number(document.getElementById("speed").value));
}

async function load() {
  stop();
  const kind = form.demo.value;
  try {
    const data = kind === "heap"
      ? await getJSON(`/api/viz/heap?calls=${Number(form.calls.value)}&seed=${Number(form.seed.value)}`)
      : await getJSON("/api/viz/simplex");
    demo = kind === "heap" ? heapDemo(data) : simplexDemo(data);
    for (const id of ["heap-view", "simplex-view"]) document.getElementById(id).hidden = id !== demo.view;
    status.textContent = `${demo.length} steps loaded.`;
    show(0);
  } catch (err) {
    status.textContent = err.message;
  }
}

function showDemoFields() {
  for (const label of form.querySelectorAll("[data-for]")) label.hidden = label.dataset.for !== form.demo.value;
}

form.demo.addEventListener("change", () => { showDemoFields(); load(); });
form.addEventListener("submit", (e) => { e.preventDefault(); load(); });
panel.querySelector("#play").addEventListener("click", play);
panel.querySelector("#step").addEventListener("click", () => { stop(); show(frame + 1); });
panel.querySelector("#back").addEventListener("click", () => { stop(); show(frame - 1); });
panel.querySelector("#restart").addEventListener("click", () => { stop(); show(0); });
showDemoFields();
load();
