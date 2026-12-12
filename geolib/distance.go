package geolib

import (
	"fmt"
	"math"
)

// DistanceFunc computes a distance in meters between two points.
type DistanceFunc func(Point, Point) float64

func roundToAccuracy(value, accuracy float64) float64 {
	if accuracy == 0 {
		return value
	}
	if math.IsNaN(accuracy) {
		accuracy = 1
	}
	return math.Round(value/accuracy) * accuracy
}

// GetDistance calculates spherical distance, rounded to the nearest meter.
func GetDistance(from, to Point) float64 {
	return GetDistanceWithAccuracy(from, to, 1)
}

// GetDistanceWithAccuracy rounds to a multiple of accuracy in meters.
// An accuracy of zero returns the unrounded distance.
func GetDistanceWithAccuracy(from, to Point, accuracy float64) float64 {
	fromLat, toLat := ToRad(from.Latitude), ToRad(to.Latitude)
	dLat := math.Sin((toLat - fromLat) / 2)
	dLon := math.Sin(ToRad(to.Longitude-from.Longitude) / 2)
	h := dLat*dLat + math.Cos(fromLat)*math.Cos(toLat)*dLon*dLon
	return roundToAccuracy(2*math.Asin(math.Sqrt(math.Min(1, h)))*EarthRadius, accuracy)
}

// GetPreciseDistance calculates WGS-84 Vincenty distance rounded to a meter.
// It returns ErrNoConvergence for points where Vincenty's iteration fails.
func GetPreciseDistance(from, to Point) (float64, error) {
	return GetPreciseDistanceWithAccuracy(from, to, 1)
}

// GetPreciseDistanceWithAccuracy returns an unrounded result when accuracy is zero.
func GetPreciseDistanceWithAccuracy(from, to Point, accuracy float64) (float64, error) {
	const b = 6356752.314245
	const flattening = 1 / 298.257223563
	l := ToRad(to.Longitude - from.Longitude)
	u1 := math.Atan((1 - flattening) * math.Tan(ToRad(from.Latitude)))
	u2 := math.Atan((1 - flattening) * math.Tan(ToRad(to.Latitude)))
	sinU1, cosU1 := math.Sincos(u1)
	sinU2, cosU2 := math.Sincos(u2)
	lambda := l
	var sinSigma, cosSigma, sigma, cosSqAlpha, cos2SigmaM float64
	converged := false
	for range 100 {
		sinLambda, cosLambda := math.Sincos(lambda)
		x := cosU2 * sinLambda
		y := cosU1*sinU2 - sinU1*cosU2*cosLambda
		sinSigma = math.Sqrt(x*x + y*y)
		if sinSigma == 0 {
			return 0, nil
		}
		cosSigma = sinU1*sinU2 + cosU1*cosU2*cosLambda
		sigma = math.Atan2(sinSigma, cosSigma)
		sinAlpha := cosU1 * cosU2 * sinLambda / sinSigma
		cosSqAlpha = 1 - sinAlpha*sinAlpha
		cos2SigmaM = cosSigma - 2*sinU1*sinU2/cosSqAlpha
		if math.IsNaN(cos2SigmaM) {
			cos2SigmaM = 0
		}
		c := flattening / 16 * cosSqAlpha * (4 + flattening*(4-3*cosSqAlpha))
		previous := lambda
		lambda = l + (1-c)*flattening*sinAlpha*(sigma+c*sinSigma*
			(cos2SigmaM+c*cosSigma*(-1+2*cos2SigmaM*cos2SigmaM)))
		if math.Abs(lambda-previous) <= 1e-12 {
			converged = true
			break
		}
	}
	if !converged {
		return 0, fmt.Errorf("%w: %v to %v", ErrNoConvergence, from, to)
	}
	uSq := cosSqAlpha * (EarthRadius*EarthRadius - b*b) / (b * b)
	a := 1 + uSq/16384*(4096+uSq*(-768+uSq*(320-175*uSq)))
	bb := uSq / 1024 * (256 + uSq*(-128+uSq*(74-47*uSq)))
	deltaSigma := bb * sinSigma * (cos2SigmaM + bb/4*
		(cosSigma*(-1+2*cos2SigmaM*cos2SigmaM)-bb/6*cos2SigmaM*
			(-3+4*sinSigma*sinSigma)*(-3+4*cos2SigmaM*cos2SigmaM)))
	return roundToAccuracy(b*a*(sigma-deltaSigma), accuracy), nil
}

// GetDistanceFromLine returns the distance to the finite line, rounded to a meter.
func GetDistanceFromLine(point, start, end Point) float64 {
	return GetDistanceFromLineWithAccuracy(point, start, end, 1)
}

// GetDistanceFromLineWithAccuracy uses unrounded distances internally.
func GetDistanceFromLineWithAccuracy(point, start, end Point, accuracy float64) float64 {
	d1 := GetDistanceWithAccuracy(start, point, 0)
	d2 := GetDistanceWithAccuracy(point, end, 0)
	d3 := GetDistanceWithAccuracy(start, end, 0)
	if d1 == 0 || d2 == 0 {
		return 0
	}
	if d3 == 0 {
		return roundToAccuracy(d1, accuracy)
	}
	alpha := math.Acos(math.Max(-1, math.Min(1, (d1*d1+d3*d3-d2*d2)/(2*d1*d3))))
	if alpha > math.Pi/2 {
		return roundToAccuracy(d1, accuracy)
	}
	beta := math.Acos(math.Max(-1, math.Min(1, (d2*d2+d3*d3-d1*d1)/(2*d2*d3))))
	if beta > math.Pi/2 {
		return roundToAccuracy(d2, accuracy)
	}
	return roundToAccuracy(math.Sin(alpha)*d1, accuracy)
}

// IsPointInLine reports whether the rounded distance to the segment is zero.
func IsPointInLine(point, start, end Point) bool {
	return GetDistanceFromLine(point, start, end) == 0
}

// IsPointNearLine reports whether the unrounded distance is strictly below distance.
func IsPointNearLine(point, start, end Point, distance float64) bool {
	return GetDistanceFromLineWithAccuracy(point, start, end, 0) < distance
}

// IsPointWithinRadius reports whether the unrounded distance is strictly below radius.
func IsPointWithinRadius(point, center Point, radius float64) bool {
	return GetDistanceWithAccuracy(point, center, 0) < radius
}
