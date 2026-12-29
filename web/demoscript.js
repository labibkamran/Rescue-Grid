// Scripts for the Run button: one per scenario, each a list of steps the runner (demo.js) plays in order. A step has
// a title, a paragraph in plain words for a viewer with no computing background ("text"), the algorithm or method
// behind it ("algo"), a list of what to look at on the map ("look"), the panel or map parts to outline ("spot"), how
// many simulated hours the clock runs while it is shown ("hours", spread over "hold" seconds unless "tick" sets the
// speed) and an optional action ("run") that may return a cleanup for when the step ends. The four scenarios share
// the same steps and differ in their rain, their introduction and, for the replays, fast-forwards over the dry hours
// around the main rain, so the narrated hours are the ones that flood; the routing steps come early, while the roads
// are still under water. The shared steps run 18 simulated hours, and each scenario's hours add up to its series
// length (flood.Storm: 18 hours; data/replay: 120 hours for 2020, 96 for 2022, whose second wave overnight on 25 July
// gets a step of its own). Figures quoted here come from README.md, data/README.md and bench/scenarios.csv; the run's
// own figures are read live by the results step.

const KORANGI = [24.835, 67.13];
const NORTH_KARACHI = [24.975, 67.06];
const FAST_TICK_SEC = 0.1;

const SECOND_WAVE_2022 = {
  title: "The second wave of rain",
  text: "After a dry evening, the rain starts again around midnight on 25 July. It is lighter than the first wave " +
    "but lasts about twelve hours, so some roads flood again while many people from the first wave are still waiting " +
    "for a boat.",
  algo: "The same hourly flood update: the rain of the last three hours is compared with each flood spot's limits.",
  look: [
    "Orange roads coming back across the city, with fewer red ones than at the worst hour.",
    "Storm timeline (bottom left): a second, smaller bump in the red line, while the orange line (people waiting) " +
      "stays high.",
    "Units busy in the top strip: the boats and ambulances are still busy with the first wave.",
  ],
  spot: [".timeline", ".kpi-strip"],
  hours: 7,
  hold: 16,
};

export const SCENARIOS = {
  "storm-severe": {
    label: "Severe storm · 80 mm/h",
    flood: { mode: "storm", peakMMPerHour: 80 },
    intro: "A made-up storm that lasts 18 hours, with very heavy rain at its worst: 80 mm in one hour, a cloudburst. " +
      "The rain moves across Karachi from west to east, so the west floods first and the east last.",
    report: "This storm is not in the saved scenario report, so the numbers below come from this run only. You can " +
      "compare them with the light storm on the Scenario reports page.",
  },
  "storm-light": {
    label: "Light storm · 20 mm/h",
    flood: { mode: "storm", peakMMPerHour: 20 },
    intro: "The same 18-hour storm, but much lighter: 20 mm an hour at its worst. Most of the city stays open, but " +
      "the lowest places, such as underpasses and drain crossings, still close for a few hours as the rain passes. " +
      "Watch how even this storm brings more calls than the boats and ambulances can handle.",
    report: "In the saved report this storm brought 267 calls. Both methods (the LP plan and the simple greedy " +
      "method) rescued 103 and left 164 waiting. The reason: ambulances cannot drive into water 20 cm deep, so most " +
      "callers must wait for one of only 10 boats. The LP still scored 1.1% better than greedy.",
  },
  "replay-2020": {
    label: "2020 monsoon replay",
    flood: { mode: "replay", replay: "2020" },
    intro: "The real rain that fell on Karachi from 24 to 28 August 2020 (120 hours), saved on disk so it works " +
      "without internet. The saved weather data smooths out the worst cloudburst, so this run is mild: a few dozen " +
      "slow roads and one or two closed ones at the worst moment. It shows the engine on an ordinary rainy day. The " +
      "script skips the quiet first days.",
    report: "In the saved report this replay brought 108 calls and both methods rescued everyone. Greedy reached " +
      "people faster on average (9 minutes against 13), because it always sends the closest unit, while the LP " +
      "sometimes sends a farther unit to a more urgent call. By its own score the LP was still 0.7% better.",
    before: 82,
    after: 20,
  },
  "replay-2022": {
    label: "2022 monsoon replay",
    flood: { mode: "replay", replay: "2022" },
    intro: "The real rain from 23 to 26 July 2022 (96 hours), the Karachi floods of that year. The worst three hours " +
      "bring 102 mm of rain, ending at 5 pm on 24 July, and a second, longer wave follows that night. This is the " +
      "hardest scenario. The script skips the dry first day.",
    report: "In the saved report this replay brought 406 calls and both methods rescued 403. People waited about 14 " +
      "hours on average, because only the 10 boats can go through deep water and each makes one part of its trip per " +
      "hour. The LP scored 0.4% better than greedy.",
    before: 34,
    extra: [SECOND_WAVE_2022],
    after: 37,
  },
};

