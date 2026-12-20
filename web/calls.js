// Calls panel and markers: every waiting call is a dot coloured by urgency score, and the panel lists the most urgent
// in triage order. Dots pulse (project document, Visualization), faster for higher urgency; they are HTML markers
// rather than canvas circles so CSS can animate them, and the pulse stops under prefers-reduced-motion. A "call" event adds its dot at once; after each scenario step (a "flood" event) the list is
// fetched again, because aging has raised every score. The sort selector re-sorts the same calls with another
// algorithm and shows its runtime. A call a unit was sent to ("assignment" event) loses its dot at once; any other
// call that leaves the queue loses it on the next refresh.
import { getJSON } from "./api.js";

const SHOWN = 12;

function urgency(score) {
  if (score >= 15) return "critical";
  if (score >= 8) return "high";
  return "moderate";
}

const COLORS = { critical: "#c92a2a", high: "#e8590c", moderate: "#f59f00" };
const urgencyColor = (score) => COLORS[urgency(score)];
const ICONS = Object.fromEntries(Object.keys(COLORS).map((level) => [level, L.divIcon({
  className: `call-pulse ${level}`, iconSize: [12, 12], iconAnchor: [6, 6], tooltipAnchor: [6, 0],
})]));

export function setupCalls(map, panel, events) {
  const layer = L.layerGroup().addTo(map);
  const markers = new Map();
  const list = panel.querySelector("#calls-list");
  const select = panel.querySelector("select[name=sort]");
  const say = (text) => { panel.querySelector("#calls-status").textContent = text; };

  function show(call) {
    let marker = markers.get(call.id);
    if (!marker) {
      marker = L.marker([call.lat, call.lon], { icon: ICONS[urgency(call.score)], keyboard: false });
      marker.bindTooltip(() => describe(marker.call));
      markers.set(call.id, marker.addTo(layer));
    }
    marker.call = call;
    if (marker.options.icon !== ICONS[urgency(call.score)]) marker.setIcon(ICONS[urgency(call.score)]);
  }

  async function refresh() {
    const body = await getJSON(`/api/calls?sort=${select.value}`);
    const waiting = new Set(body.calls.map((c) => c.id));
    for (const [id, marker] of markers) {
      if (!waiting.has(id)) { marker.remove(); markers.delete(id); }
    }
    body.calls.forEach(show);
    list.replaceChildren(...body.calls.slice(0, SHOWN).map(listItem));
    say(`${body.calls.length} waiting · ${body.sort} sort ${body.sortMs.toFixed(3)} ms`);
  }

  const refreshOrSay = () => refresh().catch((err) => say(err.message));
  events.addEventListener("call", (e) => show(JSON.parse(e.data)));
  events.addEventListener("assignment", (e) => {
    const { callId } = JSON.parse(e.data);
    markers.get(callId)?.remove();
    markers.delete(callId);
  });
  events.addEventListener("flood", refreshOrSay);
  events.addEventListener("open", refreshOrSay);
  select.addEventListener("change", refreshOrSay);
}

function describe(call) {
  const box = document.createElement("div");
  const title = document.createElement("strong");
  title.textContent = `Call #${call.id} · score ${call.score.toFixed(1)}`;
  const detail = document.createElement("div");
  detail.textContent = `${call.people} people${call.medical ? " · medical" : ""} · water ${call.depthCM.toFixed(0)} cm`;
  box.append(title, detail);
  return box;
}

function listItem(call) {
  const item = document.createElement("li");
  const swatch = document.createElement("span");
  swatch.className = "dot";
  swatch.style.background = urgencyColor(call.score);
  const text = document.createElement("span");
  text.textContent = `#${call.id} · ${call.people}p${call.medical ? " · med" : ""} · ${call.depthCM.toFixed(0)} cm`;
  const score = document.createElement("span");
  score.className = "score";
  score.textContent = call.score.toFixed(1);
  item.append(swatch, text, score);
  return item;
}
