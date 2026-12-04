package alpinebits

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"testing"
)

func ping(json string) string {
	return `<OTA_PingRQ xmlns="http://www.opentravel.org/OTA/2003/05" Version="8.000"><EchoData>` +
		json + `</EchoData></OTA_PingRQ>`
}

func negotiatedJSON(t *testing.T, body string) string {
	t.Helper()
	var rs PingRS
	if err := xml.Unmarshal([]byte(body), &rs); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
	return rs.Warnings.Message
}

func handshakeRouter(t *testing.T) (*Router, *[]Capability) {
	t.Helper()
	v18 := NewVersion("2018-10", nopValidator{})
	v24 := NewVersion("2024-10", nopValidator{})
	got := new([]Capability)
	h := func(_ context.Context, r Request[testRQ]) (testRS, error) {
		*got = r.Capabilities
		return testRS{Response: OK()}, nil
	}
	r := NewRouter(WithClientStore(NewInMemoryClientStore())).
		Handle(NewAction[testRQ, testRS](v18, "OTA_A:A", "action_A", nil), h, WithCapabilities("rooms", "deltas")).
		Handle(NewAction[testRQ, testRS](v18, "OTA_B:B", "action_B", nil), h).
		Handle(NewAction[testRQ, testRS](v24, "OTA_A:A", "action_A", nil), h, WithCapabilities("rooms", "deltas"))
	return r, got
}

func TestHandshakeIntersectsAllVersions(t *testing.T) {
	r, _ := handshakeRouter(t)
	client := `{"versions":[
		{"version":"2099-10","actions":[{"action":"action_A"}]},
		{"version":"2024-10","actions":[{"action":"action_OTA_Ping"},{"action":"action_A","supports":["deltas","other"]}]},
		{"version":"2018-10","actions":[{"action":"action_OTA_Ping"},{"action":"action_A"}]}]}`
	code, body := post(t, r, "2024-10", "c1", "OTA_Ping:Handshaking", ping(client))
	if code != http.StatusOK {
		t.Fatalf("status %d: %s", code, body)
	}
	want := `{"versions":[` +
		`{"version":"2024-10","actions":[{"action":"action_A","supports":["deltas"]}]},` +
		`{"version":"2018-10","actions":[{"action":"action_A"},{"action":"action_OTA_Ping"}]}]}`
	if got := negotiatedJSON(t, body); got != want {
		t.Errorf("negotiated\n got %s\nwant %s", got, want)
	}
	// Like every response, whatever Version the OTA_PingRQ had.
	var rs PingRS
	if err := xml.Unmarshal([]byte(body), &rs); err != nil || rs.Version != OTAVersion {
		t.Errorf("Version %q, %v; want %q", rs.Version, err, OTAVersion)
	}
}

func TestHandshakeNegotiationIsEnforced(t *testing.T) {
	r, _ := handshakeRouter(t)
	client := `{"versions":[{"version":"2024-10","actions":[{"action":"action_A","supports":["deltas"]}]}]}`
	if code, body := post(t, r, "2024-10", "c1", "OTA_Ping:Handshaking", ping(client)); code != http.StatusOK {
		t.Fatalf("handshake: %d %s", code, body)
	}

	tests := []struct {
		name, version, action string
		wantStatus            int
	}{
		{"negotiated action", "2024-10", "OTA_A:A", http.StatusOK},
		{"version the client did not announce", "2018-10", "OTA_A:A", http.StatusBadRequest},
		{"repeated handshake", "2018-10", "OTA_Ping:Handshaking", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := `<TestRQ/>`
			if tt.action == "OTA_Ping:Handshaking" {
				doc = ping(client)
			}
			code, body := post(t, r, tt.version, "c1", tt.action, doc)
			if code != tt.wantStatus || code != http.StatusOK && body != "ERROR:action not negotiated" {
				t.Errorf("got %d %s, want %d", code, body, tt.wantStatus)
			}
		})
	}
}

func TestIntersectKeepsActionsWithoutCommonCapabilities(t *testing.T) {
	server := ActionCapabilities{"action_A": {"rooms", "deltas"}, "action_B": nil}
	client := ActionCapabilities{"action_A": nil, "action_C": nil}
	want := ActionCapabilities{"action_A": nil}
	if got := Intersect(server, client); !reflect.DeepEqual(got, want) {
		t.Errorf("Intersect = %v, want %v", got, want)
	}
}

