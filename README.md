# Rescue-Grid

Karachi Flood Evacuation and Rescue Dispatch Engine: a Go engine that routes evacuees and dispatches rescue units
across Karachi's real road network while floodwater closes roads.

It loads an OpenStreetMap extract of Karachi as a weighted graph, marks flooded roads slow or closed from live rain,
a scripted storm or a replay of the 2020 and 2022 monsoons, and answers three questions continuously:

1. What is the safest route from here to the nearest hospital or relief camp?
2. Which emergency calls go first?
3. Which boat or ambulance should take each call?

Every core algorithm is written from scratch: binary heap, six sorting algorithms, BFS/DFS, Dijkstra, A*, ALT
(A* with landmarks), D* Lite, Bellman-Ford, Floyd-Warshall, Johnson, a two-phase simplex solver and Kruskal with
union-find. Third-party code only parses map data (`paulmach/osm`) and draws the map (Leaflet).

![An 80 mm/h storm crossing Karachi: calls pile up, roads close, and the timeline under the map records every hour](docs/images/storm.gif)

| | |
|---|---|
| ![Operations view mid-storm](docs/images/control-room.png) | ![Minutes for an ambulance from the nearest hospital, with cut-off areas dark](docs/images/hospital-reach.png) |
| The operations view mid-storm: calls by urgency, units on their trips, the KPI strip and the storm timeline. | Hospital reach: minutes for an ambulance from the nearest hospital, one multi-source Dijkstra on the flooded graph. |
| ![A* and ALT side by side on the same query](docs/images/visualizer-astar-alt.png) | ![Fleet-size sweep and LP against greedy](docs/images/scenario-report.png) |
| The same query by A* (left) and ALT (right): ALT settles 33,459 vertices to A*'s 114,398. | Scenario reports: how many boats each flood needs, and LP dispatch against greedy. |

## Requirements

- Go 1.25 or newer

## Data

`karachi-map/planet_66.757,24.774_67.443,25.126.osm.pbf` is a BBBike OpenStreetMap extract of Karachi.

## Usage

`make run` does both steps below: it builds the graph on first use, then starts the server.

Build the road graph and facility list once from the OSM extract (about 2 seconds):

```sh
go run ./cmd/ingest
```

This writes `data/graph.bin` (largest connected component: 204,570 vertices, 562,534 edges) and
`data/facilities.json` (333 hospitals and relief camps) and `data/depots.json` (20 ambulance stations and 14 fire
stations, where ambulances and boats start). These files are generated and not committed.

Then start the server and open http://127.0.0.1:8080:

```sh
go run ./cmd/server            # -tick 2s: wall time per simulated hour of rain (the page can pause or change it)
go run ./cmd/server -boats 40  # more rescue boats than the default 10 (-ambulances works the same way)
```

Five pages:

- http://127.0.0.1:8080/ is the operations view, a dark control-room map: flooded roads, stranded areas, calls by
  urgency, ambulances and boats on their trips, tracked routes and the supply-corridor layer, with controls for the
  rain source and dispatch method. A strip across the top shows simulated time, calls waiting, units busy and closed
  roads at the newest step. A storm timeline under the map charts closed roads and waiting calls per step; drag it
  back to see an earlier step's flooded roads, then press Live to return.
  Under the title, pick a scenario (severe storm at 80 mm/h, light storm at 20 mm/h, the 2020 or the 2022 monsoon
  replay) and press **Run** for a scripted run of about five minutes. A card over the map explains each step and
  lists what to look at on the map, while the script runs the simulated hours itself and does each thing for real:
  it switches the rain, shows hospital reach, rings the most urgent call and a unit on its trip, routes that call by
  ambulance and by boat, compares Dijkstra, A* and ALT on one trip, tracks a route through the storm, shows the
  supply corridors, rewinds to the worst hour and ends with the run's own figures. Pause stops the script and the
  clock, Next skips ahead, Stop ends the run. Units, waiting calls and tracked routes from an earlier run stay, so
  restart the server for a clean run.
- http://127.0.0.1:8080/visualizer.html replays a Dijkstra, A* or ALT (A* with landmarks) search step by step, or two
  side by side.
- http://127.0.0.1:8080/structures.html replays the triage heap (insert, sift up, extract, sift down) and the simplex
  tableau pivot by pivot on a small dispatch example, from steps the engine's own heap and solver record.
