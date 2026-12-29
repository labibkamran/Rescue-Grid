// Scripts for the Run button: one per scenario, each a list of steps the runner (demo.js) plays in order. A step has
// a title, a paragraph on what the engine is doing, a list of what to look at on the map ("look"), the panel or map
// parts to outline ("spot"), how many simulated hours the clock runs while it is shown ("hours", spread over "hold"
// seconds unless "tick" sets the speed) and an optional action ("run") that may return a cleanup for when the step
// ends. The four scenarios share the same steps and differ in their rain, their introduction and, for the replays,
// fast-forwards over the dry hours around the main rain, so the narrated hours are the ones that flood; the routing
// steps come early, while the roads are still under water. The shared steps run 18 simulated hours, and each
// scenario's hours add up to its series length (flood.Storm: 18 hours; data/replay: 120 hours for 2020, 96 for 2022,
// whose second wave overnight on 25 July gets a step of its own). Figures quoted here come from README.md,
// data/README.md and bench/scenarios.csv; the run's own figures are read live by the results step.

const KORANGI = [24.835, 67.13];
const NORTH_KARACHI = [24.975, 67.06];
const FAST_TICK_SEC = 0.1;

const SECOND_WAVE_2022 = {
  title: "The second wave",
  text: "After a dry evening the rain returns around midnight on 25 July: 8 to 12 mm an hour for about twelve hours " +
    "instead of 40 at once. Three-hour totals near 30 mm close some underpasses and nullah crossings again and slow " +
    "many more roads, while calls from the first wave are still waiting for a boat.",
  look: [
    "Orange spreading again, with fewer red roads than at the peak.",
    "Storm timeline: a second, lower hump in the red line, while the orange line (calls waiting) stays high.",
    "Units busy in the top strip: the fleet is still working through the first wave.",
  ],
  spot: [".timeline", ".kpi-strip"],
  hours: 7,
  hold: 16,
};

export const SCENARIOS = {
  "storm-severe": {
    label: "Severe storm · 80 mm/h",
    flood: { mode: "storm", peakMMPerHour: 80 },
    intro: "A scripted 18-hour storm that peaks at 80 mm an hour, the kind of cloudburst that floods most of the " +
      "city's hotspots at once. The rain band comes in from the west, crosses Karachi and leaves to the east, so the " +
      "west floods first.",
    report: "This storm is not in the committed scenario report; the figures below are from this run. Compare them " +
      "with the light storm on the Scenario reports page.",
  },
  "storm-light": {
    label: "Light storm · 20 mm/h",
    flood: { mode: "storm", peakMMPerHour: 20 },
    intro: "The same 18-hour storm at a 20 mm an hour peak: the light storm of the scenario report. Where the band " +
      "is heaviest its three-hour totals still pass the hotspots' closing thresholds, so roads around underpasses and " +
      "crossings close for a few hours as it passes, while the rest of the city stays open. Watch how the fleet " +
      "still falls behind.",
    report: "In the committed scenario report (seed 1) this storm brought 267 calls. LP and greedy both served 103 " +
      "and left 164 waiting: ambulances cannot enter 20 cm of water, so most calls wait for one of the 10 boats, and a " +
      "unit finishes one leg per hour. LP scored 1.1% above greedy on the same rounds.",
  },
  "replay-2020": {
    label: "2020 monsoon replay",
    flood: { mode: "replay", replay: "2020" },
    intro: "Real hourly rain for 24 to 28 August 2020 (120 hours), from Open-Meteo's archive and cached in " +
      "data/replay, so it runs offline. This is the week of Karachi's record August rain, but the archive smooths " +
      "the cloudburst: its heaviest three hours give about 35 mm, to 13:00 on 27 August. Expect a mild run: a few " +
      "dozen slow roads and one or two closures at the peak, which shows the engine on an ordinary heavy-rain day. " +
      "The script skips the quiet first days.",
    report: "In the committed scenario report this replay brought 108 calls and both methods served all of them. " +
      "Greedy answered faster (9 minutes on average against the LP's 13), because the LP trades urgency against " +
      "travel time while greedy always sends the nearest unit. LP still scored 0.7% above greedy on its own objective.",
    before: 82,
    after: 20,
  },
  "replay-2022": {
    label: "2022 monsoon replay",
    flood: { mode: "replay", replay: "2022" },
    intro: "Real hourly rain for 23 to 26 July 2022 (96 hours), from Open-Meteo's archive and cached in data/replay. " +
      "The heaviest three hours give 102 mm, to 17:00 on 24 July, followed by a second, longer wave overnight. It is " +
      "the hardest scenario: the script skips the dry first day and starts as the rain arrives.",
    report: "In the committed scenario report this replay brought 406 calls; both methods served 403. The LP's average " +
      "response was 13.7 hours against greedy's 14.0, and it scored 0.4% above greedy. Response times are hours " +
      "because the 10 boats, the only units that can cross deep water, finish one leg per hour.",
    before: 34,
    extra: [SECOND_WAVE_2022],
    after: 37,
  },
};

