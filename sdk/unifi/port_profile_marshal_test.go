package unifi

import (
	"strings"
	"testing"
)

func TestPortProfileMarshalJSONOmitsEmptyQOSProfile(t *testing.T) {
	payload, err := (&PortProfile{
		Name: "test-profile",
	}).MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON returned error: %v", err)
	}

	if strings.Contains(string(payload), "qos_profile") {
		t.Fatalf("expected empty qos_profile to be omitted, got %s", payload)
	}
}

func TestPortProfileMarshalJSONKeepsConfiguredQOSProfile(t *testing.T) {
	payload, err := (&PortProfile{
		Name: "test-profile",
		QOSProfile: PortProfileQOSProfile{
			QOSProfileMode: "custom",
		},
	}).MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON returned error: %v", err)
	}

	if !strings.Contains(string(payload), "qos_profile") {
		t.Fatalf("expected configured qos_profile to remain, got %s", payload)
	}
	if !strings.Contains(string(payload), "\"qos_profile_mode\":\"custom\"") {
		t.Fatalf("expected qos_profile_mode to remain, got %s", payload)
	}
}
