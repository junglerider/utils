package geolib

import (
	"fmt"
	"math"
)

// BearingFunc computes a bearing in degrees.
type BearingFunc func(Point, Point) float64

// GetGreatCircleBearing calculates the initial great-circle bearing.
func GetGreatCircleBearing(origin, dest Point) float64 {
	lat1, lat2 := ToRad(origin.Latitude), ToRad(dest.Latitude)
	dLon := ToRad(dest.Longitude) - ToRad(origin.Longitude)
	bearing := ToDeg(math.Atan2(math.Sin(dLon)*math.Cos(lat2),
		math.Cos(lat1)*math.Sin(lat2)-math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)))
	return math.Mod(bearing+360, 360)
}

// GetRhumbLineBearing calculates the constant rhumb-line bearing. Its formula
// is adapted from Turf's MIT-licensed rhumb-bearing implementation.
func GetRhumbLineBearing(origin, dest Point) float64 {
	dLon := ToRad(dest.Longitude - origin.Longitude)
	if dLon > math.Pi {
		dLon -= 2 * math.Pi
	}
	if dLon < -math.Pi {
		dLon += 2 * math.Pi
	}
	lat1, lat2 := ToRad(origin.Latitude), ToRad(dest.Latitude)
	mercatorDifference := math.Log(math.Tan(lat2/2+math.Pi/4) / math.Tan(lat1/2+math.Pi/4))
	return math.Mod(ToDeg(math.Atan2(dLon, mercatorDifference))+360, 360)
}

// GetCompassDirection returns a 16-point direction using a rhumb-line bearing.
func GetCompassDirection(origin, dest Point) (string, error) {
	return GetCompassDirectionWithBearing(origin, dest, GetRhumbLineBearing)
}

// GetCompassDirectionWithBearing uses a caller-supplied bearing function.
func GetCompassDirectionWithBearing(origin, dest Point, bearingFn BearingFunc) (string, error) {
	if bearingFn == nil {
		return "", fmt.Errorf("geolib: nil bearing function")
	}
	bearing := bearingFn(origin, dest)
	if math.IsNaN(bearing) || math.IsInf(bearing, 0) {
		return "", fmt.Errorf("geolib: invalid bearing %v", bearing)
	}
	directions := [...]string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE", "S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}
	index := math.Floor(bearing/22.5 + 0.5)
	if index < 1 || index > 15 {
		return "N", nil
	}
	return directions[int(index)], nil
}

// GetRoughCompassDirection reduces a 16-point direction to N, E, S, or W.
func GetRoughCompassDirection(direction string) (string, error) {
	switch direction {
	case "NNE", "NE", "NNW", "N":
		return "N", nil
	case "ENE", "E", "ESE", "SE":
		return "E", nil
	case "SSE", "S", "SSW", "SW":
		return "S", nil
	case "WSW", "W", "WNW", "NW":
		return "W", nil
	default:
		return "", fmt.Errorf("geolib: invalid compass direction %q", direction)
	}
}

// ComputeDestinationPoint returns a destination on the default spherical earth.
func ComputeDestinationPoint(start Point, distance, bearing float64) Point {
	return destinationPoint(start, distance, bearing, EarthRadius)
}

// ComputeDestinationPointWithRadius uses a caller-supplied radius in meters.
func ComputeDestinationPointWithRadius(start Point, distance, bearing, radius float64) (Point, error) {
	if radius <= 0 || math.IsNaN(radius) || math.IsInf(radius, 0) {
		return Point{}, fmt.Errorf("geolib: invalid radius %v", radius)
	}
	return destinationPoint(start, distance, bearing, radius), nil
}

func destinationPoint(start Point, distance, bearing, radius float64) Point {
	delta, theta := distance/radius, ToRad(bearing)
	phi1, lambda1 := ToRad(start.Latitude), ToRad(start.Longitude)
	phi2 := math.Asin(math.Sin(phi1)*math.Cos(delta) + math.Cos(phi1)*math.Sin(delta)*math.Cos(theta))
	lambda2 := lambda1 + math.Atan2(math.Sin(theta)*math.Sin(delta)*math.Cos(phi1),
		math.Cos(delta)-math.Sin(phi1)*math.Sin(phi2))
	longitude := ToDeg(lambda2)
	if longitude < MinLongitude || longitude > MaxLongitude {
		longitude = ToDeg(math.Mod(lambda2+3*math.Pi, 2*math.Pi) - math.Pi)
	}
	return Point{Latitude: ToDeg(phi2), Longitude: longitude}
}
