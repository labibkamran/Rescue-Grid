// Hospitals and relief camps with capacity bars (project document, Visualization: facility load). Each facility is a
// dot whose tooltip shows a bar of the people it holds against its capacity; a facility at FULL_SHARE or more gets a
// red ring. The panel lists the SHOWN fullest. The server sends an "occupancy" event (facility id -> people) after
// every round that sent units, so bars fill as rescues are planned; they are read again whenever the stream opens, in
// case one was missed. Names come from OpenStreetMap, so they are
// inserted with textContent and never parsed as HTML.
import { getJSON } from "./api.js";

const COLORS = { hospital: "#862e9c", camp: "#1864ab" };
const FULL_SHARE = 0.9;
const SHOWN = 6;

export function setupFacilities(map, panel, events) {
  const list = panel.querySelector("#facility-list");
  const shown = new Map();

  function draw(f) {
    const marker = L.circleMarker([f.lat, f.lon], {
      radius: f.kind === "hospital" ? 6 : 4, color: "#fff", weight: 1, fillColor: COLORS[f.kind], fillOpacity: 0.9,
    }).addTo(map);
    marker.bindTooltip(() => describe(marker.facility));
    shown.set(f.id, marker);
    fill(marker, f);
  }

  function fill(marker, f) {
    marker.facility = f;
    const full = share(f) >= FULL_SHARE;
    marker.setStyle({ color: full ? "#e03131" : "#fff", weight: full ? 3 : 1 });
  }

  function showFullest() {
    const fullest = [...shown.values()].map((m) => m.facility).filter((f) => f.occupied > 0)
      .sort((a, b) => share(b) - share(a)).slice(0, SHOWN);
    list.replaceChildren(...fullest.map(listItem));
    if (fullest.length === 0) list.replaceChildren(hint("No one has been sent to a facility yet."));
  }

  function refill(occupancy) {
    for (const [id, occupied] of occupancy) {
      const marker = shown.get(Number(id));
      if (marker) fill(marker, { ...marker.facility, occupied });
    }
    showFullest();
  }

  events.addEventListener("occupancy", (e) => refill(Object.entries(JSON.parse(e.data))));
  events.addEventListener("open", () => {
    getJSON("/api/facilities").then((facilities) => refill(facilities.map((f) => [f.id, f.occupied])))
      .catch((err) => list.replaceChildren(hint(err.message)));
  });

  return getJSON("/api/facilities").then((facilities) => {
    facilities.forEach(draw);
    showFullest();
  });
}

function share(f) { return f.capacity > 0 ? f.occupied / f.capacity : 1; }

function bar(f) {
  const track = document.createElement("div");
  track.className = "bar";
  track.setAttribute("role", "img");
  track.setAttribute("aria-label", `${f.occupied} of ${f.capacity} places used`);
  const used = document.createElement("span");
  used.style.width = `${Math.min(100, share(f) * 100).toFixed(1)}%`;
  if (share(f) >= FULL_SHARE) used.className = "full";
  track.append(used);
  return track;
}

function describe(f) {
  const box = document.createElement("div");
  box.className = "facility-tip";
  const name = document.createElement("strong");
  name.textContent = f.name;
  const detail = document.createElement("div");
  detail.textContent = `${f.kind} · ${f.occupied} / ${f.capacity} people`;
  box.append(name, detail, bar(f));
  return box;
}

function listItem(f) {
  const item = document.createElement("li");
  const name = document.createElement("span");
  name.className = "name";
  name.textContent = f.name;
  const count = document.createElement("span");
  count.className = "score";
  count.textContent = `${f.occupied}/${f.capacity}`;
  item.append(name, count, bar(f));
  return item;
}

function hint(text) {
  const item = document.createElement("li");
  item.className = "hint";
  item.textContent = text;
  return item;
}
