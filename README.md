# Rescue-Grid

Karachi Flood Evacuation and Rescue Dispatch Engine: a Go engine that routes evacuees and dispatches rescue units
across Karachi's real road network while floodwater closes roads.

It loads an OpenStreetMap extract of Karachi as a weighted graph, marks flooded roads slow or closed from live rain,
a scripted storm or a replay of the 2020 and 2022 monsoons, and answers three questions continuously:

1. What is the safest route from here to the nearest hospital or relief camp?
2. Which emergency calls go first?
3. Which boat or ambulance should take each call?

Every core algorithm is written from scratch: binary heap, six sorting algorithms, BFS/DFS, Dijkstra, A*,
Bellman-Ford, Floyd-Warshall, Johnson and a simplex solver. Third-party code only parses map data and draws the map.

## Requirements

- Go 1.25 or newer

## Data

`karachi-map/planet_66.757,24.774_67.443,25.126.osm.pbf` is a BBBike OpenStreetMap extract of Karachi.

## Usage

Build the road graph and facility list once from the OSM extract (about 2 seconds):

```sh
go run ./cmd/ingest
```

This writes `data/graph.bin` (largest connected component: 204,570 vertices, 562,534 edges) and
`data/facilities.json` (333 hospitals and relief camps). Both files are generated and not committed.

## Development

```sh
gofmt -l .
go vet ./...
staticcheck ./...
go test -race ./...
```

Coding rules for people and agents are in [AGENTS.md](AGENTS.md).
