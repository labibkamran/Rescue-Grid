// Operations view: loads graph statistics and facilities from the API and draws them on a Leaflet map. Facility
// names come from OpenStreetMap, so they are inserted with textContent and never parsed as HTML.
"use strict";

const KARACHI = [24.89, 67.07];
const COLORS = { hospital: "#c92a2a", camp: "#1864ab" };

const map = L.map("map", { preferCanvas: true }).setView(KARACHI, 11);
L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
  maxZoom: 19,
  attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
}).addTo(map);

async function getJSON(path) {
  const res = await fetch(path);
  if (!res.ok) throw new Error(`${path}: HTTP ${res.status}`);
  return res.json();
}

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
    }).bindPopup(facilityPopup(f)).addTo(map);
  }
}

async function main() {
  try {
    const [stats, facilities] = await Promise.all([getJSON("/api/graph/stats"), getJSON("/api/facilities")]);
    showStats(stats);
    showFacilities(facilities);
  } catch (err) {
    document.getElementById("status").textContent = `Could not load data: ${err.message}`;
  }
}

main();
