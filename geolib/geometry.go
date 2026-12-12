package geolib

import (
	"fmt"
	"math"
	"math/big"
)

// Bounds is a latitude/longitude bounding box. MinLongitude greater than
// MaxLongitude denotes a box crossing the antimeridian.
type Bounds struct {
	MinLatitude, MaxLatitude   float64
	MinLongitude, MaxLongitude float64
}

// GetBounds returns the coordinate-wise minimum and maximum of points.
func GetBounds(points []Point) (Bounds, error) {
	if len(points) == 0 {
		return Bounds{}, ErrEmptyPoints
	}
	b := Bounds{points[0].Latitude, points[0].Latitude, points[0].Longitude, points[0].Longitude}
	for _, p := range points[1:] {
		b.MinLatitude = math.Min(b.MinLatitude, p.Latitude)
		b.MaxLatitude = math.Max(b.MaxLatitude, p.Latitude)
		b.MinLongitude = math.Min(b.MinLongitude, p.Longitude)
		b.MaxLongitude = math.Max(b.MaxLongitude, p.Longitude)
	}
	return b, nil
}

// GetCenter returns the spherical average of the supplied points.
func GetCenter(points []Point) (Point, error) {
	if len(points) == 0 {
		return Point{}, ErrEmptyPoints
	}
	var x, y, z float64
	for _, p := range points {
		lat, lon := ToRad(p.Latitude), ToRad(p.Longitude)
		x += math.Cos(lat) * math.Cos(lon)
		y += math.Cos(lat) * math.Sin(lon)
		z += math.Sin(lat)
	}
	n := float64(len(points))
	x, y, z = x/n, y/n, z/n
	return Point{Latitude: ToDeg(math.Atan2(z, math.Sqrt(x*x+y*y))), Longitude: ToDeg(math.Atan2(y, x))}, nil
}

// GetCenterOfBounds returns the bounds midpoint rounded to six decimal places.
func GetCenterOfBounds(points []Point) (Point, error) {
	b, err := GetBounds(points)
	if err != nil {
		return Point{}, err
	}
	// Match JavaScript toFixed: round the exact float to six decimals, with ties away from zero.
	round := func(value float64) (float64, error) {
		number := new(big.Rat).SetFloat64(value)
		if number == nil {
			return 0, fmt.Errorf("%w: non-finite center", ErrInvalidCoordinate)
		}
		number.Mul(number, big.NewRat(1000000, 1))
		quotient, remainder := new(big.Int), new(big.Int)
		quotient.QuoRem(number.Num(), number.Denom(), remainder)
		remainder.Abs(remainder).Lsh(remainder, 1)
		if remainder.Cmp(number.Denom()) >= 0 {
			if value < 0 {
				quotient.Sub(quotient, big.NewInt(1))
			} else {
				quotient.Add(quotient, big.NewInt(1))
			}
		}
		if quotient.Sign() == 0 && math.Signbit(value) {
			return math.Copysign(0, -1), nil
		}
		result, _ := new(big.Rat).SetFrac(quotient, big.NewInt(1000000)).Float64()
		return result, nil
	}
	latitude, err := round(b.MinLatitude + (b.MaxLatitude-b.MinLatitude)/2)
	if err != nil {
		return Point{}, fmt.Errorf("geolib: round center latitude: %w", err)
	}
	longitude, err := round(b.MinLongitude + (b.MaxLongitude-b.MinLongitude)/2)
	if err != nil {
		return Point{}, fmt.Errorf("geolib: round center longitude: %w", err)
	}
	return Point{
		Latitude:  latitude,
		Longitude: longitude,
	}, nil
}

// GetBoundsOfDistance returns the southwestern and northeastern bounds of a
// spherical radius. The longitude values can cross the antimeridian.
func GetBoundsOfDistance(point Point, distance float64) [2]Point {
	lat, lon := ToRad(point.Latitude), ToRad(point.Longitude)
	dist := distance / EarthRadius
	minLat, maxLat := lat-dist, lat+dist
	var minLon, maxLon float64
	if minLat > -math.Pi/2 && maxLat < math.Pi/2 {
		delta := math.Asin(math.Sin(dist) / math.Cos(lat))
		minLon, maxLon = lon-delta, lon+delta
		if minLon < -math.Pi {
			minLon += 2 * math.Pi
		}
		if maxLon > math.Pi {
			maxLon -= 2 * math.Pi
		}
	} else {
		minLat, maxLat = math.Max(minLat, -math.Pi/2), math.Min(maxLat, math.Pi/2)
		minLon, maxLon = -math.Pi, math.Pi
	}
	return [2]Point{
		{Latitude: ToDeg(minLat), Longitude: ToDeg(minLon)},
		{Latitude: ToDeg(maxLat), Longitude: ToDeg(maxLon)},
	}
}

