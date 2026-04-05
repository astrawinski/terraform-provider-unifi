package unifi

import "encoding/json"

// MarshalJSON keeps empty qos_profile objects out of port-override updates.
// Newer UniFi controllers reject qos config on ports that do not support it.
func (dst DevicePortOverrides) MarshalJSON() ([]byte, error) {
	type alias DevicePortOverrides

	raw, err := json.Marshal(alias(dst))
	if err != nil {
		return nil, err
	}

	if !isEmptyDeviceQOSProfile(dst.QOSProfile) {
		return raw, nil
	}

	var data map[string]interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}

	delete(data, "qos_profile")
	return json.Marshal(data)
}

func isEmptyDeviceQOSProfile(profile DeviceQOSProfile) bool {
	return profile.QOSProfileMode == "" && len(profile.QOSPolicies) == 0
}
