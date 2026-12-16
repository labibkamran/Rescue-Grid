// Storm timeline: a strip along the bottom of the map that charts every recorded scenario step (GET /api/timeline),
// closed roads in red and calls waiting in orange, each scaled to its own peak, with a slider to scrub back through
// the storm. Picking a past step redraws that step's flooded roads (GET /api/timeline/{step}/roads) through the flood
// module's controls; Live, or dragging back to the newest step, returns to the live map. The timeline reloads after
// every flood event and stays on the newest step while live, handing that newest step to onLatest (the KPI strip).
// It is a Leaflet control, so map drags and wheel zooms stop at its edge.
import { getJSON } from "./api.js";

const SVG = "http://www.w3.org/2000/svg";
const W = 600, H = 44;

export function setupTimeline(map, events, flood, onLatest) {
  const box = L.DomUtil.create("div", "timeline");
  box.innerHTML = `
    <div class="timeline-head">
      <strong>Storm timeline</strong>
      <span class="timeline-label" role="status"></span>
      <button type="button" class="timeline-live" disabled>Live</button>
    </div>
    <svg class="timeline-chart" viewBox="0 0 ${W} ${H}" preserveAspectRatio="none" aria-hidden="true"></svg>
    <input class="timeline-slider" type="range" min="0" max="0" value="0" aria-label="Scenario step to show">
    <div class="timeline-key"><span class="key closed"></span>closed roads <span class="key waiting"></span>calls waiting</div>`;
  const control = L.control({ position: "bottomleft" });
  control.onAdd = () => box;
  control.addTo(map);
  L.DomEvent.disableClickPropagation(box);
  L.DomEvent.disableScrollPropagation(box);

  const slider = box.querySelector(".timeline-slider");
  const live = box.querySelector(".timeline-live");
  const label = box.querySelector(".timeline-label");
  const chart = box.querySelector(".timeline-chart");
  let entries = [];
  let following = true;

  async function reload() {
    entries = (await getJSON("/api/timeline")).entries;
    onLatest(entries.at(-1));
    slider.max = Math.max(entries.length - 1, 0);
    if (following) slider.value = slider.max;
    draw();
    describe();
  }

  function draw() {
    chart.replaceChildren();
    if (entries.length < 2) return;
    const x = (i) => (i / (entries.length - 1)) * W;
    for (const [field, cls] of [["closedRoads", "closed"], ["waiting", "waiting"]]) {
      const peak = Math.max(1, ...entries.map((e) => e[field]));
      const points = entries.map((e, i) => `${x(i)},${H - 2 - (e[field] / peak) * (H - 4)}`).join(" ");
      chart.append(svgEl("polyline", { points, class: cls }));
    }
    const at = x(Number(slider.value));
    chart.append(svgEl("line", { x1: at, x2: at, y1: 0, y2: H, class: "cursor" }));
  }

  function describe() {
    const e = entries[Number(slider.value)];
    if (!e) {
      label.textContent = "No scenario steps yet: start the clock and pick a rain source.";
      return;
    }
    const when = new Date(e.simTime).toLocaleString([], { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" });
    const source = e.label ? `${e.mode} ${e.label}` : e.mode;
    label.textContent = `Step ${e.step} · ${when} · ${source} · ${e.closedRoads.toLocaleString()} closed · ` +
      `${e.waiting} waiting · ${e.sent} sent${following ? " · live" : ""}`;
  }

  async function pick() {
    following = Number(slider.value) === entries.length - 1;
    live.disabled = following;
    draw();
    describe();
    if (following) {
      flood.showLive();
      return;
    }
    const step = entries[Number(slider.value)].step;
    try {
      const roads = await getJSON(`/api/timeline/${step}/roads`);
      if (!following && entries[Number(slider.value)]?.step === step) flood.showPast(roads.roads);
    } catch (err) {
      label.textContent = err.message;
    }
  }

  slider.addEventListener("input", pick);
  live.addEventListener("click", () => {
    slider.value = slider.max;
    pick();
  });
  events.addEventListener("flood", () => reload().catch((err) => { label.textContent = err.message; }));
  reload().catch((err) => { label.textContent = err.message; });
}

function svgEl(tag, attrs) {
  const el = document.createElementNS(SVG, tag);
  for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
  return el;
}
