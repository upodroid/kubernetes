/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package netexec

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func dial(host, port, tries string) *httptest.ResponseRecorder {
	query := url.Values{"host": {host}, "port": {port}, "request": {"hostname"}, "tries": {tries}}
	w := httptest.NewRecorder()
	dialHandler(w, httptest.NewRequest(http.MethodGet, "/dial?"+query.Encode(), nil))
	return w
}

func TestDialHandlerSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("backend"))
	}))
	defer server.Close()
	host, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	if got, want := dial(host, port, "2").Body.String(), `{"responses":["backend","backend"]}`; got != want {
		t.Errorf("got body %q, want %q", got, want)
	}
}

func TestDialHandlerHidesErrorDetails(t *testing.T) {
	// Close the listener right away, so that dialing it is refused.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	w := dial(host, port, "2")
	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
	}
	var got map[string][]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", w.Body.String(), err)
	}
	const msg = "request failed, see the server logs for details"
	if want := map[string][]string{"errors": {msg, msg}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDialHandlerHidesResolveErrorDetails(t *testing.T) {
	w := dial("127.0.0.1", "not-a-port", "1")
	if w.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", w.Code, http.StatusBadRequest)
	}
	if got, want := strings.TrimSpace(w.Body.String()), "host and/or port param are invalid."; got != want {
		t.Errorf("got body %q, want %q", got, want)
	}
}
