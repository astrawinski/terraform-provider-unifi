package unifi_test

import (
	"encoding/json"
	"testing"

	"github.com/astrawinski/terraform-provider-unifi/sdk/unifi"
	"github.com/tj/assert"
)

func TestSettingRsyslogdMarshalJSON(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		expectedJSON string
		setting      unifi.SettingRsyslogd
	}{
		"controller local": {
			expectedJSON: `{
				"_id":"644aaf2615375b0ad29eb9d8",
				"site_id":"644aaf1515375b0ad29eb9c8",
				"key":"rsyslogd",
				"enabled":true,
				"this_controller":true,
				"this_controller_encrypted_only":true,
				"log_all_contents":true
			}`,
			setting: unifi.SettingRsyslogd{
				ID:                          "644aaf2615375b0ad29eb9d8",
				SiteID:                      "644aaf1515375b0ad29eb9c8",
				Enabled:                     true,
				ThisController:              true,
				ThisControllerEncryptedOnly: true,
				LogAllContents:              true,
			},
		},
		"remote target": {
			expectedJSON: `{
				"key":"rsyslogd",
				"enabled":true,
				"contents":["device","client"],
				"ip":"192.168.1.100",
				"port":514
			}`,
			setting: unifi.SettingRsyslogd{
				Enabled:  true,
				Contents: []string{"device", "client"},
				IP:       "192.168.1.100",
				Port:     514,
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := json.Marshal(tc.setting)
			if err != nil {
				t.Fatal(err)
			}
			assert.JSONEq(t, tc.expectedJSON, string(actual))
		})
	}
}
