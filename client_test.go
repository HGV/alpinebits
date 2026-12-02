package alpinebits

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestSendServerError(t *testing.T) {
	v := NewVersion("2018-10", nopValidator{})
	a := NewAction[testRQ, testRS](v, "OTA_Test:Test", "action_OTA_Test", nil)
	tests := []struct {
		status int
		body   string
		want   ServerError
	}{
		{200, "ERROR:unknown or missing action", ServerError{200, "unknown or missing action"}},
		{401, "ERROR:invalid credentials", ServerError{401, "invalid credentials"}},
		{500, "ERROR:internal server error", ServerError{500, "internal server error"}},
	}
	for _, tt := range tests {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tt.status)
			io.WriteString(w, tt.body)
		}))
		_, err := NewClient(srv.URL, "user", "secret", v).Send(context.Background(), a, testRQ{})
		srv.Close()
		if se, ok := errors.AsType[*ServerError](err); !ok || *se != tt.want {
			t.Errorf("%d %q: got %v, want %+v", tt.status, tt.body, err, tt.want)
		}
	}
}

func TestHandshakeAnswer(t *testing.T) {
	v := NewVersion("2024-10", nopValidator{})
	rs := func(body string) string {
		return `<OTA_PingRS xmlns="http://www.opentravel.org/OTA/2003/05" Version="1.0">` + body + `</OTA_PingRS>`
	}
	tests := []struct {
		name    string
		body    string
		want    VersionCapabilities
		wantErr string
	}{
		{"negotiated", rs(`<Success/><Warnings><Warning Type="11" Status="ALPINEBITS_HANDSHAKE">` +
			`{"versions":[{"version":"2024-10","actions":[{"action":"action_A","supports":["deltas"]}]}]}` +
			`</Warning></Warnings><EchoData>{}</EchoData>`),
			VersionCapabilities{"2024-10": {"action_A": {"deltas"}}}, ""},
		{"nothing negotiated", rs(`<Success/><Warnings><Warning Type="11" Status="ALPINEBITS_HANDSHAKE">{"versions":[]}</Warning></Warnings><EchoData>{}</EchoData>`),
			VersionCapabilities{}, ""},
		{"rejected", rs(`<Errors><Error Type="13">version not supported</Error></Errors>`),
			nil, "alpinebits: request rejected: version not supported"},
		{"no handshake warning", rs(`<Success/><EchoData>{}</EchoData>`),
			nil, "alpinebits: handshake answer without ALPINEBITS_HANDSHAKE warning"},
		{"other warning", rs(`<Success/><Warnings><Warning Type="11">hello</Warning></Warnings><EchoData>{}</EchoData>`),
			nil, "alpinebits: handshake answer without ALPINEBITS_HANDSHAKE warning"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				io.WriteString(w, tt.body)
			}))
			defer srv.Close()
			got, err := NewClient(srv.URL, "user", "secret", v).Handshake(context.Background(), VersionCapabilities{})
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("got %v, %v; want error %q", got, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
