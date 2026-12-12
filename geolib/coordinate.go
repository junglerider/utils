// Package geolib provides two-dimensional geographic calculations adapted
// from geolib 4.0.2. Coordinates are expressed in degrees and distances in meters.
//
// Calculation functions expect valid, finite coordinates. Use Point.Valid or
// the parsing functions to validate input at the boundary.
package geolib

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	EarthRadius  = 6378137.0
	MinLatitude  = -90.0
	MaxLatitude  = 90.0
	MinLongitude = -180.0
	MaxLongitude = 180.0
)

var (
	ErrInvalidCoordinate = errors.New("geolib: invalid coordinate")
	ErrInvalidUnit       = errors.New("geolib: invalid unit")
	ErrEmptyPoints       = errors.New("geolib: no points")
	ErrNoConvergence     = errors.New("geolib: Vincenty formula did not converge")
	ErrInvalidWKT        = errors.New("geolib: invalid WKT polygon")
)

// Point is a geographic position in decimal degrees.
type Point struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Valid reports whether the point is finite and within geographic ranges.
func (p Point) Valid() bool {
	return IsValidLatitude(p.Latitude) && IsValidLongitude(p.Longitude)
}

// GeoJSON returns the point in longitude, latitude order.
func (p Point) GeoJSON() [2]float64 { return [2]float64{p.Longitude, p.Latitude} }

// PointFromGeoJSON converts longitude, latitude order to a validated point.
func PointFromGeoJSON(coordinates [2]float64) (Point, error) {
	p := Point{Latitude: coordinates[1], Longitude: coordinates[0]}
	if !p.Valid() {
		return Point{}, fmt.Errorf("%w: %v", ErrInvalidCoordinate, coordinates)
	}
	return p, nil
}

func IsValidLatitude(value float64) bool {
	return !math.IsNaN(value) && value >= MinLatitude && value <= MaxLatitude
}

func IsValidLongitude(value float64) bool {
	return !math.IsNaN(value) && value >= MinLongitude && value <= MaxLongitude
}

var sexagesimalPattern = regexp.MustCompile(`^([0-9]{1,3})°\s*([0-9]{1,3}(?:\.[0-9]+)?)['′]\s*(?:([0-9]{1,3}(?:\.[0-9]+)?)["″]\s*)?([NEOSW]?)$`)
var decimalPattern = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

// IsDecimal reports whether value is a finite decimal number string.
func IsDecimal(value string) bool {
	value = strings.TrimSpace(value)
	if !decimalPattern.MatchString(value) {
		return false
	}
	number, err := strconv.ParseFloat(value, 64)
	return err == nil && !math.IsNaN(number) && !math.IsInf(number, 0)
}

// IsSexagesimal reports whether value has the upstream degrees/minutes format.
func IsSexagesimal(value string) bool {
	return sexagesimalPattern.MatchString(strings.TrimSpace(value))
}

// SexagesimalToDecimal parses an upstream-compatible sexagesimal value.
func SexagesimalToDecimal(value string) (float64, error) {
	parts := sexagesimalPattern.FindStringSubmatch(strings.TrimSpace(value))
	if parts == nil {
		return 0, fmt.Errorf("%w: %q is not sexagesimal", ErrInvalidCoordinate, value)
	}
	degrees, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalidCoordinate, err)
	}
	minutes, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalidCoordinate, err)
	}
	var seconds float64
	if parts[3] != "" {
		seconds, err = strconv.ParseFloat(parts[3], 64)
		if err != nil {
			return 0, fmt.Errorf("%w: %v", ErrInvalidCoordinate, err)
		}
	}
	result := degrees + minutes/60 + seconds/3600
	if parts[4] == "S" || parts[4] == "W" {
		result = -result
	}
	return result, nil
}

// ParseDecimal parses a decimal or sexagesimal coordinate value.
func ParseDecimal(value string) (float64, error) {
	value = strings.TrimSpace(value)
	if IsSexagesimal(value) {
		return SexagesimalToDecimal(value)
	}
	if !IsDecimal(value) {
		return 0, fmt.Errorf("%w: %q", ErrInvalidCoordinate, value)
	}
	result, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalidCoordinate, err)
	}
	return result, nil
}