export function scriptFor(key) {
  const s = SCENARIOS[key];
  const steps = [intro(s), graph()];
  if (s.before) steps.push(fastForward("Fast-forward to the rain", s.before, "The clock runs quickly through the dry " +
    "hours before the heavy rain. Nothing floods yet. The few calls that appear are everyday emergencies."));
  steps.push(rainArrives(s), roadsClose(), hospitalReach(), calls(), sorting(), nearestByAmbulance(), nearestByBoat(),
    dispatch(), round(), threeAlgorithms(), tracking(), supply(), facilities(), ...(s.extra ?? []));
  if (s.after) steps.push(fastForward("The water drains", s.after, "The rest of the rain at full speed. As the rain " +
    "stops, red roads turn orange and then go back to normal, and the boats and ambulances slowly clear the list of " +
      "people waiting."));
  steps.push(rewind(), results(s), explore());
  return steps;
}

function intro(s) {
  return {
    title: s.label,
    text: `${s.intro} The script has paused the simulation and reset the made-up calls, so every run of this ` +
      "scenario gets the same calls. From now on the script moves time forward itself, a few hours per step.",
    algo: "A fixed random seed (1) makes the calls come out the same on every run, so runs can be compared.",
    look: [
      "The strip across the top of the map: the simulated time, the rain, and live counts. They change only while " +
        "time is moving.",
      "The buttons on this card: Pause stops everything so you can talk, Next jumps to the next step, Stop ends the " +
        "run.",
    ],
    spot: [".kpi-strip"],
    hold: 14,
    run: (ctx) => { ctx.map.flyTo(ctx.karachi, 11); },
  };
}

function graph() {
  return {
    title: "Karachi as a network of roads",
    text: "The engine turns the OpenStreetMap of Karachi into a network. Every junction is a point (204,570 of them) " +
      "and every piece of road between two junctions is a link (562,534). Each link has a cost: the seconds it takes " +
      "to drive along it. When a road floods its cost goes up, and when it is blocked the cost becomes endless, so " +
      "no route will use it.",
    algo: "A directed graph stored in compact arrays (CSR). A breadth-first search (BFS) checks that every junction " +
      "connects to the rest (1 component). Cost = length ÷ speed × flood factor: 1 when dry, up to 10 when slow, " +
      "infinite when closed.",
    look: [
      "Blue lines: the main roads. Small streets are in the network too, but not drawn, to keep the map clear.",
      "Purple dots: hospitals. Small blue dots: relief camps. 333 in all; hover one to see how full it is.",
      "Square markers: ambulance stations, where ambulances start, and fire stations, where boats start.",
      "Side panel, Road graph: the counts, and how long loading took.",
    ],
    spot: ["#graph-heading"],
    hold: 18,
  };
}

function fastForward(title, hours, text) {
  return {
    title,
    text,
    algo: "Every simulated hour the same loop runs: read the rain, update the roads, add calls, move the units, send " +
      "units to calls.",
    look: ["Sim time in the top strip jumping forward an hour at a time.", "The storm timeline growing at the bottom left."],
    spot: [".kpi-strip", ".timeline"],
    hours,
    tick: FAST_TICK_SEC,
    hold: 4,
  };
}

