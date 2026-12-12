package geolib

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var distanceFactors = map[string]float64{
	"m": 1, "km": 0.001, "cm": 100, "mm": 1000,
	"mi": 0.0006213711922373339, "sm": 0.0005398938352762313,
	"ft": 3.2808398950131235, "in": 39.37007874015748, "yd": 1.0936132983377078,
}

var areaFactors = map[string]float64{
	"m2": 1, "sqm": 1, "km2": 0.000001, "sqkm": 0.000001,
	"ha": 0.0001, "a": 0.01, "ft2": 10.763911, "sqft": 10.763911,
	"yd2": 1.19599, "sqyd": 1.19599, "in2": 1550.0031, "sqin": 1550.0031,
}

// ConvertDistance converts meters to an upstream distance unit.
func ConvertDistance(meters float64, unit string) (float64, error) {
	factor, ok := distanceFactors[unit]
	if !ok {
		return 0, fmt.Errorf("%w: distance %q", ErrInvalidUnit, unit)
	}
	return meters * factor, nil
}

// ConvertArea converts square meters to an upstream area unit.
func ConvertArea(squareMeters float64, unit string) (float64, error) {
	factor, ok := areaFactors[unit]
	if !ok {
		return 0, fmt.Errorf("%w: area %q", ErrInvalidUnit, unit)
	}
	return squareMeters * factor, nil
}

// ConvertSpeed converts meters per second to kmh or mph.
func ConvertSpeed(metersPerSecond float64, unit string) (float64, error) {
	switch unit {
	case "kmh":
		return metersPerSecond * 3600 * distanceFactors["km"], nil
	case "mph":
		return metersPerSecond * 3600 * distanceFactors["mi"], nil
	default:
		return 0, fmt.Errorf("%w: speed %q", ErrInvalidUnit, unit)
	}
}

var polygonPattern = regexp.MustCompile(`(?i)^\s*POLYGON\s*(?:ZM|Z|M)?\s*\(\s*\(?([^()]*)\)`)

// WKTToPolygon parses the exterior ring of a WKT polygon, ignoring holes
// and extra dimensions. Malformed coordinate values are reported as errors.
func WKTToPolygon(wkt string) ([]Point, error) {
	match := polygonPattern.FindStringSubmatch(wkt)
	if match == nil {
		return nil, ErrInvalidWKT
	}
	positions := strings.Split(match[1], ",")
	points := make([]Point, 0, len(positions))
	for _, position := range positions {
		fields := strings.Fields(position)
		if len(fields) < 2 {
			return nil, fmt.Errorf("%w: position %q", ErrInvalidWKT, position)
		}
		lon, err := strconv.ParseFloat(fields[0], 64)
		if err != nil {
			return nil, fmt.Errorf("%w: longitude %q", ErrInvalidWKT, fields[0])
		}
		lat, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return nil, fmt.Errorf("%w: latitude %q", ErrInvalidWKT, fields[1])
		}
		point := Point{Latitude: lat, Longitude: lon}
		if !point.Valid() {
			return nil, fmt.Errorf("%w: coordinate %q", ErrInvalidWKT, position)
		}
		points = append(points, point)
	}
	return points, nil
}
