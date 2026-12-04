package alpinebits

import (
	"encoding/json"
	"encoding/xml"
	"maps"
	"slices"
)

// PingRQ is the OTA_Ping request.
type PingRQ struct {
	XMLName  xml.Name `xml:"http://www.opentravel.org/OTA/2003/05 OTA_PingRQ"`
	Version  string   `xml:"Version,attr"`
	EchoData EchoData `xml:"EchoData"`
}

// EchoData contains capability negotiation JSON.
type EchoData struct {
	Message string `xml:",chardata"`
}

// PingRS is the OTA_Ping response: Errors, or Success with the handshake
// Warning and EchoData.
type PingRS struct {
	XMLName  xml.Name `xml:"http://www.opentravel.org/OTA/2003/05 OTA_PingRS"`
	Version  string   `xml:"Version,attr"`
	Errors   *Errors  `xml:"Errors>Error"`
	Success  Success  `xml:"Success"`
	Warnings Warning  `xml:"Warnings>Warning"`
	EchoData EchoData `xml:"EchoData"`
}

// ActionCapabilities maps handshake action names (e.g.
// "action_OTA_HotelAvailNotif") to capabilities.
type ActionCapabilities map[string][]Capability

// VersionCapabilities maps version names (e.g. "2024-10") to the actions and
// capabilities of each version. It is what a handshake announces and
// negotiates, and its JSON is that of the handshake's EchoData, so it can be
// stored as such.
type VersionCapabilities map[string]ActionCapabilities

func (v VersionCapabilities) MarshalJSON() ([]byte, error) {
	return []byte(encodeCapabilities(v)), nil
}

// UnmarshalJSON leaves v unchanged for JSON null, as encoding/json does for
// maps, so null stays "no handshake" rather than "nothing negotiated".
func (v *VersionCapabilities) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	caps, err := parseCapabilities(string(b))
	if err != nil {
		return err
	}
	*v = caps
	return nil
}

// ClientCapabilities returns what the client announced in EchoData, keyed by
// version, or nil if EchoData is not handshake JSON.
func (r *PingRQ) ClientCapabilities() VersionCapabilities {
	caps, err := parseCapabilities(r.EchoData.Message)
	if err != nil {
		return nil
	}
	return caps
}

// BuildResponse creates a PingRS announcing negotiated, keyed by version.
func (r *PingRQ) BuildResponse(negotiated VersionCapabilities) PingRS {
	return PingRS{
		Version: OTAVersion,
		Warnings: Warning{
			Type:    ErrTypeAdvisory,
			Status:  StatusHandshake,
			Message: encodeCapabilities(negotiated),
		},
		EchoData: r.EchoData,
	}
}

type handshakeJSON struct {
	Versions []handshakeVersionJSON `json:"versions"`
}

type handshakeVersionJSON struct {
	Version string                `json:"version"`
	Actions []handshakeActionJSON `json:"actions"`
}

type handshakeActionJSON struct {
	Action   string   `json:"action"`
	Supports []string `json:"supports,omitempty"`
}

func parseCapabilities(echoJSON string) (VersionCapabilities, error) {
	result := make(VersionCapabilities)
	if echoJSON == "" {
		return result, nil
	}

	var data handshakeJSON
	if err := json.Unmarshal([]byte(echoJSON), &data); err != nil {
		return nil, err
	}
	for _, v := range data.Versions {
		actions := make(ActionCapabilities, len(v.Actions))
		for _, a := range v.Actions {
			caps := make([]Capability, len(a.Supports))
			for i, s := range a.Supports {
				caps[i] = Capability(s)
			}
			actions[a.Action] = caps
		}
		result[v.Version] = actions
	}
	return result, nil
}

// A version without actions is encoded as an empty list (AlpineBits 2024-10
// §3.2).
func encodeCapabilities(caps VersionCapabilities) string {
	data := handshakeJSON{Versions: []handshakeVersionJSON{}}
	for _, version := range slices.Backward(slices.Sorted(maps.Keys(caps))) {
		v := handshakeVersionJSON{Version: version, Actions: []handshakeActionJSON{}}
		for _, action := range slices.Sorted(maps.Keys(caps[version])) {
			a := handshakeActionJSON{Action: action}
			for _, c := range caps[version][action] {
				a.Supports = append(a.Supports, string(c))
			}
			v.Actions = append(v.Actions, a)
		}
		data.Versions = append(data.Versions, v)
	}
	b, _ := json.Marshal(data)
	return string(b)
}

// pingImplicit reports whether a handshake for version leaves out
// action_OTA_Ping, as from 2024-10 on (AlpineBits 2024-10 §3.2). Before, it
// is listed like any other action.
func pingImplicit(version string) bool {
	return version >= "2024-10"
}

// withPing returns caps with action_OTA_Ping added to the versions that list
// it. It does not change caps.
func withPing(caps VersionCapabilities) VersionCapabilities {
	result := make(VersionCapabilities, len(caps))
	for version, actions := range caps {
		if _, ok := actions[handshakeAction.handshakeName]; ok || pingImplicit(version) {
			result[version] = actions
			continue
		}
		result[version] = maps.Clone(actions)
		if result[version] == nil {
			result[version] = make(ActionCapabilities)
		}
		result[version][handshakeAction.handshakeName] = nil
	}
	return result
}

// handshakeAction is shared by all versions, so it has none.
var handshakeAction = Action[PingRQ, PingRS]{
	name:          "OTA_Ping:Handshaking",
	handshakeName: "action_OTA_Ping",
}

// Intersect returns the actions and capabilities both sides support. Actions
// without common capabilities are kept.
func Intersect(server, client ActionCapabilities) ActionCapabilities {
	result := make(ActionCapabilities)
	for action, serverCaps := range server {
		if clientCaps, ok := client[action]; ok {
			result[action] = intersectCaps(serverCaps, clientCaps)
		}
	}
	return result
}

func intersectCaps(a, b []Capability) []Capability {
	set := make(map[Capability]struct{}, len(b))
	for _, cap := range b {
		set[cap] = struct{}{}
	}

	var result []Capability
	for _, cap := range a {
		if _, ok := set[cap]; ok {
			result = append(result, cap)
		}
	}
	return result
}
