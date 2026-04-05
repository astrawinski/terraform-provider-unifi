package unifi

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDevicePortOverridesMarshalJSONOmitsEmptyQOSProfile(t *testing.T) {
	payload, err := json.Marshal(DevicePortOverrides{
		PortIDX: 21,
		Name:    "Port 21",
		PoeMode: "auto",
	})
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	if strings.Contains(string(payload), "qos_profile") {
		t.Fatalf("expected empty qos_profile to be omitted, got %s", payload)
	}
}

func TestDevicePortOverridesMarshalJSONKeepsConfiguredQOSProfile(t *testing.T) {
	payload, err := json.Marshal(DevicePortOverrides{
		PortIDX: 21,
		QOSProfile: DeviceQOSProfile{
			QOSProfileMode: "custom",
		},
	})
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	if !strings.Contains(string(payload), "qos_profile") {
		t.Fatalf("expected configured qos_profile to remain, got %s", payload)
	}
}
