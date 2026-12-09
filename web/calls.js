// Calls panel and markers: every waiting call is a dot coloured by urgency score, and the panel lists the most urgent
// in triage order. A "call" event adds its dot at once; after each scenario step (a "flood" event) the list is
// fetched again, because aging has raised every score. The sort selector re-sorts the same calls with another
// algorithm and shows its runtime. A call a unit was sent to ("assignment" event) loses its dot at once; any other
// call that leaves the queue loses it on the next refresh.
import { getJSON } from "./api.js";

const SHOWN = 12;

function urgencyColor(score) {
  if (score >= 15) return "#c92a2a";
  if (score >= 8) return "#e8590c";
  return "#f59f00";
}

export function setupCalls(map, panel, events) {
  const layer = L.layerGroup().addTo(map);
  const markers = new Map();
  const list = panel.querySelector("#calls-list");
  const select = panel.querySelector("select[name=sort]");
  const say = (text) => { panel.querySelector("#calls-status").textContent = text; };

  function show(call) {
    let marker = markers.get(call.id);
    if (!marker) {
      marker = L.circleMarker([call.lat, call.lon], { radius: 5, weight: 1, color: "#fff", fillOpacity: 0.95 });
      marker.bindTooltip(() => describe(marker.call));
      markers.set(call.id, marker.addTo(layer));
    }
    marker.call = call;
    marker.setStyle({ fillColor: urgencyColor(call.score) });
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
  select.addEventListener("change", refreshOrSay);
  refreshOrSay();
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
