// Supply corridors overlay (project document, section 11): the minimum spanning tree of the relief camps over current
// road times, from /api/supply. It loads when switched on in the layers control and reloads after each flood step
// while shown, so the corridors move as roads close. The flood panel shows its size while the layer is on.
import { getJSON } from "./api.js";

export function supplyLayer(map, panel, events) {
  const layer = L.geoJSON(null, {
    style: { color: "#0ca678", weight: 3, opacity: 0.85 },
    onEachFeature: (feature, line) => line.bindTooltip(`${(feature.properties.travelSec / 60).toFixed(1)} min corridor`),
  });
  const summary = panel.querySelector('[data-flood="supply"]');

  async function load() {
    try {
      const body = await getJSON("/api/supply");
      layer.clearLayers();
      layer.addData(body.corridors);
      const trees = body.components === 1 ? "1 tree" : `${body.components} trees`;
      summary.textContent = `${body.camps} camps · ${trees} · ${(body.totalSec / 3600).toFixed(1)} h`;
    } catch (err) {
      summary.textContent = err.message;
    }
  }

  map.on("overlayadd", (e) => { if (e.layer === layer) load(); });
  map.on("overlayremove", (e) => { if (e.layer === layer) summary.textContent = "—"; });
  events.addEventListener("flood", () => { if (map.hasLayer(layer)) load(); });
  return layer;
}
