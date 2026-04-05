package unifi

import "encoding/json"

// MarshalJSON keeps controller-local rsyslogd updates free of empty optional
// fields. Newer UniFi controllers reject the expanded empty payload shape even
// though they accept the minimal object returned by the read path.
func (dst SettingRsyslogd) MarshalJSON() ([]byte, error) {
	data := map[string]interface{}{
		"key":     SettingRsyslogdKey,
		"enabled": dst.Enabled,
	}

	if dst.ID != "" {
		data["_id"] = dst.ID
	}
	if dst.SiteID != "" {
		data["site_id"] = dst.SiteID
	}
	if len(dst.Contents) > 0 {
		data["contents"] = dst.Contents
	}
	if dst.Debug {
		data["debug"] = dst.Debug
	}
	if dst.IP != "" {
		data["ip"] = dst.IP
	}
	if dst.LogAllContents {
		data["log_all_contents"] = dst.LogAllContents
	}
	if dst.NetconsoleEnabled {
		data["netconsole_enabled"] = dst.NetconsoleEnabled
	}
	if dst.NetconsoleHost != "" {
		data["netconsole_host"] = dst.NetconsoleHost
	}
	if dst.NetconsolePort != 0 {
		data["netconsole_port"] = dst.NetconsolePort
	}
	if dst.Port != 0 {
		data["port"] = dst.Port
	}
	if dst.ThisController {
		data["this_controller"] = dst.ThisController
	}
	if dst.ThisControllerEncryptedOnly {
		data["this_controller_encrypted_only"] = dst.ThisControllerEncryptedOnly
	}

	return json.Marshal(data)
}