export function scriptFor(key) {
  const s = SCENARIOS[key];
  const steps = [intro(s), graph()];
  if (s.before) steps.push(fastForward("Fast-forward to the rain", s.before, "The clock races through the dry hours " +
    "before the main rain. Nothing floods yet; the few calls that appear are ordinary dry-weather emergencies."));
  steps.push(rainArrives(s), roadsClose(), hospitalReach(), calls(), sorting(), nearestByAmbulance(), nearestByBoat(),
    dispatch(), round(), threeAlgorithms(), tracking(), supply(), facilities(), ...(s.extra ?? []));
  if (s.after) steps.push(fastForward("The water drains", s.after, "The rest of the replay at full speed. The flood " +
    "model reads only the last three hours of rain, so as the rain stops, closed roads turn orange and then " +
    "disappear, and the fleet works through the queue."));
  steps.push(rewind(), results(s), explore());
  return steps;
}

function intro(s) {
  return {
    title: s.label,
    text: `${s.intro} The script has paused the scenario clock and restarted the synthetic calls from seed 1, so ` +
      "every run of this scenario sees the same calls. From here it runs the simulated hours itself, a few per step.",
    look: [
      "The strip across the top of the map: Sim time, Rain and the counts. They change only while the clock runs.",
      "Pause stops the script and the clock, so you can talk; Next skips ahead; Stop ends the run.",
    ],
    spot: [".kpi-strip"],
    hold: 14,
    run: (ctx) => { ctx.map.flyTo(ctx.karachi, 11); },
  };
}

function graph() {
  return {
    title: "Karachi as a road graph",
    text: "The engine loaded the OpenStreetMap extract of Karachi as a directed graph of 204,570 intersections and " +
      "562,534 road segments, kept in flat arrays (CSR) indexed by vertex number. An edge's weight is its travel " +
      "time: length ÷ speed × a flood multiplier that is 1 on a dry road, between 1 and 10 on a slow one and " +
      "infinite on a closed one. Weights never go negative, which is what Dijkstra and A* need to be correct.",
    look: [
      "Blue lines: the motorways, trunk, primary and secondary roads. Side streets are in the graph but not drawn.",
      "Purple dots are hospitals and small blue dots relief camps, 333 in all. Hover one to see its capacity.",
      "Square markers: ambulance stations, where the ambulances start, and fire stations, where the boats start.",
      "Road graph in the side panel: the counts, and how long the graph took to load.",
    ],
    spot: ["#graph-heading"],
    hold: 18,
  };
}

function fastForward(title, hours, text) {
  return {
    title,
    text,
    look: ["Sim time in the top strip jumping forward an hour at a time.", "The storm timeline growing at the bottom left."],
    spot: [".kpi-strip", ".timeline"],
    hours,
    tick: FAST_TICK_SEC,
    hold: 4,
  };
}

function rainArrives(s) {
  const where = s.flood.mode === "storm"
    ? "The storm band moves west to east, so the first orange lines appear in the west of the city."
    : "Rain falls where the archive says it fell, at 9 grid points over the city.";
  return {
    title: "The rain arrives",
    text: "Every simulated hour the flood model reads the last three hours of rain at the nearest grid point to each " +
      "road and builds a new multiplier for every edge in one pass. The 97 hotspots taken from OSM flood first: 37 " +
      "underpasses, 35 nullah crossings and 25 river crossings. An underpass slows from 8 mm in three hours and closes " +
      "at 20; a nullah crossing at 12 and 30; a river crossing at 20 and 45. The new state replaces the old one in a " +
      "single atomic swap, so no search ever sees half an update.",
    look: [
      where,
      "Orange lines: water on the road near a hotspot. The road is slower, up to 10 times its dry travel time.",
      "The top strip: Rain shows the source; Slow roads and Closed roads count up.",
      "Flood panel: Rain hour and Flood version go up by one every simulated hour.",
    ],
    spot: ["#flood-heading", ".kpi-strip"],
    hours: 3,
    hold: 18,
  };
}

