// Guided demo: a card over the map that walks a first-time viewer through the engine in eight steps, Back and Next
// at their own pace. Each step does something real rather than describing it: it starts an 80 mm/h storm on the
// running clock, turns on the hospital-reach layer, and routes an ambulance from Korangi to the nearest hospital by
// clicking the map and the route panel's own button, so what the viewer sees is the live engine. The panel section a
// step talks about is scrolled into view and outlined. The demo changes the server's flood and clock like the panel
// controls do; Exit leaves that state as it is.
import { sendJSON } from "./api.js";

const KARACHI = [24.89, 67.07];
const KORANGI = [24.835, 67.13];
const DEMO_PEAK_MM = 80;
const DEMO_TICK_SEC = 1.5;

export function setupDemo(map, panel, reach) {
  const card = document.createElement("div");
  card.className = "demo-card";
  card.hidden = true;
  card.setAttribute("role", "dialog");
  card.setAttribute("aria-label", "Guided demo");
  card.innerHTML = `
    <div class="demo-progress"></div>
    <h2 class="demo-title"></h2>
    <p class="demo-text"></p>
    <div class="demo-buttons">
      <button type="button" data-demo="back">Back</button>
      <button type="button" data-demo="next">Next</button>
      <button type="button" data-demo="exit" class="quiet">Exit</button>
    </div>`;
  map.getContainer().append(card);
  L.DomEvent.disableClickPropagation(card);
  L.DomEvent.disableScrollPropagation(card);

  const steps = demoSteps(map, panel, reach);
  let at = 0;

  async function show(i) {
    at = i;
    const step = steps[i];
    card.querySelector(".demo-progress").textContent = `Step ${i + 1} of ${steps.length}`;
    card.querySelector(".demo-title").textContent = step.title;
    card.querySelector(".demo-text").textContent = step.text;
    card.querySelector("[data-demo=back]").disabled = i === 0;
    card.querySelector("[data-demo=next]").textContent = i === steps.length - 1 ? "Finish" : "Next";
    spotlight(panel, step.section);
    try {
      await step.run?.();
    } catch (err) {
      card.querySelector(".demo-text").textContent = `${step.text} (${err.message})`;
    }
  }

  function close() {
    card.hidden = true;
    spotlight(panel, null);
  }

  card.querySelector("[data-demo=back]").addEventListener("click", () => show(at - 1));
  card.querySelector("[data-demo=next]").addEventListener("click", () => (at === steps.length - 1 ? close() : show(at + 1)));
  card.querySelector("[data-demo=exit]").addEventListener("click", close);
  panel.querySelector("#demo-start").addEventListener("click", () => {
    card.hidden = false;
    show(0);
  });
}

function demoSteps(map, panel, reach) {
  return [
    {
      title: "Karachi as a road graph",
      text: "Every road in the OpenStreetMap extract is an edge with a travel time: 204,570 intersections and 562,534 " +
        "road segments in one connected graph. Blue lines are the arterial roads; dark squares are the ambulance and " +
        "fire stations where the fleet starts.",
      section: "#graph-heading",
      run: () => map.flyTo(KARACHI, 11),
    },
    {
      title: "A storm moves in",
      text: `An ${DEMO_PEAK_MM} mm/h storm crosses the city from west to east, one simulated hour every ` +
        `${DEMO_TICK_SEC} s. Each hour the flood model rebuilds every edge's multiplier: orange roads are slow, red ` +
        "roads are closed, grey ones are cut off from every hospital.",
      section: "#flood-heading",
      run: async () => {
        await sendJSON("POST", "/api/flood/mode", { mode: "storm", peakMMPerHour: DEMO_PEAK_MM });
        await sendJSON("POST", "/api/sim/start", { tickSec: DEMO_TICK_SEC });
      },
    },
    {
      title: "Who can still reach a hospital?",
      text: "Each cell shows how many minutes an ambulance needs from the nearest hospital, from one multi-source " +
        "Dijkstra over the flooded graph. Watch the green shrink and dark, cut-off cells appear as roads close.",
      section: "#reach-heading",
      run: () => map.addLayer(reach),
    },
    {
      title: "Calls, ranked by urgency",
      text: "Synthetic emergency calls arrive from flooded areas. A max-heap keeps them in triage order, and waiting " +
        "calls age upwards so none waits forever. Red dots pulse fastest; the list re-sorts with the algorithm you pick.",
      section: "#calls-heading",
      run: () => map.removeLayer(reach),
    },
    {
      title: "Dispatch: the simplex method against greedy",
      text: "Each hour a linear program, solved by our own simplex, assigns ambulances and boats to calls and calls to " +
        "hospitals and camps with room. The bars add up what the LP scored beside what nearest-unit greedy would " +
        "have scored on the same rounds.",
      section: "#fleet-heading",
    },
    {
      title: "The fastest safe route",
      text: "An ambulance in Korangi asks for the nearest hospital. The search runs on the current flood: closed roads " +
        "are impassable, slow ones cost more. The panel shows travel time, vertices expanded and runtime.",
      section: "#route-heading",
      run: () => routeFromKorangi(map, panel),
    },
    {
      title: "Rewind the storm",
      text: "The timeline under the map records every step. Drag its slider back to see the flooded roads of any " +
        "earlier hour, then press Live to return. The strip across the top keeps the current numbers in view.",
      section: null,
      run: () => map.flyTo(KARACHI, 11),
    },
    {
      title: "Look inside the algorithms",
      text: "The links under the title open the search visualizer (Dijkstra, A* and ALT step by step), the heap and " +
        "simplex replays, the benchmarks against their theoretical bounds, and the scenario reports.",
      section: "header",
    },
  ];
}

function routeFromKorangi(map, panel) {
  panel.querySelector("#route-clear").click();
  panel.querySelector("select[name=vehicle]").value = "ambulance";
  map.flyTo(KORANGI, 13);
  map.fire("click", { latlng: L.latLng(KORANGI) });
  panel.querySelector("[data-nearest=hospital]").click();
}

function spotlight(panel, selector) {
  for (const el of panel.querySelectorAll(".spotlight")) el.classList.remove("spotlight");
  if (!selector) return;
  const target = panel.querySelector(selector);
  const section = target.closest("section") || target;
  section.classList.add("spotlight");
  section.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth", block: "nearest" });
}
