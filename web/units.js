// Fleet panel and unit markers: each ambulance (A) and boat (B) is a small badge on the map, filled while busy, with
// its current leg drawn as a dashed line. "unit_move" events replace a unit's state, so units follow their trips
// without polling; every unit is loaded again whenever the stream opens, which covers events missed while it was
// down. The dispatch form runs one round now with the chosen method (which later scenario steps then use).
// Every round, manual or from a scenario step, arrives as a "round" event and fills the round fields; LP rounds also
// add to a session total of the LP's value beside what greedy would have scored on the same rounds, drawn as two
// bars, so the LP's advantage builds up live. An "assignment" event is how the calls panel learns a call was served.
import { getJSON, sendJSON } from "./api.js";

const LABEL = { ambulance: "A", boat: "B" };
const LEG_COLOR = { ambulance: "#2b8a3e", boat: "#0b7285" };
const STATUS_TEXT = { idle: "idle", to_call: "to call", to_facility: "to facility" };

export function setupUnits(map, panel, events) {
  const layer = L.layerGroup().addTo(map);
  const units = new Map();
  const form = panel.querySelector("#dispatch-form");
  const say = (text) => { panel.querySelector("#dispatch-status").textContent = text; };
  const field = (key, text) => { panel.querySelector(`[data-dispatch="${key}"]`).textContent = text; };

  function show(unit) {
    let entry = units.get(unit.id);
    if (!entry) {
      entry = { marker: L.marker([unit.lat, unit.lon]), leg: L.polyline([], { dashArray: "4 4", weight: 2 }) };
      entry.marker.bindTooltip(() => describe(entry.unit));
      entry.leg.addTo(layer);
      entry.marker.addTo(layer);
      units.set(unit.id, entry);
    }
    entry.unit = unit;
    entry.marker.setLatLng([unit.lat, unit.lon]);
    entry.marker.setIcon(L.divIcon({
      className: `unit ${unit.kind}${unit.status === "idle" ? "" : " busy"}${unit.stuck ? " stuck" : ""}`,
      html: LABEL[unit.kind] || "?",
      iconSize: [16, 16],
    }));
    entry.leg.setLatLngs(unit.status === "idle" ? [] : unit.path.coordinates.map(([lon, lat]) => [lat, lon]));
    entry.leg.setStyle({ color: LEG_COLOR[unit.kind] });
    count();
  }

  function count() {
    const tally = { idle: 0, to_call: 0, to_facility: 0 };
    for (const { unit } of units.values()) tally[unit.status]++;
    field("fleet", `${tally.idle} idle · ${tally.to_call} to call · ${tally.to_facility} to facility`);
  }

  const session = { lp: 0, greedy: 0, rounds: 0 };

  function showRound(round) {
    field("sent", `${round.assignments.length} sent · ${round.unserved} left waiting`);
    field("objective", `${round.objective.toFixed(0)} (greedy ${round.greedyObjective.toFixed(0)})`);
    field("pivots", round.method === "lp" ? `${round.pivots} in ${round.solves} solve(s)` : "—");
    field("runtime", `${round.runtimeMs.toFixed(1)} ms`);
    if (round.method !== "lp" || round.assignments.length === 0) return;
    session.lp += round.objective;
    session.greedy += round.greedyObjective;
    session.rounds++;
    showSession();
  }

  function showSession() {
    const top = Math.max(session.lp, session.greedy, 1);
    panel.querySelector("[data-session=lp]").style.width = `${(100 * Math.max(session.lp, 0)) / top}%`;
    panel.querySelector("[data-session=greedy]").style.width = `${(100 * Math.max(session.greedy, 0)) / top}%`;
    const gap = session.greedy > 0 ? (100 * (session.lp - session.greedy)) / session.greedy : 0;
    field("session", `${gap >= 0 ? "+" : ""}${gap.toFixed(1)}% over ${session.rounds} LP round(s)`);
  }

  async function dispatchNow(event) {
    event.preventDefault();
    say("Dispatching…");
    try {
      const round = await sendJSON("POST", `/api/dispatch?method=${form.elements.method.value}`);
      say(`Later steps dispatch with ${round.method === "lp" ? "the LP" : "greedy"}.`);
    } catch (err) {
      say(err.message);
    }
  }

  events.addEventListener("unit_move", (e) => show(JSON.parse(e.data)));
  events.addEventListener("round", (e) => showRound(JSON.parse(e.data)));
  form.addEventListener("submit", dispatchNow);
  events.addEventListener("open", () => {
    getJSON("/api/units").then((all) => all.forEach(show)).catch((err) => say(err.message));
  });
}

function describe(unit) {
  const box = document.createElement("div");
  const title = document.createElement("strong");
  title.textContent = `${unit.kind === "boat" ? "Boat" : "Ambulance"} #${unit.id} · ${unit.capacity} seats`;
  const detail = document.createElement("div");
  if (unit.status === "idle") {
    detail.textContent = "idle";
  } else if (unit.stuck) {
    detail.textContent = `${STATUS_TEXT[unit.status]} · cut off by water, waiting`;
  } else {
    const target = unit.status === "to_call" ? `call #${unit.callId}` : `facility #${unit.facilityId}`;
    detail.textContent = `to ${target} · ${(unit.legSec / 60).toFixed(1)} min left`;
  }
  box.append(title, detail);
  return box;
}