function roadsClose() {
  return {
    title: "Roads close and areas are cut off",
    text: "When a hotspot's rain passes its closing threshold the multiplier becomes infinite and the road drops out " +
      "of every search. After each update a multi-source BFS from every hospital, over the roads an ambulance can " +
      "still use, finds the intersections no ambulance can reach any more. Those areas need a boat.",
    look: [
      "Red lines: closed roads.",
      "Grey lines: roads cut off from every hospital, the stranded areas.",
      "Flood panel: Closed roads and Stranded intersections.",
      "Storm timeline at the bottom left: the red line (closed roads) climbing hour by hour.",
    ],
    spot: ["#flood-heading", ".timeline"],
    hours: 3,
    hold: 18,
  };
}

function hospitalReach() {
  return {
    title: "Who can still reach a hospital?",
    text: "One multi-source Dijkstra, started from every hospital at once with distance 0, gives each intersection " +
      "its travel time from the nearest hospital by ambulance on the current flood. It takes about 0.2 s on the " +
      "whole map. The map groups the answers into 500 m cells, and the layer is recomputed after every hour.",
    look: [
      "Green cells are under 5 minutes from a hospital, red ones over 30.",
      "Dark cells are cut off: no ambulance route reaches them.",
      "Cells near the red roads changing colour as the hours pass.",
      "Hospital reach panel: the median minutes and the share of the city within 15 minutes.",
    ],
    spot: ["#reach-heading", ".leaflet-control-layers"],
    hours: 2,
    hold: 16,
    run: (ctx) => {
      ctx.map.addLayer(ctx.layers.reach);
      return () => ctx.map.removeLayer(ctx.layers.reach);
    },
  };
}

function calls() {
  return {
    title: "Emergency calls, ranked by urgency",
    text: "Calls are synthetic and drawn from the fixed seed: a random number each hour that grows with how much of " +
      "the city is under water, mostly from flooded roads, carrying that road's water depth. Each call gets an " +
      "urgency score, 5 × medical + 3 × depth in metres + 2 × log2(1 + people) + 0.1 × minutes waited, and goes into " +
      "the triage max-heap. Waiting raises the score, so an old call eventually moves ahead of a newer one.",
    look: [
      "Pulsing dots: red is critical (score 15 or more), orange high (8 or more), yellow moderate.",
      "The ring marks the most urgent call of this run. Hover its dot for people, medical need and water depth.",
      "Calls panel: the 12 most urgent waiting calls in triage order, each with its score.",
      "Calls waiting in the top strip.",
    ],
    spot: ["#calls-heading"],
    hours: 1,
    hold: 16,
    run: async (ctx) => {
      const call = await ctx.topCall();
      if (!call) return ctx.facts(["No calls from this run are waiting yet."]);
      ctx.memo.call = call;
      ctx.mark([call.lat, call.lon], `Most urgent: call #${call.id}`);
      ctx.focus([[call.lat, call.lon]], 13);
      ctx.facts([`Call #${call.id}: ${call.people} people${call.medical ? ", medical" : ""}, water ` +
        `${call.depthCM.toFixed(0)} cm, score ${call.score.toFixed(1)}`]);
    },
  };
}

function sorting() {
  return {
    title: "Six sorting algorithms",
    text: "The calls list can be re-sorted with any of the six sorts written for the project: merge sort, " +
      "randomized quicksort and heap sort in O(n log n), insertion, selection and bubble sort in O(n²). The clock " +
      "stays paused, so each sort gets the same calls. The script sorts with merge sort, then bubble sort.",
    look: ["Calls panel, the line under Sort with: the number of calls and the time the chosen sort took."],
    spot: ["#calls-heading"],
    hold: 12,
    run: async (ctx) => {
      const merge = await ctx.setSort("merge");
      const bubble = await ctx.setSort("bubble");
      ctx.facts([merge, bubble]);
      return () => ctx.setSort("merge");
    },
  };
}