function rainArrives(s) {
  const where = s.flood.mode === "storm"
    ? "The rain moves from west to east, so the first orange roads appear in the west."
    : "Rain falls where it really fell, measured at 9 points across the city.";
  return {
    title: "The rain starts",
    text: "Every simulated hour the engine checks how much rain fell near each road in the last three hours. 97 " +
      "known flood spots fill up first: underpasses, nullah (storm drain) crossings and river crossings. Each kind " +
      "has two limits. Past the first the road becomes slow; past the second it is closed. For example, an underpass " +
      "slows after 8 mm of rain and closes after 20 mm.",
    algo: "Flood update: one pass over all road links builds a new set of costs, and the new set replaces the old " +
      "one in a single step, so a route search never sees a half-updated map.",
    look: [
      where,
      "Orange lines: roads with water on them. Traffic still moves, but up to 10 times slower.",
      "Top strip: Slow roads and Closed roads go up.",
      "Flood panel: Rain hour and Flood version go up by one every hour.",
    ],
    spot: ["#flood-heading", ".kpi-strip"],
    hours: 3,
    hold: 18,
  };
}

function roadsClose() {
  return {
    title: "Roads close and some areas get cut off",
    text: "When enough rain falls, a road closes completely and no route may use it. Some neighbourhoods end up " +
      "surrounded by closed roads, so no ambulance from any hospital can reach them. People there can only be " +
      "rescued by boat.",
    algo: "Breadth-first search (BFS) starting from every hospital at once, moving only along open roads. Every " +
      "junction it cannot reach is marked as cut off.",
    look: [
      "Red lines: closed roads.",
      "Grey lines: roads in cut-off areas, which no ambulance can reach.",
      "Flood panel: Closed roads, and Stranded intersections (the cut-off junctions).",
      "Storm timeline at the bottom left: the red line (closed roads) climbing hour by hour.",
    ],
    spot: ["#flood-heading", ".timeline"],
    hours: 3,
    hold: 18,
  };
}

function hospitalReach() {
  return {
    title: "How far away is the nearest hospital?",
    text: "The map is now coloured by how many minutes an ambulance needs to get from the nearest hospital to each " +
      "part of the city, on the flooded roads. As roads close, colours turn redder and some areas go dark. The " +
      "colours are worked out again every hour.",
    algo: "Multi-source Dijkstra: one shortest-path search that starts from every hospital at the same time. It " +
      "covers the whole city in about 0.2 seconds; the answers are grouped into 500 m squares.",
    look: [
      "Green squares: help arrives in under 5 minutes. Yellow, then orange, then red: slower. Red is over 30 minutes.",
      "Dark squares: cut off, no ambulance can get there.",
      "Squares near the red roads changing colour as the hours pass.",
      "Hospital reach panel: the typical (median) time, and how much of the city is within 15 minutes.",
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
    title: "Emergency calls, most urgent first",
    text: "People stuck in the flood call for help. The calls here are made up by the computer but behave like real " +
      "ones: more calls come when more roads flood, and most come from flooded streets. Each call gets an urgency " +
      "score. A medical emergency, deep water and more people all raise it, and so does waiting: the longer someone " +
      "waits, the higher they move up the list, so no one is forgotten.",
    algo: "Urgency = 5 if medical + 3 × water depth in metres + 2 × log2(1 + people) + 0.1 × minutes waited. Calls " +
      "are kept in a max-heap (a priority queue), so the most urgent call is always on top.",
    look: [
      "Pulsing dots: red is critical, orange high, yellow moderate. A faster pulse means more urgent.",
      "The yellow ring marks the most urgent call right now. Hover its dot for the people, medical need and water " +
        "depth.",
      "Calls panel: the 12 most urgent calls in order, with their scores.",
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
        `${call.depthCM.toFixed(0)} cm deep, urgency ${call.score.toFixed(1)}`]);
    },
  };
}

