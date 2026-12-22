package geolib_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/junglerider/utils/geolib"
)

func closeTo(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tolerance {
		t.Errorf("got %.12g, want %.12g (tolerance %g)", got, want, tolerance)
	}
}

func TestCoordinateParsing(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  bool
	}{
		{"  -12.34e2 ", true}, {".5", true}, {"1_0", false},
		{"NaN", false}, {"Infinity", false}, {"1.2foo", false}, {"", false},
	} {
		if got := geolib.IsDecimal(tt.value); got != tt.want {
			t.Errorf("IsDecimal(%q) = %v", tt.value, got)
		}
	}
	for _, tt := range []struct {
		value string
		want  float64
	}{
		{`51° 31' 10.11" N`, 51.519475},
		{`19° 22' 32" S`, -19.375555555555557},
		{"121°26′31″W", -121.44194444444445},
		{"71°3'W", -71.05},
	} {
		got, err := geolib.SexagesimalToDecimal(tt.value)
		if err != nil {
			t.Fatalf("%q: %v", tt.value, err)
		}
		closeTo(t, got, tt.want, 1e-12)
	}
	for _, tt := range []struct {
		value float64
		want  string
	}{
		{121.135, `121° 08' 06.0"`},
		{-19.37555556, `19° 22' 32.0"`},
		{51.519475, `51° 31' 10.11"`},
		{31.011306, `31° 00' 40.7016"`},
		{90.99999996, `90° 59' 59.9999"`},
	} {
		got, err := geolib.DecimalToSexagesimal(tt.value)
		if err != nil || got != tt.want {
			t.Errorf("DecimalToSexagesimal(%v) = %q, %v; want %q", tt.value, got, err, tt.want)
		}
	}
	for _, input := range []string{
		`{"lat":"51° 31' 10.11\" N","lng":"7.46694444","extra":3}`,
		`{"latitude":51.519475,"longitude":7.46694444}`,
		`[7.46694444,51.519475,20]`,
	} {
		got, err := geolib.ParseJSONPoint([]byte(input))
		if err != nil {
			t.Fatalf("ParseJSONPoint(%s): %v", input, err)
		}
		closeTo(t, got.Latitude, 51.519475, 1e-12)
		closeTo(t, got.Longitude, 7.46694444, 1e-12)
	}
	for _, input := range []string{
		`null`, `[]`, `[1]`, `[null,1]`, `[1,91]`, `{"lat":1}`, `{"lat":1,"lng":"oops"}`,
		`{"lat":null,"latitude":1,"lng":2}`, `{"lat":1,"lng":2} trailing`,
	} {
		if _, err := geolib.ParseJSONPoint([]byte(input)); !errors.Is(err, geolib.ErrInvalidCoordinate) {
			t.Errorf("ParseJSONPoint(%q) error = %v", input, err)
		}
	}
	if _, err := geolib.PointFromGeoJSON([2]float64{181, 0}); !errors.Is(err, geolib.ErrInvalidCoordinate) {
		t.Errorf("invalid GeoJSON: %v", err)
	}
	if _, err := geolib.ParsePoint("NaN", "0"); !errors.Is(err, geolib.ErrInvalidCoordinate) {
		t.Errorf("non-finite coordinate: %v", err)
	}
}