function dispatch() {
  return {
    title: "Dispatch: who goes where",
    text: "Every hour each busy unit moves one leg of its trip, then a dispatch round takes the 60 most urgent calls. " +
      "A BFS from each idle unit first drops the calls its vehicle cannot reach: ambulances avoid water from about " +
      "20 cm deep, boats cross it. A linear program then assigns units to calls, and each call to a hospital " +
      "(medical) or camp with room, maximising urgency served minus travel time. The project's own two-phase " +
      "simplex solves it.",
    look: [
      "A and B badges: ambulances and boats. A filled badge is busy.",
      "The dashed line from a busy badge is the trip it is on. The ring marks one of them.",
      "Call dots disappear the moment a unit is sent to them.",
      "Fleet and dispatch panel: how many units are idle, going to a call or going to a facility.",
    ],
    spot: ["#fleet-heading"],
    hours: 2,
    hold: 18,
    run: async (ctx) => {
      ctx.map.flyTo(ctx.karachi, 11);
      const unit = await ctx.busyUnit();
      if (!unit) return ctx.facts(["No unit is on a trip yet; they start with the next round."]);
      ctx.mark([unit.lat, unit.lon], `${unit.kind === "boat" ? "Boat" : "Ambulance"} #${unit.id} on a trip`);
      ctx.focus([[unit.lat, unit.lon]], 12);
    },
  };
}

function round() {
  return {
    title: "Reading a dispatch round: LP against greedy",
    text: "After each round the panel shows what the LP decided, its value, the simplex pivots and the runtime. " +
      "Beside the LP's value is what greedy (most urgent call first, each given the nearest free unit) would have " +
      "scored on the same calls and units. The bars add both up over the session, so the LP's lead builds up live.",
    look: [
      "Last round: units sent and calls left waiting.",
      "Objective: the LP's value, with greedy's in brackets.",
      "Simplex pivots and Runtime: the cost of the optimal answer.",
      "The LP and Greedy bars and the LP over greedy percentage.",
    ],
    spot: ["#fleet-heading"],
    hours: 1,
    hold: 14,
    run: (ctx) => { ctx.map.flyTo(ctx.karachi, 11); },
  };
}

function nearestByAmbulance() {
  return {
    title: "The nearest hospital, by ambulance",
    text: "From the most urgent call, the route panel asks for the nearest hospital by ambulance. It runs a Dijkstra " +
      "that stops at the first hospital it settles, so this is the nearest one by travel time on the flooded roads, " +
      "not by straight-line distance. Closed roads are skipped and slow ones cost more.",
    look: [
      "Green circle: the start. Green line: the route.",
      "Route panel: the hospital, travel time, distance, vertices expanded and runtime.",
      "If there is no route, water has cut this spot off for ambulances. That is what the boats are for.",
    ],
    spot: ["#route-heading"],
    hold: 16,
    run: async (ctx) => {
      const from = ctx.memo.call ? [ctx.memo.call.lat, ctx.memo.call.lon] : KORANGI;
      ctx.memo.ambulance = await ctx.nearest(from, "ambulance");
      ctx.focusRoute();
      ctx.facts([ctx.memo.ambulance]);
    },
  };
}

function nearestByBoat() {
  return {
    title: "The same call, by boat",
    text: "The same question for a boat. A boat crosses closed roads at 3 m/s and is towed on the others, so it can " +
      "go straight through water an ambulance must drive around, or cannot pass at all.",
    look: [
      "The new green line: the boat's route, often shorter through the flooded area.",
      "Route panel: compare the travel time with the ambulance's, listed below.",
    ],
    spot: ["#route-heading"],
    hold: 14,
    run: async (ctx) => {
      const from = ctx.memo.call ? [ctx.memo.call.lat, ctx.memo.call.lon] : KORANGI;
      const boat = await ctx.nearest(from, "boat");
      ctx.focusRoute();
      ctx.facts([`Ambulance: ${ctx.memo.ambulance ?? "—"}`, `Boat: ${boat}`]);
    },
  };
}

