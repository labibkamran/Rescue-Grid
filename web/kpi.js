// KPI strip: the handful of numbers a control room watches, laid across the top of the map. It shows the newest
// scenario step from the storm timeline (simulated time, rain source, calls waiting, units busy, units sent that
// step, closed and slow roads), so it costs no request of its own and moves exactly when the timeline does. The
// strip stays on one row; on a narrow map a long value is cut short and its full text kept as the tooltip.
const TILES = [
  ["clock", "Sim time"],
  ["source", "Rain"],
  ["waiting", "Calls waiting"],
  ["busy", "Units busy"],
  ["sent", "Sent this hour"],
  ["closed", "Closed roads"],
  ["slow", "Slow roads"],
];

export function setupKPIs(map) {
  const strip = document.createElement("div");
  strip.className = "kpi-strip";
  strip.setAttribute("role", "status");
  strip.setAttribute("aria-label", "Scenario at a glance");
  for (const [key, title] of TILES) {
    const tile = document.createElement("div");
    tile.className = `kpi kpi-${key}`;
    tile.innerHTML = `<span class="kpi-title"></span><span class="kpi-value" data-kpi="${key}">—</span>`;
    tile.querySelector(".kpi-title").textContent = title;
    strip.append(tile);
  }
  map.getContainer().append(strip);
  L.DomEvent.disableClickPropagation(strip);
  L.DomEvent.disableScrollPropagation(strip);

  const set = (key, text) => {
    const value = strip.querySelector(`[data-kpi="${key}"]`);
    value.textContent = value.title = text;
  };
  return function show(entry) {
    if (!entry) return;
    set("clock", new Date(entry.simTime).toLocaleString([], { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" }));
    set("source", entry.label ? `${entry.mode} · ${entry.label}` : entry.mode);
    set("waiting", entry.waiting.toLocaleString());
    set("busy", entry.busyUnits.toLocaleString());
    set("sent", entry.sent.toLocaleString());
    set("closed", entry.closedRoads.toLocaleString());
    set("slow", entry.slowRoads.toLocaleString());
    strip.classList.toggle("alert", entry.waiting > 0);
  };
}