// ParsePoint parses and validates latitude and longitude strings.
func ParsePoint(latitude, longitude string) (Point, error) {
	lat, err := ParseDecimal(latitude)
	if err != nil {
		return Point{}, fmt.Errorf("latitude: %w", err)
	}
	lon, err := ParseDecimal(longitude)
	if err != nil {
		return Point{}, fmt.Errorf("longitude: %w", err)
	}
	p := Point{Latitude: lat, Longitude: lon}
	if !p.Valid() {
		return Point{}, fmt.Errorf("%w: latitude %q, longitude %q", ErrInvalidCoordinate, latitude, longitude)
	}
	return p, nil
}

// ParseJSONPoint accepts a GeoJSON coordinate array or an object using
// lat/latitude and lng/lon/longitude keys. Extra fields are ignored.
func ParseJSONPoint(data []byte) (Point, error) {
	data = []byte(strings.TrimSpace(string(data)))
	if len(data) == 0 {
		return Point{}, fmt.Errorf("%w: empty JSON", ErrInvalidCoordinate)
	}
	var lat, lon json.RawMessage
	switch data[0] {
	case '[':
		var values []json.RawMessage
		if err := json.Unmarshal(data, &values); err != nil {
			return Point{}, fmt.Errorf("%w: %v", ErrInvalidCoordinate, err)
		}
		if len(values) < 2 {
			return Point{}, fmt.Errorf("%w: GeoJSON requires longitude and latitude", ErrInvalidCoordinate)
		}
		lon, lat = values[0], values[1]
	case '{':
		var values map[string]json.RawMessage
		if err := json.Unmarshal(data, &values); err != nil {
			return Point{}, fmt.Errorf("%w: %v", ErrInvalidCoordinate, err)
		}
		for _, key := range []string{"lat", "latitude"} {
			if v, ok := values[key]; ok {
				lat = v
				break
			}
		}
		for _, key := range []string{"lng", "lon", "longitude"} {
			if v, ok := values[key]; ok {
				lon = v
				break
			}
		}
	default:
		return Point{}, fmt.Errorf("%w: expected JSON object or array", ErrInvalidCoordinate)
	}
	parseValue := func(raw json.RawMessage) (string, error) {
		if len(raw) == 0 {
			return "", fmt.Errorf("%w: missing value", ErrInvalidCoordinate)
		}
		if raw[0] == '"' {
			var value string
			if err := json.Unmarshal(raw, &value); err != nil {
				return "", fmt.Errorf("%w: %v", ErrInvalidCoordinate, err)
			}
			return value, nil
		}
		var number json.Number
		if err := json.Unmarshal(raw, &number); err != nil {
			return "", fmt.Errorf("%w: expected number or string", ErrInvalidCoordinate)
		}
		return string(number), nil
	}
	latitude, err := parseValue(lat)
	if err != nil {
		return Point{}, fmt.Errorf("latitude: %w", err)
	}
	longitude, err := parseValue(lon)
	if err != nil {
		return Point{}, fmt.Errorf("longitude: %w", err)
	}
	return ParsePoint(latitude, longitude)
}

// DecimalToSexagesimal formats the absolute value in degrees, minutes and seconds.
func DecimalToSexagesimal(value float64) (string, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "", fmt.Errorf("%w: non-finite value", ErrInvalidCoordinate)
	}
	value = math.Abs(value)
	degrees := math.Floor(value)
	minutesValue := (value - degrees) * 60
	minutes := math.Floor(minutesValue)
	seconds := math.Round((minutesValue-minutes)*60*10000) / 10000
	secondText := strconv.FormatFloat(seconds, 'f', -1, 64)
	if !strings.Contains(secondText, ".") {
		secondText += ".0"
	}
	if seconds < 10 {
		secondText = "0" + secondText
	}
	return fmt.Sprintf("%.0f° %02.0f' %s\"", degrees, minutes, secondText), nil
}

// ToRad converts degrees to radians.
func ToRad(degrees float64) float64 { return degrees * (math.Pi / 180) }

// ToDeg converts radians to degrees.
func ToDeg(radians float64) float64 { return radians * (180 / math.Pi) }
