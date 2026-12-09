// Tracked routes: routes the server keeps valid as the flood changes. Each is drawn as a dashed line and listed with
// its travel time and the flood version it was computed on; a "route" event from the server's stream redraws it in
// place, which is how a route visibly bends around a road the moment it closes.
import { getJSON, sendJSON } from "./api.js";

const TRACK_STYLE = { color: "#5f3dc4", weight: 4, opacity: 0.85, dashArray: "8 6" };

export function setupTracking(map, panel, events) {
  const list = panel.querySelector("#tracked-list");
  const say = (text) => { panel.querySelector("#tracked-status").textContent = text; };
  const shown = new Map();

  function show(route) {
    let entry = shown.get(route.id);
    if (!entry) {
      entry = { line: L.geoJSON(null, { style: TRACK_STYLE, interactive: false }).addTo(map), item: listItem(route.id) };
      list.append(entry.item);
      shown.set(route.id, entry);
    }
    entry.line.clearLayers();
    if (route.reachable) entry.line.addData(route.path);
    entry.item.querySelector(".summary").textContent = summary(route);
  }

  async function untrack(id) {
    try {
      await sendJSON("DELETE", `/api/routes/${id}`);
    } catch (err) {
      say(err.message);
    }
    const entry = shown.get(id);
    entry?.line.remove();
    entry?.item.remove();
    shown.delete(id);
  }

  function listItem(id) {
    const item = document.createElement("li");
    const text = document.createElement("span");
    text.className = "summary";
    const remove = document.createElement("button");
    remove.type = "button";
    remove.className = "quiet";
    remove.textContent = "Stop";
    remove.addEventListener("click", () => untrack(id));
    item.append(text, remove);
    return item;
  }

  events.addEventListener("route", (e) => show(JSON.parse(e.data)));
  getJSON("/api/routes").then((routes) => routes.forEach(show)).catch((err) => say(err.message));

  return {
    async track(query) {
      try {
        show(await sendJSON("POST", `/api/routes?${query}`));
        say("");
      } catch (err) {
        say(err.message);
      }
    },
  };
}

function summary(route) {
  const time = route.reachable ? `${(route.travelTimeSec / 60).toFixed(1)} min` : "cut off by flood";
  return `#${route.id} ${route.vehicle}: ${time} · flood v${route.floodVersion}`;
}