func TestClientCapabilitiesDecodesXMLText(t *testing.T) {
	want := VersionCapabilities{"2018-10": {"action_A": {"rooms"}}}
	for _, echo := range []string{
		`{&quot;versions&quot;:[{&quot;version&quot;:&quot;2018-10&quot;,&quot;actions&quot;:[{&quot;action&quot;:&quot;action_A&quot;,&quot;supports&quot;:[&quot;rooms&quot;]}]}]}`,
		`<![CDATA[{"versions":[{"version":"2018-10","actions":[{"action":"action_A","supports":["rooms"]}]}]}]]>`,
	} {
		var rq PingRQ
		if err := xml.Unmarshal([]byte(ping(echo)), &rq); err != nil {
			t.Fatal(err)
		}
		if got := rq.ClientCapabilities(); !reflect.DeepEqual(got, want) {
			t.Errorf("ClientCapabilities(%s) = %v, want %v", echo, got, want)
		}
	}
}

func TestHandshakeWithUnknownVersionHeader(t *testing.T) {
	r, _ := handshakeRouter(t)
	client := `{"versions":[{"version":"2018-10","actions":[{"action":"action_OTA_Ping"},{"action":"action_A"}]}]}`
	want := `{"versions":[{"version":"2018-10","actions":[{"action":"action_A"},{"action":"action_OTA_Ping"}]}]}`
	for _, header := range []string{"2099-10", ""} {
		code, body := post(t, r, header, "c1", "OTA_Ping:Handshaking", ping(client))
		if code != http.StatusOK {
			t.Fatalf("header %q: status %d: %s", header, code, body)
		}
		if got := negotiatedJSON(t, body); got != want {
			t.Errorf("header %q: negotiated %s, want %s", header, got, want)
		}
	}
}

func TestNegotiationIsPerClient(t *testing.T) {
	r, got := handshakeRouter(t)
	client := `{"versions":[{"version":"2024-10","actions":[{"action":"action_A","supports":["deltas"]}]}]}`
	post(t, r, "2024-10", "c1", "OTA_Ping:Handshaking", ping(client))

	post(t, r, "2024-10", "c2", "OTA_A:A", `<TestRQ/>`)
	if want := []Capability{"rooms", "deltas"}; !reflect.DeepEqual(*got, want) {
		t.Errorf("client without handshake: caps %v, want %v", *got, want)
	}
	post(t, r, "2024-10", "c1", "OTA_A:A", `<TestRQ/>`)
	if want := []Capability{"deltas"}; !reflect.DeepEqual(*got, want) {
		t.Errorf("client after handshake: caps %v, want %v", *got, want)
	}
}

type failingStore struct{}

func (failingStore) Load(context.Context, string) (VersionCapabilities, bool, error) {
	return nil, false, errors.New("database down")
}

func (failingStore) Limit(context.Context, string) (VersionCapabilities, bool, error) {
	return nil, false, errors.New("database down")
}

func (failingStore) Save(context.Context, string, VersionCapabilities) error {
	return errors.New("database down")
}

func TestClientStoreErrors(t *testing.T) {
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.DiscardHandler))

	v := NewVersion("2018-10", nopValidator{})
	r := NewRouter(WithClientStore(failingStore{})).
		Handle(NewAction[testRQ, testRS](v, "OTA_A:A", "action_A", nil), testHandler)

	client := `{"versions":[{"version":"2018-10","actions":[{"action":"action_A"}]}]}`
	for _, tt := range []struct{ action, doc string }{
		{"OTA_Ping:Handshaking", ping(client)},
		{"OTA_A:A", `<TestRQ/>`},
	} {
		if code, body := post(t, r, "2018-10", "c1", tt.action, tt.doc); code != http.StatusInternalServerError {
			t.Errorf("%s: got %d %s, want 500", tt.action, code, body)
		}
	}
}

func TestVersionCapabilitiesJSON(t *testing.T) {
	caps := VersionCapabilities{
		"2020-10": {"action_OTA_Ping": nil, "action_OTA_HotelInvCountNotif": {"OTA_HotelInvCountNotif_accept_rooms"}},
		"2018-10": {},
	}
	b, err := json.Marshal(caps)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"versions":[{"version":"2020-10","actions":[{"action":"action_OTA_HotelInvCountNotif","supports":["OTA_HotelInvCountNotif_accept_rooms"]},{"action":"action_OTA_Ping"}]},{"version":"2018-10","actions":[]}]}`
	if string(b) != want {
		t.Errorf("Marshal = %s, want %s", b, want)
	}

	var got VersionCapabilities
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	caps["2020-10"]["action_OTA_Ping"] = []Capability{} // decoded as empty
	if !reflect.DeepEqual(got, caps) {
		t.Errorf("Unmarshal = %v, want %v", got, caps)
	}
}

// Stored handshakes may omit the actions of a version.
func TestVersionCapabilitiesUnmarshalWithoutActions(t *testing.T) {
	var got VersionCapabilities
	if err := json.Unmarshal([]byte(`{"versions":[{"version":"2018-10"}]}`), &got); err != nil {
		t.Fatal(err)
	}
	if want := (VersionCapabilities{"2018-10": {}}); !reflect.DeepEqual(got, want) {
		t.Errorf("Unmarshal = %v, want %v", got, want)
	}
}

// A null field is no handshake, not an empty one.
func TestVersionCapabilitiesUnmarshalNull(t *testing.T) {
	var got struct{ Caps VersionCapabilities }
	if err := json.Unmarshal([]byte(`{"Caps":null}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.Caps != nil {
		t.Errorf("Unmarshal = %#v, want nil", got.Caps)
	}
}

