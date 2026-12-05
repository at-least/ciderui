package xcuitest

import (
	"strings"
	"testing"
)

func TestSelectRuntime(t *testing.T) {
	t.Parallel()

	simctlJSON := []byte(`{
		"runtimes": [
			{
				"identifier": "com.apple.CoreSimulator.SimRuntime.iOS-18-0",
				"version": "18.0",
				"isAvailable": true,
				"supportedDeviceTypes": [
					{"identifier": "com.apple.CoreSimulator.SimDeviceType.iPhone-17"}
				]
			},
			{
				"identifier": "com.apple.CoreSimulator.SimRuntime.iOS-26-0",
				"version": "26.0",
				"isAvailable": true,
				"supportedDeviceTypes": [
					{"identifier": "com.apple.CoreSimulator.SimDeviceType.iPhone-17"}
				]
			},
			{
				"identifier": "com.apple.CoreSimulator.SimRuntime.iOS-27-0",
				"version": "27.0",
				"isAvailable": false,
				"supportedDeviceTypes": [
					{"identifier": "com.apple.CoreSimulator.SimDeviceType.iPhone-17"}
				]
			},
			{
				"identifier": "com.apple.CoreSimulator.SimRuntime.iOS-27-1",
				"version": "27.1",
				"isAvailable": true,
				"supportedDeviceTypes": [
					{"identifier": "com.apple.CoreSimulator.SimDeviceType.iPhone-Duo"}
				]
			}
		]
	}`)

	t.Run("newest available supporting runtime wins", func(t *testing.T) {
		t.Parallel()
		gotID, gotVersion, err := selectRuntime(simctlJSON, simulatorType)
		if err != nil {
			t.Fatalf("selectRuntime error = %v, want nil", err)
		}
		wantID := "com.apple.CoreSimulator.SimRuntime.iOS-26-0"
		wantVersion := "26.0"
		if gotID != wantID {
			t.Errorf("runtimeID = %q, want %q", gotID, wantID)
		}
		if gotVersion != wantVersion {
			t.Errorf("version = %q, want %q", gotVersion, wantVersion)
		}
	})

	t.Run("unsupported device type returns error", func(t *testing.T) {
		t.Parallel()
		_, _, err := selectRuntime(simctlJSON, "com.apple.CoreSimulator.SimDeviceType.iPhone-99")
		if err == nil {
			t.Fatalf("selectRuntime error = nil, want error")
		}
		if !strings.Contains(err.Error(), "no iOS runtime has the device type") {
			t.Errorf("error = %q, want substring %q", err.Error(), "no iOS runtime has the device type")
		}
	})

	t.Run("unavailable only runtime returns error", func(t *testing.T) {
		t.Parallel()
		unavailableJSON := []byte(`{
			"runtimes": [
				{
					"identifier": "com.apple.CoreSimulator.SimRuntime.iOS-26-0",
					"version": "26.0",
					"isAvailable": false,
					"supportedDeviceTypes": [
						{"identifier": "com.apple.CoreSimulator.SimDeviceType.iPhone-17"}
					]
				}
			]
		}`)
		_, _, err := selectRuntime(unavailableJSON, simulatorType)
		if err == nil {
			t.Fatalf("selectRuntime error = nil, want error")
		}
	})

	t.Run("malformed JSON returns error", func(t *testing.T) {
		t.Parallel()
		_, _, err := selectRuntime([]byte(`{not json`), simulatorType)
		if err == nil {
			t.Fatalf("selectRuntime error = nil, want error")
		}
		if !strings.Contains(err.Error(), "simctl list runtimes") {
			t.Errorf("error = %q, want substring %q", err.Error(), "simctl list runtimes")
		}
	})
}

func TestIsDeviceBooted(t *testing.T) {
	t.Parallel()

	simctlJSON := []byte(`{
		"devices": {
			"com.apple.CoreSimulator.SimRuntime.iOS-26-0": [
				{"udid": "UDID-BOOTED", "state": "Booted"},
				{"udid": "UDID-SHUTDOWN", "state": "Shutdown"}
			]
		}
	}`)

	cases := []struct {
		name string
		udid string
		want bool
	}{
		{name: "booted", udid: "UDID-BOOTED", want: true},
		{name: "shutdown", udid: "UDID-SHUTDOWN", want: false},
		{name: "missing", udid: "UDID-MISSING", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := isDeviceBooted(simctlJSON, tc.udid)
			if err != nil {
				t.Fatalf("isDeviceBooted(%q) error = %v, want nil", tc.udid, err)
			}
			if got != tc.want {
				t.Errorf("isDeviceBooted(%q) = %v, want %v", tc.udid, got, tc.want)
			}
		})
	}

	t.Run("malformed JSON returns error", func(t *testing.T) {
		t.Parallel()
		_, err := isDeviceBooted([]byte(`{not json`), "UDID-BOOTED")
		if err == nil {
			t.Fatalf("isDeviceBooted error = nil, want error")
		}
		if !strings.Contains(err.Error(), "simctl list devices") {
			t.Errorf("error = %q, want substring %q", err.Error(), "simctl list devices")
		}
	})
}
