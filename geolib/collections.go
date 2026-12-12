package geolib

import (
	"fmt"
	"sort"
)

// TimedPoint is a point with a Unix timestamp in milliseconds.
type TimedPoint struct {
	Point
	Time float64
}

// GetSpeed returns meters per second, using the default rounded distance.
// Equal timestamps produce IEEE infinity or NaN, as in the upstream package.
func GetSpeed(start, end TimedPoint) float64 {
	return GetDistance(start.Point, end.Point) / (end.Time - start.Time) * 1000
}

// GetSpeedWithDistance uses a custom distance function.
func GetSpeedWithDistance(start, end TimedPoint, distance DistanceFunc) (float64, error) {
	if distance == nil {
		return 0, fmt.Errorf("geolib: nil distance function")
	}
	return distance(start.Point, end.Point) / (end.Time - start.Time) * 1000, nil
}

// GetPathLength returns the sum of rounded distances between adjacent points.
func GetPathLength(points []Point) float64 {
	return pathLength(points, GetDistance)
}

// GetPathLengthWithDistance uses a custom distance function. It receives each
// current point first and the previous point second, matching upstream.
func GetPathLengthWithDistance(points []Point, distance DistanceFunc) (float64, error) {
	if distance == nil {
		return 0, fmt.Errorf("geolib: nil distance function")
	}
	return pathLength(points, distance), nil
}

func pathLength(points []Point, distance DistanceFunc) float64 {
	var total float64
	for i := 1; i < len(points); i++ {
		total += distance(points[i], points[i-1])
	}
	return total
}

type distanceItem[T any] struct {
	value    T
	distance float64
}

func orderByDistance[T any](origin Point, values []T, pointOf func(T) Point, distance DistanceFunc) []T {
	items := make([]distanceItem[T], len(values))
	for i, value := range values {
		items[i] = distanceItem[T]{value: value, distance: distance(origin, pointOf(value))}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].distance < items[j].distance })
	result := make([]T, len(values))
	for i, item := range items {
		result[i] = item.value
	}
	return result
}

// OrderByDistance returns a stable, sorted copy of points.
func OrderByDistance(origin Point, points []Point) []Point {
	return orderByDistance(origin, points, func(p Point) Point { return p }, GetDistance)
}

// OrderByDistanceBy sorts arbitrary values without losing their other fields.
// Each point and distance is evaluated once.
func OrderByDistanceBy[T any](origin Point, values []T, pointOf func(T) Point, distance DistanceFunc) ([]T, error) {
	if pointOf == nil || distance == nil {
		return nil, fmt.Errorf("geolib: nil point or distance function")
	}
	return orderByDistance(origin, values, pointOf, distance), nil
}

// FindNearest returns the first nearest point, or false for an empty slice.
func FindNearest(origin Point, points []Point) (Point, bool) {
	if len(points) == 0 {
		return Point{}, false
	}
	return OrderByDistance(origin, points)[0], true
}

// FindNearestBy returns the first nearest value without discarding its fields.
func FindNearestBy[T any](origin Point, values []T, pointOf func(T) Point, distance DistanceFunc) (T, bool, error) {
	var zero T
	if pointOf == nil || distance == nil {
		return zero, false, fmt.Errorf("geolib: nil point or distance function")
	}
	if len(values) == 0 {
		return zero, false, nil
	}
	return orderByDistance(origin, values, pointOf, distance)[0], true, nil
}
