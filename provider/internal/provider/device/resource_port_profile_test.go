package device

import (
	"testing"

	"github.com/astrawinski/terraform-provider-unifi/sdk/unifi"
)

func TestNormalizedPortProfileForwardKeepsNativeAccessProfilesStable(t *testing.T) {
	resp := &unifi.PortProfile{
		Forward:         "customize",
		NATiveNetworkID: "network-id",
	}

	got := normalizedPortProfileForward(resp)
	if got != "native" {
		t.Fatalf("expected native forward normalization, got %q", got)
	}
}

func TestNormalizedPortProfileForwardPreservesNonAccessProfiles(t *testing.T) {
	resp := &unifi.PortProfile{
		Forward: "all",
	}

	got := normalizedPortProfileForward(resp)
	if got != "all" {
		t.Fatalf("expected non-access forward to remain unchanged, got %q", got)
	}
}

func TestNormalizedPortProfileForwardPreservesSelectiveCustomizeProfiles(t *testing.T) {
	resp := &unifi.PortProfile{
		Forward:            "customize",
		NATiveNetworkID:    "network-id",
		ExcludedNetworkIDs: []string{"other-network"},
	}

	got := normalizedPortProfileForward(resp)
	if got != "customize" {
		t.Fatalf("expected selective customize forward to remain customize, got %q", got)
	}
}
