// Scenario reports page: reads the fleet-size sweep and the LP against greedy comparison from /api/reports and draws
// them. The fleet card plots calls served and average response against the number of boats, one line per scenario,
// and states for each scenario the smallest fleet that served TARGET_SHARE of its calls with an average response
// within TARGET_RESPONSE_MIN, beside what the default 10 boats manage. The method card tables both
// dispatchers per scenario and states, from the same rows, where LP found more total value and where it still
// answered slower on average, which is the trade-off its objective makes. Every finding is computed from the
// report, so rerunning cmd/scenario updates the text with the numbers.
import { getJSON } from "./api.js";

const COLORS = { "light-storm": "#e8590c", "replay-2020": "#1971c2", "replay-2022": "#862e9c" };
const TARGET_SHARE = 95;
const TARGET_RESPONSE_MIN = 60;
const TEXT_COLUMNS = new Set(["scenario", "method"]);
const SVG = "http://www.w3.org/2000/svg";
const W = 420, H = 230, PAD = { left: 44, right: 12, top: 12, bottom: 34 };

function svg(tag, attrs, text) {
  const el = document.createElementNS(SVG, tag);
  for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
  if (text !== undefined) el.textContent = text;
  return el;
}

function records({ columns, rows }) {
  return rows.map((row) => Object.fromEntries(columns.map((c, i) => [c, Number.isNaN(Number(row[i])) ? row[i] : Number(row[i])])));
}

function lineChart(series, xs, yMax, label) {
  const x = (v) => PAD.left + (xs.indexOf(v) / (xs.length - 1)) * (W - PAD.left - PAD.right);
  const y = (v) => H - PAD.bottom - (v / yMax) * (H - PAD.top - PAD.bottom);
  const root = svg("svg", { viewBox: `0 0 ${W} ${H}`, role: "img", "aria-label": label });
  for (let i = 0; i <= 4; i++) {
    const v = (yMax * i) / 4;
    root.append(svg("line", { x1: PAD.left, x2: W - PAD.right, y1: y(v), y2: y(v), stroke: "#e9ecef" }));
    root.append(svg("text", { x: PAD.left - 6, y: y(v) + 4, "text-anchor": "end", fill: "#5b6475" }, Math.round(v)));
  }
  for (const v of xs) root.append(svg("text", { x: x(v), y: H - 14, "text-anchor": "middle", fill: "#5b6475" }, v));
  root.append(svg("text", { x: (PAD.left + W) / 2, y: H - 1, "text-anchor": "middle", fill: "#5b6475" }, "boats"));
  for (const s of series) {
    const points = s.points.map((p) => `${x(p.x)},${y(p.y)}`).join(" ");
    root.append(svg("polyline", { points, fill: "none", stroke: s.color, "stroke-width": 2.5 }));
    for (const p of s.points) root.append(svg("circle", { cx: x(p.x), cy: y(p.y), r: 3.5, fill: s.color }));
  }
  return root;
}

function legend(names) {
  const box = document.createElement("p");
  box.className = "chart-legend";
  for (const name of names) {
    const key = document.createElement("span");
    key.className = "series-key";
    key.style.background = COLORS[name] || "#495057";
    box.append(key, name, " ");
  }
  return box;
}

function item(text) {
  const li = document.createElement("li");
  li.textContent = text;
  return li;
}

function duration(min) {
  return min >= 120 ? `${(min / 60).toFixed(1)} h` : `${min.toFixed(0)} min`;
}

function fleetFinding(name, rows) {
  const enough = rows.find((r) => r.served_pct >= TARGET_SHARE && r.avg_response_min <= TARGET_RESPONSE_MIN);
  const current = rows.find((r) => r.boats === 10);
  const now = current ? ` The default 10 boats serve ${current.served_pct.toFixed(0)}%, averaging ` +
    `${duration(current.avg_response_min)}.` : "";
  if (!enough) {
    const best = rows.at(-1);
    return `${name}: even ${best.boats} boats serve ${best.served_pct.toFixed(0)}% of calls, averaging ` +
      `${duration(best.avg_response_min)}.${now}`;
  }
  return `${name}: ${enough.boats} boats serve ${enough.served_pct.toFixed(0)}% of ${enough.calls} calls within ` +
    `${duration(enough.avg_response_min)} on average.${now}`;
}

