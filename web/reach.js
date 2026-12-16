// Hospital reach layer: colours the city by minutes for help to reach it from the nearest hospital (GET /api/reach),
// green under 5 minutes to red past 30, dark where water has cut a cell off. It is an overlay in the layer control;
// while on, it reloads after every flood step, so reach visibly shrinks as roads close. Cells draw on their own
// canvas in a pane under the roads, so roads, calls and units stay on top. The panel shows the median and the share
// of cells within TARGET_MIN minutes.
import { getJSON } from "./api.js";

const BANDS = [[5, "#2b8a3e"], [10, "#74b816"], [15, "#fab005"], [20, "#f76707"], [30, "#e03131"], [Infinity, "#a61e4d"]];
const CUT_OFF = "#212529";
const TARGET_MIN = 15;

const colorFor = (minutes) => (minutes === null ? CUT_OFF : BANDS.find(([upTo]) => minutes <= upTo)[1]);

export function reachLayer(map, panel, events) {
  map.createPane("reach").style.zIndex = 350;
  const renderer = L.canvas({ pane: "reach" });
  const layer = L.layerGroup();
  const say = (text) => { panel.querySelector("#reach-status").textContent = text; };
  let loading = false;

  async function load() {
    if (loading || !map.hasLayer(layer)) return;
    loading = true;
    try {
      const reach = await getJSON("/api/reach?vehicle=ambulance");
      if (!map.hasLayer(layer)) return;
      draw(reach);
      say(summary(reach));
    } catch (err) {
      say(err.message);
    } finally {
      loading = false;
    }
  }

  function draw({ cells, cellDeg }) {
    const half = cellDeg / 2;
    layer.clearLayers();
    for (const [lat, lon, minutes] of cells) {
      L.rectangle([[lat - half, lon - half], [lat + half, lon + half]], {
        renderer, stroke: false, fillColor: colorFor(minutes), fillOpacity: 0.5, interactive: false,
      }).addTo(layer);
    }
  }

  layer.on("add", load);
  layer.on("remove", () => {
    layer.clearLayers();
    say("Turn on “Minutes to nearest hospital” in the layer list.");
  });
  events.addEventListener("flood", load);
  return layer;
}

function summary({ cells, floodVersion }) {
  const minutes = cells.map((c) => c[2]).filter((m) => m !== null).sort((a, b) => a - b);
  const within = minutes.filter((m) => m <= TARGET_MIN).length;
  const cut = cells.length - minutes.length;
  const median = minutes.length ? minutes[Math.floor(minutes.length / 2)].toFixed(1) : "—";
  return `Flood v${floodVersion}: median ${median} min · ${((100 * within) / cells.length).toFixed(0)}% of the city ` +
    `within ${TARGET_MIN} min · ${cut} cells cut off`;
}
