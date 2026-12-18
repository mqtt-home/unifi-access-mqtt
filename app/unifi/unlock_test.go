package unifi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// unlockServer answers the device route with deviceStatus and the location
// route with 200, and records the paths it was asked for.
func unlockServer(t *testing.T, deviceStatus int) (*Client, *[]string) {
	t.Helper()
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/proxy/access/api/v2/device/hub-1/unlock":
			w.WriteHeader(deviceStatus)
			_, _ = w.Write([]byte(`{"code":404,"msg":"The API was not found."}`))
		case "/proxy/access/api/v2/location/door-1/unlock":
			_, _ = w.Write([]byte(`{"code":200}`))
		default:
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	t.Cleanup(srv.Close)
	return NewClient(srv.URL, "user", "pass", false), &paths
}

func TestUnlockDoorUsesDeviceRoute(t *testing.T) {
	c, paths := unlockServer(t, http.StatusOK)
	if err := c.UnlockDoor("hub-1", "door-1"); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if len(*paths) != 1 || (*paths)[0] != "PUT /proxy/access/api/v2/device/hub-1/unlock" {
		t.Errorf("requests: %v", *paths)
	}
}

func TestUnlockDoorFallsBackToLocationOn404(t *testing.T) {
	c, paths := unlockServer(t, http.StatusNotFound)
	if err := c.UnlockDoor("hub-1", "door-1"); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	want := []string{
		"PUT /proxy/access/api/v2/device/hub-1/unlock",
		"PUT /proxy/access/api/v2/location/door-1/unlock",
	}
	if len(*paths) != 2 || (*paths)[0] != want[0] || (*paths)[1] != want[1] {
		t.Errorf("requests: got %v want %v", *paths, want)
	}
}

func TestUnlockDoorKeepsOtherErrors(t *testing.T) {
	// A 404 without a known location, and any non-404 failure, are reported.
	c, paths := unlockServer(t, http.StatusNotFound)
	if err := c.UnlockDoor("hub-1", ""); !isNotFound(err) {
		t.Errorf("404 without location: got %v", err)
	}
	if len(*paths) != 1 {
		t.Errorf("no fallback expected: %v", *paths)
	}

	c, paths = unlockServer(t, http.StatusInternalServerError)
	if err := c.UnlockDoor("hub-1", "door-1"); err == nil || isNotFound(err) {
		t.Errorf("500: got %v", err)
	}
	if len(*paths) != 1 {
		t.Errorf("no fallback on 500: %v", *paths)
	}
}
