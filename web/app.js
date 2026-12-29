// Operations view: loads graph statistics, the engine's arterial road edges, facilities and depots from the API and
// draws them on a Leaflet map, then wires up the clock, flood, calls, fleet and route panels. One EventSource carries the
// server's live updates to every panel; the browser reconnects it on its own after a dropped connection, and panels
// that follow events load their full state each time it opens.
import { getJSON } from "./api.js";
import { setupKPIs } from "./kpi.js";
import { setupCalls } from "./calls.js";
import { setupFacilities } from "./facilities.js";
import { setupFlood } from "./flood.js";
import { setupRouting } from "./routing.js";
import { reachLayer } from "./reach.js";
import { setupClock } from "./simclock.js";
import { setupDemo } from "./demo.js";
import { supplyLayer } from "./supply.js";
import { setupTimeline } from "./timeline.js";
import { setupTracking } from "./tracked.js";
import { setupUnits } from "./units.js";

const KARACHI = [24.89, 67.07];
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

const DEPOT_LABEL = { ambulance: "Ambulance station", boat: "Fire station (boats)" };

function showDepots(depots) {
  for (const d of depots) {
    const icon = L.divIcon({ className: `depot ${d.kind}`, iconSize: [12, 12], iconAnchor: [6, 6] });
    const tip = document.createElement("div");
    const name = document.createElement("strong");
    name.textContent = d.name;
    tip.append(name, document.createElement("br"), DEPOT_LABEL[d.kind]);
    L.marker([d.lat, d.lon], { icon, keyboard: false }).bindTooltip(tip).addTo(map);
  }
}

function roadLayer(roads) {
  return L.geoJSON(roads, {
    interactive: false,
    style: (feature) => ({ color: "#748ffc", opacity: 0.5, weight: ROAD_WEIGHT[feature.properties.class] }),
  });
}

async function main(supply, reach) {
  try {
    const [stats, roads, depots] = await Promise.all([
      getJSON("/api/graph/stats"), getJSON("/api/graph/roads"), getJSON("/api/depots"),
    ]);
    showStats(stats);
    const arterials = roadLayer(roads).addTo(map);
    const overlays = {
      "Engine arterial roads": arterials,
      "Supply corridors between camps (MST)": supply,
      "Minutes to nearest hospital": reach,
    };
    L.control.layers(null, overlays, { collapsed: false }).addTo(map);
    await setupFacilities(map, panel, events);
    showDepots(depots);
  } catch (err) {
    document.getElementById("status").textContent = `Could not load data: ${err.message}`;
  }
}

const panel = document.getElementById("panel");
const events = new EventSource("/api/events");
setupClock(panel, events);
setupTimeline(map, events, setupFlood(map, panel, events), setupKPIs(map));
setupCalls(map, panel, events);
setupUnits(map, panel, events);
const routing = setupRouting(map, panel, setupTracking(map, panel, events));
const reach = reachLayer(map, panel, events);
const supply = supplyLayer(map, panel, events);
main(supply, reach);
setupDemo(map, panel, events, { reach, supply, routing });
