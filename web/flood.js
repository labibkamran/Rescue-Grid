// Flood panel and overlay: switches the rain source through /api/flood/mode and redraws flooded roads (orange slow,
// red closed) and stranded roads no ambulance can reach (grey, underneath) whenever the server's event stream
// announces a new flood version. The canvas renderer paints in insertion order, so stranded roads are re-added first
// to stay underneath. Responses can arrive out of order, so a layer older than the one shown is ignored. The returned
// controls let the storm timeline show a past step's flooded roads (live redraws pause meanwhile, and stranded roads,
// which the timeline does not keep, are hidden) and go back to live.
import { getJSON, sendJSON } from "./api.js";

const FLOOD_STYLE = {
  slow: { color: "#f08c00", weight: 4, opacity: 0.9 },
  closed: { color: "#e03131", weight: 5, opacity: 0.95 },
  stranded: { color: "#495057", weight: 3, opacity: 0.55 },
};

export function setupFlood(map, panel, events) {
  const form = panel.querySelector("#flood-form");
  const style = (f) => FLOOD_STYLE[f.properties.state];
  const strandedLayer = L.geoJSON(null, { interactive: false, style }).addTo(map);
  const floodLayer = L.geoJSON(null, { interactive: false, style }).addTo(map);
  let shownVersion = -1;

  let past = false;

  async function refreshLayer() {
    const [flood, stranded] = await Promise.all([getJSON("/api/flood"), getJSON("/api/zones/stranded")]);
    if (past || flood.version <= shownVersion) return;
    shownVersion = flood.version;
    strandedLayer.clearLayers().addData(stranded.roads);
    floodLayer.clearLayers().addData(flood.roads);
    setText(panel, "slow", flood.slowRoads.toLocaleString());
    setText(panel, "closed", flood.closedRoads.toLocaleString());
    setText(panel, "stranded", stranded.vertices.toLocaleString());
  }

  form.mode.addEventListener("change", () => showModeFields(form));
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    try {
      showStatus(panel, await sendJSON("POST", "/api/flood/mode", modeRequest(form)));
      say(panel, "");
    } catch (err) {
      say(panel, err.message);
    }
  });
  events.addEventListener("flood", (e) => {
    showStatus(panel, JSON.parse(e.data));
    refreshLayer().catch((err) => say(panel, err.message));
  });

  getJSON("/api/flood/mode").then((mode) => {
    fillReplays(form.replay, mode.replays);
    showStatus(panel, mode);
    showModeFields(form);
    return refreshLayer();
  }).catch((err) => say(panel, err.message));

  return {
    showPast(roads) {
      past = true;
      strandedLayer.clearLayers();
      floodLayer.clearLayers().addData(roads);
    },
    showLive() {
      past = false;
      shownVersion = -1;
      refreshLayer().catch((err) => say(panel, err.message));
    },
  };
}

function modeRequest(form) {
  const mode = form.mode.value;
  if (mode === "storm") return { mode, peakMMPerHour: Number(form.peak.value) };
  if (mode === "replay") return { mode, replay: form.replay.value };
  return { mode };
}

function showModeFields(form) {
  for (const field of form.querySelectorAll("[data-for]")) {
    field.hidden = field.dataset.for !== form.mode.value;
  }
}

function fillReplays(select, names) {
  for (const name of names) select.add(new Option(name, name));
}

function showStatus(panel, status) {
  const source = status.label ? `${status.mode} · ${status.label}` : status.mode;
  const hour = status.hours ? `${status.hour + 1} of ${status.hours}` : "—";
  const at = status.rainAt ? new Date(status.rainAt).toLocaleString() : "—";
  setText(panel, "source", source);
  setText(panel, "hour", hour);
  setText(panel, "at", at);
  setText(panel, "version", String(status.version));
}

function setText(panel, key, text) {
  panel.querySelector(`[data-flood="${key}"]`).textContent = text;
}

function say(panel, text) {
  panel.querySelector("#flood-status").textContent = text;
}
