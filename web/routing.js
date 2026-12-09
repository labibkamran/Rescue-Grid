// Route panel: the first map click sets the start, the second the destination, and the route is fetched with the
// chosen algorithm. "Nearest hospital" and "Nearest camp" route from the start to the closest facility by travel
// time. Results show the numbers the benchmarks care about: travel time, vertices expanded and runtime.
import { getJSON, latLonParam } from "./api.js";

const ROUTE_STYLE = { color: "#2b8a3e", weight: 5, opacity: 0.85 };

export function setupRouting(map, panel) {
  const state = { start: null, end: null, layers: L.layerGroup().addTo(map) };
  const show = (text) => { panel.querySelector("#route-status").textContent = text; };

  map.on("click", (e) => {
    if (!state.start || state.end) {
      clear(state, panel);
      state.start = L.circleMarker(e.latlng, { radius: 7, color: "#2b8a3e" }).addTo(state.layers);
      show("Start set. Click the destination, or pick a nearest facility.");
      return;
    }
    state.end = L.circleMarker(e.latlng, { radius: 7, color: "#e8590c" }).addTo(state.layers);
    const algo = panel.querySelector("input[name=algo]:checked").value;
    const query = `from=${latLonParam(state.start.getLatLng())}&to=${latLonParam(e.latlng)}&algo=${algo}`;
    drawRoute(state, panel, `/api/route?${query}`, show);
  });

  for (const button of panel.querySelectorAll("[data-nearest]")) {
    button.addEventListener("click", () => {
      if (!state.start) return show("Click the map to set a start point first.");
      const from = latLonParam(state.start.getLatLng());
      drawRoute(state, panel, `/api/route/nearest?from=${from}&kind=${button.dataset.nearest}`, show);
    });
  }
  panel.querySelector("#route-clear").addEventListener("click", () => {
    clear(state, panel);
    show("Click the map to set a start point.");
  });
}

async function drawRoute(state, panel, url, show) {
  show("Routing…");
  try {
    const body = await getJSON(url);
    const result = body.route || body;
    state.path?.remove();
    state.path = L.geoJSON(result.path, { style: ROUTE_STYLE }).addTo(state.layers);
    showResult(panel, result, body.facility);
    show(body.facility ? "" : "Click the map to start a new route.");
  } catch (err) {
    show(err.message);
  }
}

function showResult(panel, r, facility) {
  const values = {
    facility: facility ? facility.name : "—",
    time: `${(r.travelTimeSec / 60).toFixed(1)} min`,
    length: `${(r.lengthM / 1000).toFixed(2)} km`,
    expanded: r.verticesExpanded.toLocaleString(),
    runtime: `${r.runtimeMs.toFixed(1)} ms (${r.algo})`,
  };
  for (const [key, text] of Object.entries(values)) {
    panel.querySelector(`[data-route="${key}"]`).textContent = text;
  }
}

function clear(state, panel) {
  state.layers.clearLayers();
  state.start = state.end = state.path = null;
  for (const dd of panel.querySelectorAll("[data-route]")) dd.textContent = "—";
}
