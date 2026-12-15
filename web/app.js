// Operations view: loads graph statistics, the engine's arterial road edges and facilities from the API and draws
// them on a Leaflet map, then wires up the clock, flood, calls, fleet and route panels. One EventSource carries the
// server's live updates to every panel; the browser reconnects it on its own after a dropped connection. Facility
// names come from OpenStreetMap, so they are inserted with textContent and never parsed as HTML.
import { getJSON } from "./api.js";
import { setupCalls } from "./calls.js";
import { setupFlood } from "./flood.js";
import { setupRouting } from "./routing.js";
import { setupClock } from "./simclock.js";
import { supplyLayer } from "./supply.js";
import { setupTracking } from "./tracked.js";
import { setupUnits } from "./units.js";

const KARACHI = [24.89, 67.07];
const COLORS = { hospital: "#862e9c", camp: "#1864ab" };
const ROAD_WEIGHT = { motorway: 3, trunk: 3, primary: 2, secondary: 1.5 };

const map = L.map("map", { preferCanvas: true }).setView(KARACHI, 11);
L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
  maxZoom: 19,
  attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
}).addTo(map);

function showStats(stats) {
  const format = {
    vertices: (v) => v.toLocaleString(),
    edges: (v) => v.toLocaleString(),
    components: (v) => v.toLocaleString(),
    facilities: (v) => v.toLocaleString(),
    loadMs: (v) => `${v.toFixed(0)} ms`,
  };
  for (const [key, fmt] of Object.entries(format)) {
    document.querySelector(`[data-stat="${key}"]`).textContent = fmt(stats[key]);
  }
}

function facilityPopup(f) {
  const box = document.createElement("div");
  const name = document.createElement("strong");
  name.textContent = f.name;
  const detail = document.createElement("div");
  detail.textContent = `${f.kind} · capacity ${f.capacity}`;
  box.append(name, detail);
  return box;
}

function showFacilities(facilities) {
  for (const f of facilities) {
    L.circleMarker([f.lat, f.lon], {
      radius: f.kind === "hospital" ? 6 : 4,
      color: "#fff",
      weight: 1,
      fillColor: COLORS[f.kind],
      fillOpacity: 0.9,
    }).bindTooltip(facilityPopup(f)).addTo(map);
  }
}

function roadLayer(roads) {
  return L.geoJSON(roads, {
    interactive: false,
    style: (feature) => ({ color: "#3b5bdb", opacity: 0.55, weight: ROAD_WEIGHT[feature.properties.class] }),
  });
}

async function main(supply) {
  try {
    const [stats, roads, facilities] = await Promise.all([
      getJSON("/api/graph/stats"), getJSON("/api/graph/roads"), getJSON("/api/facilities"),
    ]);
    showStats(stats);
    const arterials = roadLayer(roads).addTo(map);
    const overlays = { "Engine arterial roads": arterials, "Supply corridors between camps (MST)": supply };
    L.control.layers(null, overlays, { collapsed: false }).addTo(map);
    showFacilities(facilities);
  } catch (err) {
    document.getElementById("status").textContent = `Could not load data: ${err.message}`;
  }
}

const panel = document.getElementById("panel");
const events = new EventSource("/api/events");
setupClock(panel, events);
setupFlood(map, panel, events);
setupCalls(map, panel, events);
setupUnits(map, panel, events);
setupRouting(map, panel, setupTracking(map, panel, events));
main(supplyLayer(map, panel, events));