func TestPolygonMeridiansAndPoles(t *testing.T) {
	band := []geolib.Point{
		{Latitude: 35, Longitude: -10}, {Latitude: 35, Longitude: 60},
		{Latitude: 35, Longitude: 150}, {Latitude: 35, Longitude: -170},
		{Latitude: 70, Longitude: -170}, {Latitude: 70, Longitude: 150},
		{Latitude: 70, Longitude: 60}, {Latitude: 70, Longitude: -10},
	}
	cases := []struct {
		point geolib.Point
		want  bool
	}{
		{geolib.Point{Latitude: 51.5074, Longitude: -0.1278}, true},
		{geolib.Point{Latitude: 66, Longitude: -172}, true},
		{geolib.Point{Latitude: 64, Longitude: -150}, false},
		{geolib.Point{Latitude: 38, Longitude: -28}, false},
	}
	for reverse := range 2 {
		vertices := append([]geolib.Point(nil), band...)
		if reverse == 1 {
			for i, j := 0, len(vertices)-1; i < j; i, j = i+1, j-1 {
				vertices[i], vertices[j] = vertices[j], vertices[i]
			}
		}
		for rotation := range len(vertices) {
			rotated := append(append([]geolib.Point(nil), vertices[rotation:]...), vertices[:rotation]...)
			for _, tt := range cases {
				if got := geolib.IsPointInPolygon(tt.point, rotated); got != tt.want {
					t.Errorf("reverse %d rotation %d point %+v = %v; want %v", reverse, rotation, tt.point, got, tt.want)
				}
			}
		}
	}
	pole := []geolib.Point{
		{Latitude: -60, Longitude: -180}, {Latitude: -60, Longitude: 180},
		{Latitude: -90, Longitude: 180}, {Latitude: -90, Longitude: -180},
	}
	if !geolib.IsPointInPolygon(geolib.Point{Latitude: -70}, pole) ||
		geolib.IsPointInPolygon(geolib.Point{Latitude: -50}, pole) {
		t.Error("polygon with edges along antimeridian")
	}
}

func TestShortAndAntimeridianLineIntersections(t *testing.T) {
	meter := 1 / (geolib.EarthRadius * math.Pi / 180)
	point, ok := geolib.GetIntersectionOfLines(
		geolib.Point{Latitude: 50, Longitude: -meter}, geolib.Point{Latitude: 50, Longitude: meter},
		geolib.Point{Latitude: 50 - meter}, geolib.Point{Latitude: 50 + meter},
	)
	if !ok {
		t.Fatal("short lines should intersect")
	}
	closeTo(t, point.Latitude, 50, 1e-10)
	closeTo(t, point.Longitude, 0, 1e-10)
	point, ok = geolib.GetIntersectionOfLines(
		geolib.Point{Latitude: 10, Longitude: 170}, geolib.Point{Latitude: -10, Longitude: -170},
		geolib.Point{Latitude: -10, Longitude: 170}, geolib.Point{Latitude: 10, Longitude: -170},
	)
	if !ok {
		t.Fatal("lines crossing the antimeridian should intersect")
	}
	closeTo(t, point.Latitude, 0, 1e-10)
	closeTo(t, math.Abs(point.Longitude), 180, 1e-10)
}

func TestDistancesAndNavigation(t *testing.T) {
	berlin := geolib.Point{Latitude: 52.518611, Longitude: 13.408056}
	dortmund := geolib.Point{Latitude: 51.519475, Longitude: 7.46694444}
	if got := geolib.GetDistance(berlin, dortmund); got != 421786 {
		t.Errorf("distance = %v", got)
	}
	if got := geolib.GetDistanceWithAccuracy(berlin, dortmund, 100); got != 421800 {
		t.Errorf("rounded distance = %v", got)
	}
	closeTo(t, geolib.GetDistanceWithAccuracy(berlin, dortmund, 0), 421786.463698, 1e-5)
	distance, err := geolib.GetPreciseDistanceWithAccuracy(berlin, dortmund, 0)
	if err != nil {
		t.Fatal(err)
	}
	closeTo(t, distance, 422591.550513, 1e-5)
	if _, err := geolib.GetPreciseDistance(geolib.Point{}, geolib.Point{Longitude: 180}); !errors.Is(err, geolib.ErrNoConvergence) {
		t.Errorf("antipodal Vincenty error = %v", err)
	}
	closeTo(t, geolib.GetDistanceWithAccuracy(geolib.Point{}, geolib.Point{Longitude: 180}, 0), math.Pi*geolib.EarthRadius, 1e-7)
	closeTo(t, geolib.GetGreatCircleBearing(berlin, dortmund), 257.07124414985026, 1e-10)
	closeTo(t, geolib.GetRhumbLineBearing(berlin, dortmund), 254.71489078578082, 1e-10)
	direction, err := geolib.GetCompassDirection(berlin, dortmund)
	if err != nil || direction != "WSW" {
		t.Errorf("compass = %q, %v", direction, err)
	}
	rough, err := geolib.GetRoughCompassDirection(direction)
	if err != nil || rough != "W" {
		t.Errorf("rough compass = %q, %v", rough, err)
	}
	destination := geolib.ComputeDestinationPoint(berlin, 15000, 180)
	closeTo(t, destination.Latitude, 52.383863707382076, 1e-10)
	closeTo(t, destination.Longitude, 13.408056, 1e-10)
	if _, err := geolib.ComputeDestinationPointWithRadius(berlin, 1, 0, 0); err == nil {
		t.Error("zero earth radius should fail")
	}
}