- http://127.0.0.1:8080/bench.html charts the last benchmark run against the theoretical bounds.
- http://127.0.0.1:8080/scenarios.html shows the scenario reports below: served calls and response time against
  fleet size, and LP against greedy per scenario.

Runs are reproducible: calls and fleet come from `-seed` (default 1), and the 2020 and 2022 replays read rain cached
in `data/replay/`, so they work offline. Leaflet is bundled in `web/vendor/leaflet/`; only the background map tiles
need an internet connection.

## API

| Endpoint | Purpose |
|---|---|
| `GET /api/graph/stats` | Vertex, edge, component and facility counts, load time, bounding box |
| `GET /api/graph/roads` | Arterial roads as GeoJSON |
| `GET /api/depots` | Ambulance and fire stations where units start |
| `GET /api/facilities` | Hospitals and relief camps, with the people each holds (`occupied`) |
| `GET /api/route?from=lat,lon&to=lat,lon&algo=astar\|dijkstra\|alt&vehicle=car\|ambulance\|boat` | Fastest route on the current flood state |
| `GET /api/route/nearest?from=lat,lon&kind=hospital\|camp&vehicle=...` | Route to the nearest reachable facility |
| `GET /api/route/trace?from=...&to=...&algo=...&vehicle=...&maxSteps=20000` | The search as ordered extract and improve events with heap key and size, for the visualizer |
| `GET /api/viz/heap?calls=10&seed=1` | Triage heap demo: seeded calls inserted into the triage's own heap, then half served; every insert, sift-up, extract and sift-down with the slots after it |
| `GET /api/viz/simplex` | Simplex demo: the dispatch LP of a two-unit, two-call example, the tableau before every pivot with the entering column and leaving row |
| `GET /api/flood` | Flooded roads (slow and closed) as GeoJSON, with the flood version |
| `GET /api/flood/mode` | Rain source (dry, storm, replay, live), current hour and available replays |
| `POST /api/flood/mode` | Switch rain source: `{"mode":"storm","peakMMPerHour":40}`, `{"mode":"replay","replay":"2022"}` |
| `GET /api/sim` | Scenario clock: running or paused, seconds per simulated hour, call seed and rates, simulated time |
| `POST /api/sim/start` | Start or resume the clock; optional `{"tickSec":0.5,"seed":7,"floodCallsPerHour":60}`, and a seed or rate restarts the call stream from that seed |
| `POST /api/sim/stop` | Pause the clock after the step in progress |
| `GET /api/zones/stranded` | Roads no ambulance can reach from any hospital on the current flood state |
| `GET /api/reach?vehicle=` | Minutes from the nearest hospital on the current flood, on a 500 m grid |
| `GET /api/apsp?algo=johnson\|floyd` | Facility-to-facility travel times on the corridor graph, runtimes of both methods and whether they agree |
| `GET /api/supply` | Supply corridors: minimum spanning tree of the relief camps over current two-way travel times, as GeoJSON |
| `GET /api/calls?sort=merge\|quick\|heap\|insertion\|selection\|bubble` | Waiting calls in triage order, with the sort's runtime |
| `POST /api/calls` | Add a call by hand: `{"lat":24.86,"lon":67.01,"people":3,"medical":true,"depthCM":40}` |
| `POST /api/dispatch?method=lp\|greedy` | Run one dispatch round now and use that method for later steps; assignments, objective beside greedy's, simplex pivots, runtime |
| `GET /api/units` | Ambulances and boats with position, status and the rest of their current route |
| `POST /api/routes?from=lat,lon&to=lat,lon&vehicle=...` | Track a route; the scenario loop keeps it valid as the flood changes |
| `GET /api/routes` | Tracked routes |
| `DELETE /api/routes/{id}` | Stop tracking a route |
| `GET /api/bench/latest` | The last `cmd/bench` run: machine description and one row per algorithm and size |
| `GET /api/reports/{name}` | `scenarios` (LP against greedy) or `fleet` (fleet-size sweep), as written by `cmd/scenario` |
| `GET /api/timeline` | Every scenario step so far: flood source and version, slow and closed roads, calls waiting, units sent and busy |
| `GET /api/timeline/{step}/roads` | That step's flooded roads, in the `GET /api/flood` shape |
| `GET /api/events` | Server-Sent Events: `flood` after every simulated hour, `call` for each new call, `assignment` for each unit sent, `unit_move` for each unit that moved or was sent, `occupancy` with the people each facility holds after a round that sent units, `round` with every round's objective beside greedy's, `route` for each recomputed tracked route |