function sorting() {
  return {
    title: "Sorting the calls six ways",
    text: "The calls list can be put in order with any of six sorting methods written for this project. They all " +
      "give the same order, but some are far quicker than others. The script sorts the same calls twice, with a fast " +
      "method (merge sort) and a slow one (bubble sort), so you can compare the times.",
    algo: "Fast, O(n log n): merge sort, randomized quicksort, heap sort. Slow, O(n²): insertion, selection and " +
      "bubble sort. With twice the calls, a slow sort takes about four times as long.",
    look: [
      "Calls panel, the line under Sort with: how many calls were sorted and how long it took.",
      "The two times in the box below.",
    ],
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
    title: "Sending boats and ambulances",
    text: "Every hour the engine decides which boat or ambulance goes to which call, and where it then takes the " +
      "people: a hospital for medical calls, a relief camp for everyone else. First it rules out impossible pairs, " +
      "such as an ambulance that cannot reach a call through the water. Then it finds the best plan for all units at " +
      "once: the most urgent calls served with the least driving.",
    algo: "A BFS from each free unit finds the calls it can reach. A linear program (LP), solved with the project's " +
      "own simplex method, then picks the best assignment. Travel times come from a table of shortest times between " +
      "all key junctions (Johnson's algorithm).",
    look: [
      "A and B badges: ambulances and boats. A filled badge is on a job.",
      "The dashed line from a busy badge: the trip it is making. The ring marks one of them.",
      "A call's dot disappears as soon as a unit is sent to it.",
      "Fleet and dispatch panel: how many units are free, going to a call, or taking people to a hospital or camp.",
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
    title: "Is the plan better than the simple way?",
    text: "The simple way to send units is greedy: take the most urgent call, send the nearest free unit, and " +
      "repeat. The LP instead plans all units together. After each round the panel shows how good the LP's plan was " +
      "and what greedy would have scored with the same calls and units, so you can see how much planning helps.",
    algo: "Linear programming with the simplex method, compared with a greedy method on the same input. Pivots are " +
      "the steps simplex took to reach the best answer.",
    look: [
      "Last round: units sent and calls left waiting.",
      "Objective: the LP plan's score, with greedy's score in brackets.",
      "Simplex pivots and Runtime: how much work the best plan took.",
      "The LP and Greedy bars, and LP over greedy: how far ahead the LP is over the whole run.",
    ],
    spot: ["#fleet-heading"],
    hours: 1,
    hold: 14,
    run: (ctx) => { ctx.map.flyTo(ctx.karachi, 11); },
  };
}

function nearestByAmbulance() {
  return {
    title: "Nearest hospital for an ambulance",
    text: "Starting from the most urgent call, the engine looks for the hospital an ambulance can reach fastest on " +
      "today's flooded roads. Nearest here means quickest to drive to, not closest in a straight line. Closed roads " +
      "are not allowed, and slow roads count as longer.",
    algo: "Dijkstra's shortest-path search. It spreads out from the start in order of travel time and stops at the " +
      "first hospital it reaches, which is then the quickest one.",
    look: [
      "Green circle: the start (the call). Green line: the route, ending at the hospital.",
      "Route panel: which hospital, travel time, distance, how many junctions the search checked (vertices expanded) " +
        "and how long it took.",
      "No route means water has cut this place off for ambulances. That is what the boats are for.",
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
    title: "The same trip by boat",
    text: "The same question, for a boat. A boat sails straight over flooded roads that an ambulance must drive " +
      "around or cannot pass at all, and is towed on dry roads. So a boat often gets through where an ambulance " +
      "cannot.",
    algo: "The same Dijkstra search with boat rules: flooded and closed roads are allowed, at boat speed.",
    look: [
      "The new green line: the boat's route, often straight through the flooded area.",
      "Below: the ambulance's and the boat's results side by side.",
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
    title: "One trip, three search methods",
    text: "An ambulance trip from Korangi to North Karachi is searched three times with three methods. All three " +
      "find exactly the same route and time. The difference is how much of the map each one checks before it is " +
      "sure: the smarter the method, the fewer junctions it checks and the sooner it finishes.",
    algo: "Dijkstra checks junctions in every direction, nearest first. A* also uses the straight-line distance to " +
      "the goal, so it aims toward it. ALT uses 16 reference points (landmarks) to aim even better; its first search " +
      "also has to prepare them, which adds a few seconds once.",
    look: [
      "The green line across the city: the route, the same for all three.",
      "Below: how many junctions each method checked, and how long it took.",
      "To watch the search spread step by step, open the Search visualizer afterwards.",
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
    title: "Keeping a route up to date",
    text: "The script now asks the engine to watch the cross-city route. Every hour, if new flooding blocks or slows " +
      "a road on it, the engine finds a new route by itself and redraws it. The clock runs three more hours so you " +
      "can see this happen.",
    algo: "After each flood update the engine finds the watched routes that use a changed road and recomputes them " +
      "with A*, several at the same time (a pool of goroutines).",
    look: [
      "Purple dashed line: the watched route.",
      "When the flood changes it, the line moves to its new path and flashes yellow.",
      "Tracked routes panel: its travel time, and which flood update it was worked out on.",
    ],
    spot: ["#tracked-heading"],
    hours: 3,
    hold: 18,
    run: (ctx) => ctx.track(),
  };
}

function supply() {
  return {
    title: "Supply routes between relief camps",
    text: "Relief camps need to share food, water and medicine. The engine finds the cheapest way to link every camp " +
      "so supplies can reach all of them with the least total travel time. If the floods split the city, it links " +
      "the camps within each part separately.",
    algo: "Kruskal's minimum spanning tree, using union-find. Camp-to-camp travel times come from the all-pairs " +
      "table, which Johnson's algorithm rebuilds in the background after every flood update.",
    look: [
      "Green lines between camps: the supply routes. Hover one to see its minutes.",
      "Flood panel, Supply corridors: how many camps, how many separate groups, and the total travel time.",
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
    title: "Where the rescued people go",
    text: "A unit that picks people up takes them to a hospital (medical calls) or a relief camp (everyone else). " +
      "Space is booked when the unit is sent, so no place gets more people than it can hold.",
    algo: "Each hospital's and camp's free space is a limit inside the LP, so the plan can never overfill one.",
    look: [
      "Fullest facilities panel: the hospitals and camps that are fullest for their size.",
      "A red ring around a hospital or camp dot: 90% full or more. Hover it to see how full.",
    ],
    spot: ["#facility-heading"],
    hours: 2,
    hold: 12,
  };
}

function rewind() {
  return {
    title: "Going back to the worst hour",
    text: "Every hour of the run is saved. The script has moved the timeline back to the worst hour, the one with " +
      "the most closed roads, so the map shows the flooding at that moment. At the end of this step it returns to " +
      "the present. Only the picture goes back in time; the simulation itself does not.",
    algo: "Each hour's numbers and flooded roads are recorded, so any past hour can be drawn again.",
    look: [
      "The timeline label: which hour is shown, and its numbers.",
      "The flooded roads on the map: from that earlier hour, not from now.",
      "Live, at the right of the timeline: goes back to the present.",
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
    look: ["The numbers below come from this run: the storm timeline and the dispatch panel."],
    spot: [".timeline", "#fleet-heading"],
    hold: 20,
    run: async (ctx) => ctx.facts(await ctx.runSummary()),
  };
}

function explore() {
  return {
    title: "See the algorithms up close",
    text: "The run is over and the simulation is paused. Press Start in the Scenario clock panel to let it carry on. " +
      "The links under the title open more pages: the search visualizer (watch Dijkstra, A* and ALT spread across " +
      "the map), the heap and simplex pages (step by step), the speed tests, and the scenario reports.",
    look: ["The links under Rescue-Grid at the top of the side panel."],
    spot: ["header"],
    hold: 14,
  };
}
