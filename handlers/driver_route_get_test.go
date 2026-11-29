package handlers_test

import (
	"net/http"
	"testing"

	"github.com/Pavelbotsu/sameway_backend/testutil"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── GET /v1/driver/route (restore the live route after an app restart) ──────

type myRouteResp struct {
	Route *struct {
		RouteWKT       string  `json:"route_wkt"`
		DistanceKm     float64 `json:"distance_km"`
		DestinationLat float64 `json:"destination_lat"`
		DestinationLng float64 `json:"destination_lng"`
		CorridorKm     float64 `json:"corridor_km"`
		Seats          int     `json:"seats"`
		SeatsTaken     int     `json:"seats_taken"`
		Status         string  `json:"status"`
	} `json:"route"`
}

func getMyRoute(t *testing.T, r *gin.Engine, tok string) myRouteResp {
	t.Helper()
	w := testutil.GetJSON(t, r, "/v1/driver/route", tok)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp myRouteResp
	testutil.DecodeJSON(t, w, &resp)
	return resp
}

func TestGetMyRoute_NoneUntilSetAndAfterDelete(t *testing.T) {
	pool, r := setupHandlers(t)
	_, driverTok := testutil.CreateUser(t, pool, "driver", "d1")
	testutil.SwapRouter(t, &testutil.MockOSRM{})

	assert.Nil(t, getMyRoute(t, r, driverTok).Route, "no route yet")

	w := testutil.PostJSON(t, r, "/driver/route", driverTok, map[string]any{
		"origin_lat": 50.0, "origin_lng": 20.0,
		"destination_lat": 50.0, "destination_lng": 20.1,
		"corridor_km": 1.5, "seats": 2,
	})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	got := getMyRoute(t, r, driverTok).Route
	require.NotNil(t, got, "route after SetRoute")
	assert.Contains(t, got.RouteWKT, "LINESTRING")
	assert.InDelta(t, 7.2, got.DistanceKm, 0.5, "straight line 50.0,20.0 → 50.0,20.1")
	assert.InDelta(t, 50.0, got.DestinationLat, 1e-6)
	assert.InDelta(t, 20.1, got.DestinationLng, 1e-6)
	assert.InDelta(t, 1.5, got.CorridorKm, 1e-9)
	assert.Equal(t, 2, got.Seats)
	assert.Equal(t, 0, got.SeatsTaken)
	assert.Equal(t, "looking", got.Status)

	w = testutil.DeleteJSON(t, r, "/driver/route", driverTok)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Nil(t, getMyRoute(t, r, driverTok).Route, "no route after DeleteRoute")
}

func TestGetMyRoute_DoneRouteIsNone(t *testing.T) {
	pool, r := setupHandlers(t)
	driverID, driverTok := testutil.CreateUser(t, pool, "driver", "d1")
	testutil.CreateActiveDriver(t, pool, driverID,
		testutil.LatLng{Lat: 50.0, Lng: 20.0}, testutil.LatLng{Lat: 50.0, Lng: 20.1},
		testutil.LineStringWKT([2]float64{20.0, 50.0}, [2]float64{20.1, 50.0}))
	require.NotNil(t, getMyRoute(t, r, driverTok).Route)

	_, err := pool.Exec(t.Context(),
		`UPDATE active_drivers SET status = 'done' WHERE driver_id = $1`, driverID)
	require.NoError(t, err)
	assert.Nil(t, getMyRoute(t, r, driverTok).Route)
}

func TestGetMyRoute_PassengerForbidden(t *testing.T) {
	pool, r := setupHandlers(t)
	_, passengerTok := testutil.CreateUser(t, pool, "passenger", "p1")
	w := testutil.GetJSON(t, r, "/v1/driver/route", passengerTok)
	assert.Equal(t, http.StatusForbidden, w.Code)
}