function showFleet(report) {
  const rows = records(report);
  const byScenario = Map.groupBy(rows, (r) => r.scenario);
  const xs = [...new Set(rows.map((r) => r.boats))].sort((a, b) => a - b);
  const series = (field) => [...byScenario].map(([name, rs]) => ({
    name, color: COLORS[name] || "#495057", points: rs.map((r) => ({ x: r.boats, y: r[field] })),
  }));
  const slowest = Math.max(...rows.map((r) => r.avg_response_min));
  document.getElementById("fleet-served").append(lineChart(series("served_pct"), xs, 100, "Calls served by boats"));
  document.getElementById("fleet-response")
    .append(lineChart(series("avg_response_min"), xs, Math.ceil(slowest / 60) * 60 || 60, "Average response by boats"));
  document.getElementById("fleet-served").after(legend([...byScenario.keys()]));
  document.getElementById("fleet-findings").append(...[...byScenario].map(([name, rs]) => item(fleetFinding(name, rs))));
  document.getElementById("fleet-settings").textContent = `Run settings: ${report.settings.join(" · ")}`;
}

function methodFindings(rows) {
  const byScenario = Map.groupBy(rows, (r) => r.scenario);
  return [...byScenario].map(([name, rs]) => {
    const lp = rs.find((r) => r.method === "lp"), greedy = rs.find((r) => r.method === "greedy");
    if (!lp || !greedy) return `${name}: only one method was run.`;
    const value = lp.gap_pct > 0 ? `LP found ${lp.gap_pct.toFixed(1)}% more total value` : "LP found no more total value";
    const faster = lp.avg_response_min <= greedy.avg_response_min;
    const speed = faster
      ? `and answered no slower on average (${lp.avg_response_min.toFixed(0)} against ${greedy.avg_response_min.toFixed(0)} min)`
      : `but answered slower on average (${lp.avg_response_min.toFixed(0)} against ${greedy.avg_response_min.toFixed(0)} min), ` +
        "because it will take a longer trip to reach a more urgent call";
    return `${name}: ${value} ${speed}.`;
  });
}

function showMethods(report) {
  const rows = records(report);
  const cols = [["scenario", "Scenario"], ["method", "Method"], ["calls", "Calls"], ["served", "Served"],
    ["avg_response_min", "Avg response (min)"], ["worst_response_min", "Worst (min)"], ["reroutes", "Re-routes"],
    ["gap_pct", "LP gap (%)"]];
  const table = document.getElementById("method-table");
  const head = document.createElement("tr");
  for (const [key, title] of cols) {
    head.append(Object.assign(document.createElement("th"), { textContent: title, className: TEXT_COLUMNS.has(key) ? "" : "num" }));
  }
  table.append(head);
  for (const r of rows) {
    const tr = document.createElement("tr");
    for (const [key] of cols) {
      const value = key === "gap_pct" && r.method !== "lp" ? "—" : r[key];
      const td = document.createElement("td");
      td.textContent = typeof value === "number" && !Number.isInteger(value) ? value.toFixed(1) : value;
      if (!TEXT_COLUMNS.has(key)) td.className = "num";
      tr.append(td);
    }
    table.append(tr);
  }
  document.getElementById("method-findings").append(...methodFindings(rows).map(item));
  document.getElementById("method-settings").textContent = `Run settings: ${report.settings.join(" · ")}`;
}

async function load(name, show, target) {
  try {
    show(await getJSON(`/api/reports/${name}`));
  } catch (err) {
    document.getElementById(target).append(item(err.message));
  }
}

load("fleet", showFleet, "fleet-findings");
load("scenarios", showMethods, "method-findings");
