package unifi

import "encoding/json"

// MarshalJSON keeps empty qos_profile objects out of port-profile updates.
// Newer UniFi controllers can reinterpret an empty qos_profile as a Pro AV
// preset even when the operator wants a normal active port profile.
func (dst PortProfile) MarshalJSON() ([]byte, error) {
	type alias PortProfile

	raw, err := json.Marshal(alias(dst))
	if err != nil {
		return nil, err
	}

	if !isEmptyPortProfileQOSProfile(dst.QOSProfile) {
		return raw, nil
	}

	var data map[string]interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}

	delete(data, "qos_profile")
	return json.Marshal(data)
}

func isEmptyPortProfileQOSProfile(profile PortProfileQOSProfile) bool {
	return profile.QOSProfileMode == "" && len(profile.QOSPolicies) == 0
}