func TestWithPing(t *testing.T) {
	caps := VersionCapabilities{
		"2018-10": {"action_OTA_HotelAvailNotif": {"OTA_HotelAvailNotif_accept_rooms"}},
		"2020-10": nil,
		"2022-10": {"action_OTA_Ping": nil},
		"2024-10": {"action_OTA_HotelInvCountNotif": nil},
	}
	want := VersionCapabilities{
		"2018-10": {"action_OTA_Ping": nil, "action_OTA_HotelAvailNotif": {"OTA_HotelAvailNotif_accept_rooms"}},
		"2020-10": {"action_OTA_Ping": nil},
		"2022-10": {"action_OTA_Ping": nil},
		"2024-10": {"action_OTA_HotelInvCountNotif": nil},
	}
	if got := withPing(caps); !reflect.DeepEqual(got, want) {
		t.Errorf("withPing = %v, want %v", got, want)
	}
	if _, ok := caps["2018-10"]["action_OTA_Ping"]; ok {
		t.Error("withPing changed its argument")
	}
}

// limitedStore limits every client to limit, as an override set by the
// server's operator would.
type limitedStore struct {
	*InMemoryClientStore
	limit VersionCapabilities
}

func (s limitedStore) Limit(context.Context, string) (VersionCapabilities, bool, error) {
	return s.limit, true, nil
}

func TestHandshakeWithinLimit(t *testing.T) {
	v18 := NewVersion("2018-10", nopValidator{})
	v20 := NewVersion("2020-10", nopValidator{})
	v24 := NewVersion("2024-10", nopValidator{})
	store := limitedStore{NewInMemoryClientStore(), VersionCapabilities{
		"2024-10": {"action_A": {"rooms"}},
		"2018-10": {"action_A": nil}, // no action_OTA_Ping: the handshake keeps it
	}}
	r := NewRouter(WithClientStore(store)).
		Handle(NewAction[testRQ, testRS](v18, "OTA_A:A", "action_A", nil), testHandler, WithCapabilities("rooms", "deltas")).
		Handle(NewAction[testRQ, testRS](v20, "OTA_A:A", "action_A", nil), testHandler, WithCapabilities("rooms", "deltas")).
		Handle(NewAction[testRQ, testRS](v24, "OTA_A:A", "action_A", nil), testHandler, WithCapabilities("rooms", "deltas")).
		Handle(NewAction[testRQ, testRS](v24, "OTA_B:B", "action_B", nil), testHandler)
	client := `{"versions":[
		{"version":"2024-10","actions":[{"action":"action_A","supports":["rooms","deltas"]},{"action":"action_B"}]},
		{"version":"2020-10","actions":[{"action":"action_OTA_Ping"},{"action":"action_A"}]},
		{"version":"2018-10","actions":[{"action":"action_OTA_Ping"},{"action":"action_A","supports":["rooms","deltas"]}]}]}`
	code, body := post(t, r, "2024-10", "c1", "OTA_Ping:Handshaking", ping(client))
	if code != http.StatusOK {
		t.Fatalf("status %d: %s", code, body)
	}

	// 2024-10 without action_B and deltas, 2020-10 not at all, 2018-10
	// without capabilities.
	want := `{"versions":[` +
		`{"version":"2024-10","actions":[{"action":"action_A","supports":["rooms"]}]},` +
		`{"version":"2018-10","actions":[{"action":"action_A"},{"action":"action_OTA_Ping"}]}]}`
	if got := negotiatedJSON(t, body); got != want {
		t.Errorf("negotiated\n got %s\nwant %s", got, want)
	}
	saved, _, err := store.Load(context.Background(), "c1")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(saved); string(b) != want {
		t.Errorf("saved\n got %s\nwant %s", b, want)
	}
}