func TestBoundsCenterAndArea(t *testing.T) {
	points := []geolib.Point{
		{Latitude: 52.518611, Longitude: 13.408056},
		{Latitude: 51.519475, Longitude: 7.46694444},
		{Latitude: 51.503333, Longitude: -0.119722},
	}
	bounds, err := geolib.GetBounds(points)
	if err != nil || bounds != (geolib.Bounds{MinLatitude: 51.503333, MaxLatitude: 52.518611, MinLongitude: -0.119722, MaxLongitude: 13.408056}) {
		t.Fatalf("bounds = %+v, %v", bounds, err)
	}
	center, err := geolib.GetCenter(points)
	if err != nil {
		t.Fatal(err)
	}
	closeTo(t, center.Latitude, 51.976790313717025, 1e-10)
	closeTo(t, center.Longitude, 6.870619044021713, 1e-10)
	center, err = geolib.GetCenterOfBounds(points)
	if err != nil || center != (geolib.Point{Latitude: 52.010972, Longitude: 6.644167}) {
		t.Errorf("bounds center = %+v, %v", center, err)
	}
	if _, err := geolib.GetBounds(nil); !errors.Is(err, geolib.ErrEmptyPoints) {
		t.Errorf("empty bounds: %v", err)
	}
	if _, err := geolib.GetCenter(nil); !errors.Is(err, geolib.ErrEmptyPoints) {
		t.Errorf("empty center: %v", err)
	}
	for _, tt := range []struct{ input, want float64 }{{0.0078125, 0.007813}, {-0.0078125, -0.007813}} {
		got, err := geolib.GetCenterOfBounds([]geolib.Point{{Latitude: tt.input}})
		if err != nil || got.Latitude != tt.want {
			t.Errorf("bounds midpoint tie %v = %v, %v; want %v", tt.input, got.Latitude, err, tt.want)
		}
	}
	radiusBounds := geolib.GetBoundsOfDistance(points[0], 1000)
	closeTo(t, radiusBounds[0].Latitude, 52.509627847158804, 1e-10)
	closeTo(t, radiusBounds[1].Longitude, 13.422818692393752, 1e-10)
	square := []geolib.Point{{}, {Longitude: 1}, {Latitude: 1, Longitude: 1}, {Latitude: 1}}
	closeTo(t, geolib.GetAreaOfPolygon(square), 12391399902.071104, 0.001)
}

