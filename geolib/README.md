# geolib

A Go adaptation of [manuelbieh/geolib](https://github.com/manuelbieh/geolib/tree/v4.0.2) NPM. It provides two-dimensional geographic calculations using only the Go standard library. The library covers distance calculations from coordinates, navigation functions, map geometry, geo-aware collections and conversion functions.

## Coordinates and units

`Point` contains decimal `Latitude` and `Longitude` in degrees. Its `Valid` method checks finiteness and the ranges [-90, 90] and [-180, 180]. Calculation functions expect valid, finite points; validate untrusted input first. Distance, radius, and accuracy arguments must be finite and nonnegative. Custom callbacks must return finite values.

Distances are in meters, areas in square meters, bearings in degrees, and timestamps in milliseconds. Calculations are 2D; elevation is ignored. The default spherical earth radius is `EarthRadius` (6,378,137 meters).

```go
import (
    "log"

    "github.com/github.com/junglerider/utils/geolib"
)

start, err := geolib.ParsePoint("52° 31' 6.9996\" N", "13.408056")
if err != nil {
    log.Fatal(err)
}
end := geolib.Point{Latitude: 51.519475, Longitude: 7.46694444}

meters := geolib.GetDistance(start, end)
km, err := geolib.ConvertDistance(meters, "km")
if err != nil {
    log.Fatal(err)
}
_ = km
```

`PointFromGeoJSON` and `Point.GeoJSON` convert `[longitude, latitude]` arrays. `ParseJSONPoint` accepts a JSON array or object using `lat`/`latitude` and `lng`/`lon`/`longitude`, with numeric or string values. It ignores extra fields and chooses the first present key in those orders. `ParsePoint` and `ParseDecimal` accept decimal or upstream-style sexagesimal strings.

## API

| Category | Functions |
| --- | --- |
| Distance | `GetDistance`, `GetDistanceWithAccuracy`, `GetPreciseDistance`, `GetPreciseDistanceWithAccuracy`, `GetDistanceFromLine`, `GetDistanceFromLineWithAccuracy`, `IsPointInLine`, `IsPointNearLine`, `IsPointWithinRadius` |
| Coordinates | `Point.Valid`, `Point.GeoJSON`, `PointFromGeoJSON`, `ParsePoint`, `ParseJSONPoint`, `ParseDecimal`, `IsDecimal`, `IsSexagesimal`, `IsValidLatitude`, `IsValidLongitude`, `SexagesimalToDecimal`, `DecimalToSexagesimal`, `ToRad`, `ToDeg` |
| Navigation | `GetGreatCircleBearing`, `GetRhumbLineBearing`, `GetCompassDirection`, `GetCompassDirectionWithBearing`, `GetRoughCompassDirection`, `ComputeDestinationPoint`, `ComputeDestinationPointWithRadius` |
| Geometry | `GetBounds`, `GetBoundsOfDistance`, `GetCenter`, `GetCenterOfBounds`, `GetAreaOfPolygon`, `GetIntersectionOfLines`, `IsPointInBoundingBox`, `IsPointInPolygon`, `Bounds.Validate` |
| Collections | `OrderByDistance`, `OrderByDistanceBy`, `FindNearest`, `FindNearestBy`, `GetPathLength`, `GetPathLengthWithDistance`, `GetSpeed`, `GetSpeedWithDistance` |
| Conversion | `ConvertDistance`, `ConvertArea`, `ConvertSpeed`, `WKTToPolygon` |

### GetDistance

Calculates spherical distance in meters, rounded to the nearest meter.

```go
meters := geolib.GetDistance(
	geolib.Point{Latitude: 52.52, Longitude: 13.405},
	geolib.Point{Latitude: 51.5074, Longitude: -0.1278},
)
```

### GetDistanceWithAccuracy

Calculates spherical distance and rounds it to a requested meter accuracy.

```go
meters := geolib.GetDistanceWithAccuracy(start, end, 10)
```

### GetPreciseDistance

Calculates WGS-84 Vincenty distance in meters, rounded to the nearest meter.

```go
meters, err := geolib.GetPreciseDistance(start, end)
```

### GetPreciseDistanceWithAccuracy

Calculates precise distance and rounds it to a requested meter accuracy.

```go
meters, err := geolib.GetPreciseDistanceWithAccuracy(start, end, 100)
```

### GetDistanceFromLine

Calculates the distance from a point to a finite line segment, rounded to a meter.

```go
meters := geolib.GetDistanceFromLine(point, start, end)
```

### GetDistanceFromLineWithAccuracy

Calculates line-segment distance with the requested meter accuracy.

```go
meters := geolib.GetDistanceFromLineWithAccuracy(point, start, end, 10)
```

### IsPointInLine

Reports whether the rounded distance from a point to a segment is zero.

```go
inside := geolib.IsPointInLine(point, start, end)
```

### IsPointNearLine

Reports whether a point is strictly closer to a segment than the given distance.

```go
near := geolib.IsPointNearLine(point, start, end, 100)
```

### IsPointWithinRadius

Reports whether a point is strictly closer to a center than the given radius.

```go
inside := geolib.IsPointWithinRadius(point, center, 1000)
```

### GetGreatCircleBearing

Calculates the initial great-circle bearing in degrees.

```go
bearing := geolib.GetGreatCircleBearing(start, end) // 0 through 360
```

### GetRhumbLineBearing

Calculates the constant bearing between two points in degrees.

```go
bearing := geolib.GetRhumbLineBearing(start, end) // 0 through 360
```

### GetCompassDirection

Returns a 16-point compass direction using a rhumb-line bearing.

```go
direction, err := geolib.GetCompassDirection(start, end)
```

### GetCompassDirectionWithBearing

Returns a compass direction using a caller-supplied bearing function.

```go
direction, err := geolib.GetCompassDirectionWithBearing(start, end, geolib.GetGreatCircleBearing)
```

### GetRoughCompassDirection

Reduces a 16-point direction to north, east, south, or west.

```go
direction, err := geolib.GetRoughCompassDirection("NNE") // "N"
```

### ComputeDestinationPoint

Calculates a destination point using the default Earth radius.

```go
destination := geolib.ComputeDestinationPoint(start, 1000, 90)
```

### ComputeDestinationPointWithRadius

Calculates a destination point using a custom spherical Earth radius.

```go
destination, err := geolib.ComputeDestinationPointWithRadius(start, 1000, 90, geolib.EarthRadius)
```

### GetBounds

Returns coordinate-wise minimum and maximum values for a set of points.

```go
bounds, err := geolib.GetBounds([]geolib.Point{start, end})
```

### GetBoundsOfDistance

Returns southwest and northeast bounds around a point at a given radius.

```go
bounds := geolib.GetBoundsOfDistance(start, 1000)
```

### GetCenter

Returns the spherical average of a set of points.

```go
center, err := geolib.GetCenter([]geolib.Point{start, end})
```

### GetCenterOfBounds

Returns the midpoint of a set's coordinate bounds, rounded to six decimal places.

```go
center, err := geolib.GetCenterOfBounds([]geolib.Point{start, end})
```

### GetAreaOfPolygon

Calculates the upstream spherical area of a polygon in square meters.

```go
area := geolib.GetAreaOfPolygon(polygon)
```

### GetIntersectionOfLines

Finds the unique intersection of two shorter great-circle arcs.

```go
intersection, ok := geolib.GetIntersectionOfLines(a, b, c, d)
```

### IsPointInBoundingBox

Reports whether a point is inside bounds, including edges and antimeridian-crossing boxes.

```go
inside := geolib.IsPointInBoundingBox(point, bounds)
```

### IsPointInPolygon

Reports whether a point is inside a polygon using longitude-wrapped ray casting.

```go
inside := geolib.IsPointInPolygon(point, polygon)
```

### Bounds.Validate

Reports whether bounds have valid coordinates and an ordered latitude range.

```go
err := bounds.Validate()
```

### Point.Valid

Reports whether latitude and longitude are finite and within geographic ranges.

```go
valid := geolib.Point{Latitude: 51.5, Longitude: -0.12}.Valid() // true
```

### Point.GeoJSON

Returns longitude and latitude as a GeoJSON coordinate pair.

```go
coordinates := geolib.Point{Latitude: 51.5, Longitude: -0.12}.GeoJSON() // [2]float64{-0.12, 51.5}
```

### PointFromGeoJSON

Converts a `[longitude, latitude]` pair and validates it.

```go
point, err := geolib.PointFromGeoJSON([2]float64{-0.12, 51.5})
```

### ParsePoint

Parses and validates decimal or sexagesimal latitude and longitude strings.

```go
point, err := geolib.ParsePoint("52° 31' 6.9996\" N", "13.408056")
```

### ParseJSONPoint

Parses a GeoJSON coordinate array or a JSON object with latitude and longitude keys.

```go
point, err := geolib.ParseJSONPoint([]byte(`{"lat":"51.5","lon":"-0.12"}`))
```

### ParseDecimal

Parses a decimal or upstream-style sexagesimal coordinate.

```go
latitude, err := geolib.ParseDecimal("52° 31' 6.9996\" N")
```

### IsDecimal

Reports whether a string is a finite decimal number.

```go
valid := geolib.IsDecimal("-12.25") // true
```

### IsSexagesimal

Reports whether a string uses the supported degrees and minutes format.

```go
valid := geolib.IsSexagesimal("52° 31' 6.9996\" N") // true
```

### IsValidLatitude

Reports whether a latitude is finite and between -90 and 90 degrees.

```go
valid := geolib.IsValidLatitude(51.5) // true
```

### IsValidLongitude

Reports whether a longitude is finite and between -180 and 180 degrees.

```go
valid := geolib.IsValidLongitude(-0.12) // true
```

### SexagesimalToDecimal

Converts an upstream-style sexagesimal coordinate to decimal degrees.

```go
latitude, err := geolib.SexagesimalToDecimal("52° 31' 6.9996\" N")
```

### DecimalToSexagesimal

Formats decimal degrees as degrees, minutes, and seconds.

```go
latitude, err := geolib.DecimalToSexagesimal(52.518611)
```

### ToRad

Converts degrees to radians.

```go
radians := geolib.ToRad(180) // pi
```

### ToDeg

Converts radians to degrees.

```go
degrees := geolib.ToDeg(math.Pi) // 180
```

### OrderByDistance

Returns a stable copy of points sorted by distance from the origin.

```go
ordered := geolib.OrderByDistance(origin, []geolib.Point{start, end})
```

### OrderByDistanceBy

Sorts arbitrary values by their extracted points and preserves their metadata.

```go
ordered, err := geolib.OrderByDistanceBy(origin, places,
	func(place Place) geolib.Point { return place.Point },
	geolib.GetDistance,
)
```

### FindNearest

Returns the nearest point and false when the input is empty.

```go
nearest, found := geolib.FindNearest(origin, []geolib.Point{start, end})
```

### FindNearestBy

Returns the nearest arbitrary value while preserving its fields.

```go
nearest, found, err := geolib.FindNearestBy(origin, places,
	func(place Place) geolib.Point { return place.Point },
	geolib.GetDistance,
)
```

### GetPathLength

Returns the sum of rounded distances between adjacent points.

```go
meters := geolib.GetPathLength([]geolib.Point{start, middle, end})
```

### GetPathLengthWithDistance

Returns path length using a custom distance function.

```go
precise := func(from, to geolib.Point) float64 {
	distance, _ := geolib.GetPreciseDistance(from, to)
	return distance
}
meters, err := geolib.GetPathLengthWithDistance([]geolib.Point{start, middle, end}, precise)
```

### GetSpeed

Calculates meters per second using the default distance calculation.

```go
speed := geolib.GetSpeed(startTimed, endTimed)
```

### GetSpeedWithDistance

Calculates meters per second using a custom distance function.

```go
precise := func(from, to geolib.Point) float64 {
	distance, _ := geolib.GetPreciseDistance(from, to)
	return distance
}
speed, err := geolib.GetSpeedWithDistance(startTimed, endTimed, precise)
```

### ConvertDistance

Converts meters to a supported distance unit.

```go
kilometers, err := geolib.ConvertDistance(1000, "km") // 1
```

### ConvertArea

Converts square meters to a supported area unit.

```go
hectares, err := geolib.ConvertArea(10000, "ha") // 1
```

### ConvertSpeed

Converts meters per second to kilometers per hour or miles per hour.

```go
kilometersPerHour, err := geolib.ConvertSpeed(10, "kmh")
```

### WKTToPolygon

Extracts the exterior ring of a WKT polygon.

```go
polygon, err := geolib.WKTToPolygon("POLYGON ((13.405 52.52, 13.415 52.52, 13.415 52.51, 13.405 52.52))")
```

## Differences from JavaScript

The Go API uses explicit typed inputs, callback functions, and errors rather than dynamic object introspection, overloads, and JavaScript coercion. `ParseJSONPoint` normalizes supported object and array shapes into a `Point`; it does not retain extra fields. Use the generic collection helpers when sorting user-defined values and retaining metadata. The JavaScript key lookup, raw-coordinate accessor, and polymorphic `toDecimal` helpers are represented by typed fields and parsing functions instead of direct equivalents.

Invalid coordinate strings and unknown speed units return errors rather than upstream's unchanged values. Empty centers and non-converging Vincenty calculations also return errors instead of `false` and `NaN`. Floating-point results can differ slightly across Go and JavaScript runtimes.
