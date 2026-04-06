package network

import (
	"testing"

	"github.com/astrawinski/terraform-provider-unifi/sdk/unifi"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestResourceNetworkPurposeValidation(t *testing.T) {
	t.Parallel()

	validateFunc := ResourceNetwork().Schema["purpose"].ValidateFunc

	testCases := []string{
		"corporate",
		"guest",
		"remote-user-vpn",
		"site-vpn",
		"vpn-client",
		"wan",
		"vlan-only",
	}

	for _, purpose := range testCases {
		_, errors := validateFunc(purpose, "purpose")
		if len(errors) != 0 {
			t.Fatalf("expected purpose %q to validate, got errors: %v", purpose, errors)
		}
	}
}

func TestNetworkDHCPDBootServerUsesCurrentTFTPField(t *testing.T) {
	t.Parallel()

	network := &unifi.Network{
		DHCPDTFTPServer: "10.87.20.12",
	}

	if actual := networkDHCPDBootServer(network); actual != "10.87.20.12" {
		t.Fatalf("expected current tftp field to populate dhcpd boot server, got %q", actual)
	}
}

func TestNetworkDHCPDBootServerPrefersLegacyFieldWhenPresent(t *testing.T) {
	t.Parallel()

	network := &unifi.Network{
		DHCPDBootServer: "10.87.20.12",
		DHCPDTFTPServer: "10.87.20.13",
	}

	if actual := networkDHCPDBootServer(network); actual != "10.87.20.12" {
		t.Fatalf("expected legacy boot field to remain authoritative when populated, got %q", actual)
	}
}

func TestResourceNetworkDefaultNetworkGroupForPurpose(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		config        map[string]interface{}
		expectedGroup string
	}{
		{
			name: "corporate defaults to LAN",
			config: map[string]interface{}{
				"name":    "corp",
				"purpose": "corporate",
			},
			expectedGroup: "LAN",
		},
		{
			name: "remote user vpn leaves group unset",
			config: map[string]interface{}{
				"name":    "openvpn",
				"purpose": "remote-user-vpn",
			},
			expectedGroup: "",
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			data := schema.TestResourceDataRaw(t, ResourceNetwork().Schema, testCase.config)
			network, err := resourceNetworkGetResourceData(data, nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if network.NetworkGroup != testCase.expectedGroup {
				t.Fatalf("expected network group %q, got %q", testCase.expectedGroup, network.NetworkGroup)
			}
		})
	}
}

func TestResourceNetworkDefaultIPv6InterfaceTypeForPurpose(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name                  string
		config                map[string]interface{}
		expectedInterfaceType string
	}{
		{
			name: "corporate defaults to none",
			config: map[string]interface{}{
				"name":    "corp",
				"purpose": "corporate",
			},
			expectedInterfaceType: "none",
		},
		{
			name: "remote user vpn leaves ipv6 interface type unset",
			config: map[string]interface{}{
				"name":    "openvpn",
				"purpose": "remote-user-vpn",
			},
			expectedInterfaceType: "",
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			data := schema.TestResourceDataRaw(t, ResourceNetwork().Schema, testCase.config)
			network, err := resourceNetworkGetResourceData(data, nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if network.IPV6InterfaceType != testCase.expectedInterfaceType {
				t.Fatalf("expected ipv6 interface type %q, got %q", testCase.expectedInterfaceType, network.IPV6InterfaceType)
			}
		})
	}
}
