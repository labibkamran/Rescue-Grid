// Package geo measures distances between WGS84 coordinates and finds the nearest road vertex to a point.
// Distances use the haversine formula on a sphere with the IUGG mean Earth radius (6,371,008.8 m); the error
// against the ellipsoid is under 0.5%, far below OSM positional noise, and the formula never overestimates by
// enough to break the A* lower bound once divided by the top road speed.
package geo

import "math"

const earthRadiusM = 6371008.8

type Point struct {
	Lat, Lon float64
}

func HaversineM(a, b Point) float64 {
	lat1, lat2 := radians(a.Lat), radians(b.Lat)
	dLat := lat2 - lat1
	dLon := radians(b.Lon - a.Lon)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusM * math.Asin(math.Min(1, math.Sqrt(h)))
}

func radians(deg float64) float64 {
	return deg * math.Pi / 180
}