// IsPointInBoundingBox includes edges and supports antimeridian-crossing boxes.
func IsPointInBoundingBox(p Point, b Bounds) bool {
	if p.Latitude < b.MinLatitude || p.Latitude > b.MaxLatitude || math.IsNaN(p.Latitude) {
		return false
	}
	if b.MinLongitude <= b.MaxLongitude {
		return p.Longitude >= b.MinLongitude && p.Longitude <= b.MaxLongitude
	}
	return p.Longitude >= b.MinLongitude || p.Longitude <= b.MaxLongitude
}

// IsPointInPolygon uses the upstream longitude-wrapping ray-casting algorithm.
func IsPointInPolygon(point Point, polygon []Point) bool {
	inside := false
	for i, j := 0, len(polygon)-1; i < len(polygon); j, i = i, i+1 {
		span := polygon[j].Longitude - polygon[i].Longitude
		if span > 180 && span < 360 {
			span -= 360
		} else if span < -180 && span > -360 {
			span += 360
		}
		if span == 0 {
			continue
		}
		minimum := 0.0
		if span < 0 {
			minimum = -360
		}
		offset := point.Longitude - polygon[i].Longitude
		if offset < minimum || offset >= minimum+360 {
			offset -= math.Floor((offset-minimum)/360) * 360
		}
		if ((span > 0 && offset < span) || (span < 0 && offset >= span)) &&
			point.Latitude < (polygon[j].Latitude-polygon[i].Latitude)*offset/span+polygon[i].Latitude {
			inside = !inside
		}
	}
	return inside
}

// GetAreaOfPolygon returns the upstream spherical polygon area in square meters.
func GetAreaOfPolygon(points []Point) float64 {
	if len(points) < 3 {
		return 0
	}
	var area float64
	for i, p := range points {
		middle, upper := points[(i+1)%len(points)], points[(i+2)%len(points)]
		area += (ToRad(upper.Longitude) - ToRad(p.Longitude)) * math.Sin(ToRad(middle.Latitude))
	}
	return math.Abs(area * EarthRadius * EarthRadius / 2)
}

type vector [3]float64

func vectorOf(p Point) vector {
	lat, lon := ToRad(p.Latitude), ToRad(p.Longitude)
	return vector{math.Cos(lat) * math.Cos(lon), math.Cos(lat) * math.Sin(lon), math.Sin(lat)}
}
func cross(a, b vector) vector {
	return vector{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func dot(a, b vector) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func normal(a, b vector) vector {
	return cross(vector{a[0] - b[0], a[1] - b[1], a[2] - b[2]},
		vector{a[0] + b[0], a[1] + b[1], a[2] + b[2]})
}
func normalize(v vector) (vector, bool) {
	length := math.Sqrt(dot(v, v))
	if length < 1e-12 {
		return vector{}, false
	}
	return vector{v[0] / length, v[1] / length, v[2] / length}, true
}
func onArc(start, end, normal, point vector) bool {
	return dot(cross(start, point), normal) >= -1e-12 && dot(cross(point, end), normal) >= -1e-12
}

// GetIntersectionOfLines finds the intersection of two shorter great-circle
// arcs. The boolean is false if there is no unique intersection.
func GetIntersectionOfLines(a, b, c, d Point) (Point, bool) {
	start1, end1, start2, end2 := vectorOf(a), vectorOf(b), vectorOf(c), vectorOf(d)
	n1, ok := normalize(normal(start1, end1))
	if !ok {
		return Point{}, false
	}
	n2, ok := normalize(normal(start2, end2))
	if !ok {
		return Point{}, false
	}
	intersection, ok := normalize(cross(n1, n2))
	if !ok {
		return Point{}, false
	}
	for _, candidate := range [2]vector{intersection, {-intersection[0], -intersection[1], -intersection[2]}} {
		if onArc(start1, end1, n1, candidate) && onArc(start2, end2, n2, candidate) {
			return Point{
				Latitude:  ToDeg(math.Atan2(candidate[2], math.Sqrt(candidate[0]*candidate[0]+candidate[1]*candidate[1]))),
				Longitude: ToDeg(math.Atan2(candidate[1], candidate[0])),
			}, true
		}
	}
	return Point{}, false
}

// Validate reports an invalid bounding box. Antimeridian-crossing longitudes
// are allowed.
func (b Bounds) Validate() error {
	if !IsValidLatitude(b.MinLatitude) || !IsValidLatitude(b.MaxLatitude) ||
		!IsValidLongitude(b.MinLongitude) || !IsValidLongitude(b.MaxLongitude) ||
		b.MinLatitude > b.MaxLatitude {
		return fmt.Errorf("%w: invalid bounds", ErrInvalidCoordinate)
	}
	return nil
}