Routes report the flood version they were computed on. Ambulances avoid water from about 20 cm deep; boats cross
closed roads at 3 m/s and are towed on the rest.

The fleet is synthetic (assumption A4): by default 20 ambulances seating 6, starting at ambulance stations, and 10
boats seating 10, at fire stations. Every simulated hour each busy unit moves one leg, then a dispatch round takes the 60 most urgent calls;
medical calls go to hospitals, the rest to relief camps, and calls left unserved keep waiting.

## Benchmarks

```sh
go run ./cmd/bench             # about 5 minutes; writes bench/results.csv
go test -run '^$' -bench . ./internal/...
```

`cmd/bench` times every algorithm over a range of sizes (median of 5 runs, garbage collected before each) and
writes the theoretical bound, the ratio T(n) / g(n) and the measured log-log slope beside the expected one. The
Karachi routing and re-routing cases need `data/graph.bin`. http://127.0.0.1:8080/bench.html charts the last run.

The committed [bench/results.csv](bench/results.csv) (Intel i5-1145G7, Go 1.25.5, Linux) shows:

| Algorithm | Bound | Expected slope | Measured slope |
|---|---|---|---|
| Merge, randomized quick, heap sort (10^3 to 10^6) | n log n | 1 | 1.06, 1.07, 1.12 |
| Insertion, selection, bubble sort (10^3 to 8·10^3) | n^2 | 2 | 2.01, 1.98, 2.12 |
| Fixed-pivot vs randomized quicksort, sorted input | n^2 vs n log n | 2 vs 1 | 2.00 vs 1.04 |
| Floyd-Warshall (V' = 50 to 800) | V^3 | 3 | 2.65 |
| Johnson (V' = 50 to 800, E' = 16 V') | V E log V | 2 | 2.06 |
| Dijkstra, all vertices of growing Karachi subgraphs | (V + E) log V | 1 | 1.10 |
| Heap vs array Dijkstra, Karachi subgraphs of 2,000 to 16,000 vertices | (V + E) log V vs V^2 | 1 vs 2 | 1.10 vs 1.93 |
| Re-routing 200 routes, 1 to 8 workers | 1 / workers | -1 | -0.78 (4.9x on 8) |

Floyd-Warshall's slope is below 3 because fixed costs weigh more at small V'; its ratio to V^3 levels off (0.87 at
400, 0.82 at 800). At 16,000 vertices the heap Dijkstra settles the ball in 3.5 ms and the array version in 304 ms;
scaled by V^2 to the whole map, the array version would need about 50 s against the heap's measured 60 ms. LP
dispatch at the document's size (30 units, 60 calls, 20 facilities) takes 0.1 to 0.9 s depending on the instance,
against about 40 µs for greedy.

Measured once on the whole Karachi graph:

| Workload | Dijkstra | A* | ALT (16 landmarks) | D* Lite |
|---|---|---|---|---|
| 50 random point-to-point queries | 1.62 s | 1.53 s | 0.43 s | |
| 10 trips through the 18 hours of an 80 mm/h storm | | 7.06 s | | 10.24 s |
| 10 trips, each hit by 10 road closures of 300 m | | 4.00 s | | 1.49 s |

A*'s straight-line bound is weak on Karachi: the fastest road (130 km/h) makes the bound small beside real travel
times, so A* settles about 60% of Dijkstra's vertices. ALT's landmark bound settles about 11% and answers 3.8 times
faster than A*, after about 3 s of preprocessing on the first ALT request. D* Lite repairs the previous answer instead of
searching again, which pays when a change is local: after a blocked road it is 2.7 times faster than a fresh A*. Each
hour of a storm, though, rain changes about half of all edge multipliers, so there is nothing local to repair and
D* Lite, which searches without a heuristic, is slower than starting over. That is why the engine keeps the project
document's design of recomputing affected routes with A* after each flood update.

## Scenario reports

```sh
go run ./cmd/scenario          # about 9 minutes; writes bench/scenarios.csv
```

`cmd/scenario` runs the light storm (20 mm/h peak, 18 hours) and the 2020 and 2022 monsoon replays, once with LP
dispatch and once with greedy, each on a fresh world with seed 1, 50 tracked evacuation routes and a frozen clock. A
call's response time is the time it waited in the queue plus the routed travel time of the unit sent to it. The gap
compares LP with greedy on the same rounds: what LP scored against what greedy would have scored on the same input.

The committed [bench/scenarios.csv](bench/scenarios.csv):

| Scenario | Method | Calls | Served | Still waiting | Avg response | Worst response | Re-routes | LP over greedy |
|---|---|---|---|---|---|---|---|---|
| Light storm | LP | 267 | 103 | 164 | 4.0 h | 10.3 h | 435 | +1.1% |
| Light storm | greedy | 267 | 103 | 164 | 4.1 h | 12.2 h | 435 | |
| 2020 replay | LP | 108 | 108 | 0 | 13 min | 85 min | 2325 | +0.7% |
| 2020 replay | greedy | 108 | 108 | 0 | 9 min | 34 min | 2325 | |
| 2022 replay | LP | 406 | 403 | 3 | 13.7 h | 28.7 h | 2074 | +0.4% |
| 2022 replay | greedy | 406 | 403 | 3 | 14.0 h | 29.6 h | 2074 | |

Boats limit the fleet: an ambulance cannot take a call in 20 cm of water or more, so in a flood most calls wait
for one of the 10 boats, and a unit finishes at most one leg per simulated hour. That is why the light storm, which
brings about 15 calls an hour, leaves most of its calls waiting. Summed over the rounds, LP scores above greedy on the
same inputs, but the objective trades urgency against travel time, so it does not always give shorter response
times: in the 2020 replay greedy, which sends the nearest unit, responds faster. Re-routes depend only on the flood, so both methods count the same.

### Fleet size

```sh
go run ./cmd/scenario -sweep   # about 18 minutes; writes bench/fleet.csv
```

The sweep runs each scenario with LP dispatch and 5, 10, 20 and 40 boats (20 ambulances throughout). From the
committed [bench/fleet.csv](bench/fleet.csv):

| Scenario | 5 boats | 10 boats | 20 boats | 40 boats |
|---|---|---|---|---|
| Light storm: served | 22% | 39% | 70% | 100% |
| Light storm: avg response | 3.8 h | 4.0 h | 3.1 h | 46 min |
| 2020 replay: avg response | 15 min | 13 min | 11 min | 11 min |
| 2022 replay: served | 53% | 99% | 99% | 99% |
| 2022 replay: avg response | 23.0 h | 13.7 h | 2.2 h | 23 min |

The 2020 flood is small enough that five boats serve every call. In 2022, ten boats serve nearly everything but
calls wait more than half a day; it takes 40 to bring the average under half an hour. The light storm needs 40 boats to serve
every call, because it brings calls all over the city for 18 hours.

## Assumptions and limitations

The project document's assumptions A1 to A5 apply. On top of them, choices made while building, each documented in
the file that makes it:

- Capacities, fleet size and seats, call rates, triage weights and the dispatch weights Alpha and Beta are
  assumptions, not data.
- Ambulances start at the 20 ambulance stations and boats at the 14 fire stations mapped in OpenStreetMap; with no
  stations of a kind, units start at hospitals and camps instead.
- Dispatch estimates travel times from the corridor matrix, which follows car rules; a reachability check per vehicle
  keeps every chosen unit able to reach its call, but the estimate can still differ from the routed time.
- When capacity makes the LP fractional, the largest share is fixed and the rest is solved again. Rounding can lose
  optimality.
- One scenario step is one simulated hour, matching the hourly rain, and a unit finishes at most one leg per step.
- A* saves little time over Dijkstra on random city-wide queries (about 6%), because its admissible bound uses the
  fastest road's speed; ALT is the fast choice (see Benchmarks).

## Development

```sh
make check     # gofmt, go vet, staticcheck, race tests with -short
make test      # the full race suite, including the Karachi tests (about 3 minutes)
```

CI (`.github/workflows/ci.yml`) runs the same checks and the full suite on every push.

Coding rules for people and agents are in [AGENTS.md](AGENTS.md).