function threeAlgorithms() {
  return {
    title: "One trip, three algorithms",
    text: "An ambulance trip from Korangi to North Karachi, searched three times on the same flood. Dijkstra settles " +
      "intersections in order of travel time. A* adds a straight-line lower bound so it heads toward the goal. ALT " +
      "uses 16 landmarks and the triangle inequality for a much tighter bound. All three return the same travel " +
      "time; they differ in how much of the map they look at. ALT's first request also builds its landmarks, which " +
      "takes a few seconds and shows in its runtime.",
    look: [
      "The green line across the city: the route, the same for all three.",
      "The list below: vertices expanded and runtime for each algorithm.",
      "For a step-by-step view of the search, open the Search visualizer afterwards.",
    ],
    spot: ["#route-heading"],
    hold: 18,
    run: async (ctx) => {
      ctx.focus([KORANGI, NORTH_KARACHI], 13);
      const lines = [];
      for (const algo of ["dijkstra", "astar", "alt"]) {
        lines.push(await ctx.between(KORANGI, NORTH_KARACHI, algo, "ambulance"));
        ctx.facts(lines);
      }
    },
  };
}

function tracking() {
  return {
    title: "Keeping a route valid: tracking",
    text: "The script tracks the cross-city route. After every flood update the engine finds the tracked routes whose " +
      "roads changed and recomputes them with A* on a pool of goroutines, then sends the new path to the page. The " +
      "clock now runs three more hours.",
    look: [
      "Purple dashed line: the tracked route.",
      "When the flood changes it, the line bends to its new path and flashes yellow.",
      "Tracked routes panel: its travel time and the flood version it was computed on.",
    ],
    spot: ["#tracked-heading"],
    hours: 3,
    hold: 18,
    run: (ctx) => ctx.track(),
  };
}

function supply() {
  return {
    title: "Supply corridors between camps",
    text: "Relief camps need supplies from each other. Kruskal's algorithm, with union-find, builds the minimum " +
      "spanning tree of the camps over current two-way travel times. Those times come from the corridor matrix, which " +
      "Johnson's algorithm rebuilds in the background after each flood update. If the flood splits the camps, the " +
      "answer is a forest.",
    look: [
      "Green lines: the corridors that link every camp at the least total travel time. Hover one for its minutes.",
      "Flood panel, Supply corridors: the number of camps, of trees, and the total travel time of the tree.",
    ],
    spot: [".leaflet-control-layers", "#flood-heading"],
    hours: 1,
    hold: 14,
    run: (ctx) => {
      ctx.map.flyTo(ctx.karachi, 11);
      ctx.map.addLayer(ctx.layers.supply);
      return () => ctx.map.removeLayer(ctx.layers.supply);
    },
  };
}

function facilities() {
  return {
    title: "Where the people go",
    text: "A unit that picks people up takes them to a hospital (medical calls) or a relief camp. Room is reserved " +
      "when the unit is sent, so no facility is overfilled.",
    look: [
      "Fullest facilities panel: the hospitals and camps holding the most people for their size.",
      "A red ring around a facility dot: it is 90% full or more. Hover it to see the bar.",
    ],
    spot: ["#facility-heading"],
    hours: 2,
    hold: 12,
  };
}

function rewind() {
  return {
    title: "Rewind the storm",
    text: "Every scenario step is recorded. The script has dragged the timeline slider back to this run's worst hour, " +
      "the one with the most closed roads, so the map shows that hour's flooded roads. At the end of the step it " +
      "presses Live again. The engine itself never goes back; only the drawing does.",
    look: [
      "The timeline label: the step, time and counts of the hour shown.",
      "The flooded roads on the map: that earlier hour's, not the current ones.",
      "Live, at the right of the timeline, returns to the current hour.",
    ],
    spot: [".timeline"],
    hold: 14,
    run: async (ctx) => {
      ctx.map.flyTo(ctx.karachi, 11);
      await ctx.rewindToPeak();
      return () => ctx.live();
    },
  };
}

function results(s) {
  return {
    title: "What this run showed",
    text: s.report,
    look: ["The figures below are this run's, read from the storm timeline and the dispatch panel."],
    spot: [".timeline", "#fleet-heading"],
    hold: 20,
    run: async (ctx) => ctx.facts(await ctx.runSummary()),
  };
}

function explore() {
  return {
    title: "Look inside the algorithms",
    text: "The scenario clock stays paused; press Start in the Scenario clock panel to let it run on. The links under " +
      "the title open the rest: the search visualizer (Dijkstra, A* and ALT step by step, or two side by side), the " +
      "triage heap and simplex tableau replayed operation by operation, the benchmarks against their theoretical " +
      "bounds, and the scenario reports.",
    look: ["The links under Rescue-Grid at the top of the side panel."],
    spot: ["header"],
    hold: 14,
  };
}