func TestPolygonsAndLines(t *testing.T) {
	polygon := []geolib.Point{
		{Latitude: 10, Longitude: 175}, {Latitude: 10, Longitude: -175},
		{Latitude: 20, Longitude: -175}, {Latitude: 20, Longitude: 175},
	}
	for _, tt := range []struct {
		point geolib.Point
		want  bool
	}{
		{geolib.Point{Latitude: 15, Longitude: 177}, true},
		{geolib.Point{Latitude: 15, Longitude: -176}, true},
		{geolib.Point{Latitude: 15, Longitude: 0}, false},
	} {
		if got := geolib.IsPointInPolygon(tt.point, polygon); got != tt.want {
			t.Errorf("polygon(%+v) = %v", tt.point, got)
		}
	}
	box := geolib.Bounds{MinLatitude: 10, MaxLatitude: 20, MinLongitude: 175, MaxLongitude: -175}
	if !geolib.IsPointInBoundingBox(geolib.Point{Latitude: 10, Longitude: -175}, box) ||
		geolib.IsPointInBoundingBox(geolib.Point{Latitude: 15}, box) {
		t.Error("cross-antimeridian bounding box")
	}
	point := geolib.Point{Latitude: 51.516, Longitude: 7.456}
	start := geolib.Point{Latitude: 51.512, Longitude: 7.456}
	end := geolib.Point{Latitude: 51.516, Longitude: 7.459}
	closeTo(t, geolib.GetDistanceFromLineWithAccuracy(point, start, end, 0), 188.3184500411105, 1e-6)
	if !geolib.IsPointNearLine(point, start, end, 200) || geolib.IsPointNearLine(point, start, end, 100) {
		t.Error("near line")
	}
	if !geolib.IsPointInLine(start, start, end) || geolib.IsPointWithinRadius(start, start, 0) {
		t.Error("line or strict radius boundary")
	}
	crossing, ok := geolib.GetIntersectionOfLines(
		geolib.Point{Longitude: -1}, geolib.Point{Longitude: 1},
		geolib.Point{Latitude: -1}, geolib.Point{Latitude: 1})
	if !ok {
		t.Fatal("intersection not found")
	}
	closeTo(t, crossing.Latitude, 0, 1e-10)
	closeTo(t, crossing.Longitude, 0, 1e-10)
	if _, ok := geolib.GetIntersectionOfLines(start, start, start, end); ok {
		t.Error("zero-length line has no unique intersection")
	}
}

func TestCollectionsAndCallbacks(t *testing.T) {
	origin := geolib.Point{}
	type place struct {
		id string
		p  geolib.Point
	}
	places := []place{{"far", geolib.Point{Latitude: 2}}, {"first", geolib.Point{Latitude: 1}}, {"tie", geolib.Point{Latitude: -1}}}
	calls := 0
	distance := func(a, b geolib.Point) float64 {
		calls++
		return geolib.GetDistance(a, b)
	}
	ordered, err := geolib.OrderByDistanceBy(origin, places, func(p place) geolib.Point { return p.p }, distance)
	if err != nil || calls != len(places) || ordered[0].id != "first" || ordered[1].id != "tie" || places[0].id != "far" {
		t.Fatalf("ordering = %v, calls %d, err %v", ordered, calls, err)
	}
	nearest, ok, err := geolib.FindNearestBy(origin, places, func(p place) geolib.Point { return p.p }, geolib.GetDistance)
	if err != nil || !ok || nearest.id != "first" {
		t.Errorf("nearest = %v, %v, %v", nearest, ok, err)
	}
	if _, ok := geolib.FindNearest(origin, nil); ok {
		t.Error("nearest on empty slice")
	}
	orderedPoints := geolib.OrderByDistance(origin, []geolib.Point{{Latitude: 2}, {Latitude: 1}})
	if orderedPoints[0].Latitude != 1 {
		t.Errorf("point ordering = %v", orderedPoints)
	}
	if nearest, ok := geolib.FindNearest(origin, orderedPoints); !ok || nearest.Latitude != 1 {
		t.Errorf("nearest point = %v, %v", nearest, ok)
	}
	points := []geolib.Point{{Latitude: 52.518611, Longitude: 13.408056}, {Latitude: 51.519475, Longitude: 7.46694444}, {Latitude: 51.503333, Longitude: -0.119722}}
	if got := geolib.GetPathLength(points); got != 947163 {
		t.Errorf("path = %v", got)
	}
	custom, err := geolib.GetPathLengthWithDistance(points[:2], func(a, b geolib.Point) float64 {
		return a.Latitude - b.Latitude
	})
	if err != nil || custom >= 0 {
		t.Errorf("path callback argument order = %v, %v", custom, err)
	}
	if _, err := geolib.GetPathLengthWithDistance(points, nil); err == nil {
		t.Error("nil callback should fail")
	}
	start := geolib.TimedPoint{Point: points[0], Time: 1000}
	end := geolib.TimedPoint{Point: points[1], Time: 3000}
	closeTo(t, geolib.GetSpeed(start, end), 421786.0/2, 1e-9)
	customSpeed, err := geolib.GetSpeedWithDistance(start, end, func(_, _ geolib.Point) float64 { return 100 })
	if err != nil || customSpeed != 50 {
		t.Errorf("custom speed = %v, %v", customSpeed, err)
	}
	end.Time = start.Time
	if !math.IsInf(geolib.GetSpeed(start, end), 1) {
		t.Error("equal timestamp with nonzero distance should be positive infinity")
	}
}

