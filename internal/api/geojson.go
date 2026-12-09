// Minimal GeoJSON types for API responses (RFC 7946). Coordinates are [lon, lat], as the RFC requires; Leaflet's
// L.geoJSON reads them in that order.

package api

type FeatureCollection struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
}

type Feature struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties"`
	Geometry   Geometry       `json:"geometry"`
}

type Geometry struct {
	Type        string `json:"type"`
	Coordinates any    `json:"coordinates"`
}

func newFeatureCollection(features []Feature) FeatureCollection {
	if features == nil {
		features = []Feature{}
	}
	return FeatureCollection{Type: "FeatureCollection", Features: features}
}

func multiLineFeature(lines [][][2]float64, props map[string]any) Feature {
	return Feature{Type: "Feature", Properties: props, Geometry: Geometry{Type: "MultiLineString", Coordinates: lines}}
}