func TestConversionsAndWKT(t *testing.T) {
	if got, err := geolib.ConvertDistance(1609.344, "mi"); err != nil || got != 1 {
		t.Errorf("distance conversion = %v, %v", got, err)
	}

	if got, err := geolib.ConvertArea(1000, "sqft"); err != nil || got != 10763.911 {
		t.Errorf("area conversion = %v, %v", got, err)
	}
	if got, err := geolib.ConvertSpeed(29.86777777777778, "kmh"); err != nil || got != 107.524 {
		t.Errorf("speed conversion = %v, %v", got, err)
	}
	if _, err := geolib.ConvertSpeed(1, "invalid"); !errors.Is(err, geolib.ErrInvalidUnit) {
		t.Errorf("invalid unit = %v", err)
	}
	got, err := geolib.WKTToPolygon("POLYGON Z ((30 10 5,40 40 6,30 10 5), (1 1,2 2,1 1))")
	want := []geolib.Point{{Latitude: 10, Longitude: 30}, {Latitude: 40, Longitude: 40}, {Latitude: 10, Longitude: 30}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("WKT = %v, %v", got, err)
	}
	for _, input := range []string{"MULTIPOLYGON (((3 2)))", "POLYGON((1))", "POLYGON((a 1))", "POLYGON((0 91))"} {
		if _, err := geolib.WKTToPolygon(input); !errors.Is(err, geolib.ErrInvalidWKT) {
			t.Errorf("WKT(%q) error = %v", input, err)
		}
	}
}

func TestParsedRouteIntegration(t *testing.T) {
	start, err := geolib.ParseJSONPoint([]byte(`{"lat":"51° 31' N","lng":"7° 28' E"}`))
	if err != nil {
		t.Fatal(err)
	}
	destination := geolib.ComputeDestinationPoint(start, 15000, 90)
	distance := geolib.GetDistanceWithAccuracy(start, destination, 0)
	closeTo(t, distance, 15000, 1e-6)
	kilometers, err := geolib.ConvertDistance(distance, "km")
	if err != nil {
		t.Fatal(err)
	}
	closeTo(t, kilometers, 15, 1e-9)
	bounds := geolib.GetBoundsOfDistance(start, 16000)
	box := geolib.Bounds{
		MinLatitude: bounds[0].Latitude, MinLongitude: bounds[0].Longitude,
		MaxLatitude: bounds[1].Latitude, MaxLongitude: bounds[1].Longitude,
	}
	if !geolib.IsPointInBoundingBox(destination, box) || !geolib.IsPointWithinRadius(destination, start, 16000) {
		t.Error("destination should be within the radius and its bounding box")
	}
}
