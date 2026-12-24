package relay

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestRelayRoutesOnlyAnAuthenticatedDesktop(t *testing.T) {
	for _, mode := range []string{"current", "previous", "both"} {
		t.Run(mode, func(t *testing.T) { routeMobileRequest(t, mode) })
	}
}

func routeMobileRequest(t *testing.T, mode string) {
	broker := NewRelay()
	server := httptest.NewTLSServer(broker)
	t.Cleanup(server.Close)
	t.Cleanup(broker.Close)
	key := strings.Repeat("a", 64)
	credential := strings.Repeat("b", 64)
	path := desktopPath + keyID(key) + "/mobile/publish-tasks"
	send := func(path, auth string) int {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, server.URL+path, strings.NewReader(`{"title":"Field notes"}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", auth)
		if mode != "previous" {
			req.Header.Set("X-KinLink-Desktop-Id", "one desktop")
		}
		if mode != "current" {
			req.Header.Set("X-Kinpage-Desktop-Id", "one desktop")
		}
		req.Header.Set("Idempotency-Key", "one operation")
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if got := send(path, "Bearer "+credential); got != http.StatusServiceUnavailable {
		t.Fatalf("offline status %d", got)
	}
	dialer := websocket.Dialer{TLSClientConfig: server.Client().Transport.(*http.Transport).TLSClientConfig}
	headers := http.Header{"Authorization": {"Bearer " + key}}
	url := strings.Replace(server.URL, "https:", "wss:", 1) + connectPath
	socket, _, err := dialer.Dial(url, headers)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = socket.Close() })
	for deadline := time.Now().Add(5 * time.Second); ; {
		broker.mu.Lock()
		connected := broker.desktops[keyID(key)] != nil
		broker.mu.Unlock()
		if connected {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("desktop did not register with the relay")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := send(path, "Basic anything"); got != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status %d", got)
	}
	for _, other := range []string{"X-Kinpage-Desktop-Id", "X-KinLink-Desktop-Id"} {
		req, err := http.NewRequest(http.MethodGet, server.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+credential)
		req.Header.Set("X-KinLink-Desktop-Id", "one desktop")
		req.Header.Add(other, "another desktop")
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusPreconditionFailed {
			t.Fatalf("ambiguous target returned %d", res.StatusCode)
		}
	}
	if got := send(desktopPath+keyID(key)+"/v0/close", "Bearer "+credential); got != http.StatusNotFound {
		t.Fatalf("internal path status %d", got)
	}
	observed := make(chan request, 1)
	go func() {
		var req request
		if socket.ReadJSON(&req) == nil {
			observed <- req
			_ = socket.WriteJSON(response{ID: req.ID, Status: http.StatusAccepted, Body: []byte(`{"taskId":"test"}`)})
		}
	}()
	if got := send(path, "Bearer "+credential); got != http.StatusAccepted {
		t.Fatalf("publish status %d", got)
	}
	select {
	case req := <-observed:
		if req.Credential != credential || req.Method != http.MethodPost || req.Path != "mobile/publish-tasks" || req.DesktopID != "one desktop" || req.OperationID != "one operation" || !strings.Contains(string(req.Body), "Field notes") {
			t.Fatal("relay changed the mobile request")
		}
	case <-time.After(time.Second):
		t.Fatal("desktop did not receive the request")
	}
}

func TestRejectCoalescedDesktopIDs(t *testing.T) {
	for _, name := range []string{"X-KinLink-Desktop-Id", "X-Kinpage-Desktop-Id"} {
		h := make(http.Header)
		h.Set(name, "first, second")
		if _, ok := targetDesktop(h); ok {
			t.Fatal("accepted conflicting desktop identifiers in a single header")
		}
	}
}

func TestMobileArticlesRoute(t *testing.T) {
	broker := NewRelay()
	defer broker.Close()
	path := desktopPath + strings.Repeat("a", 64) + "/mobile/articles"
	for _, tc := range []struct {
		method, suffix string
		want           int
	}{
		{http.MethodGet, "", http.StatusUnauthorized},
		{http.MethodPost, "", http.StatusNotFound},
		{http.MethodGet, "/extra", http.StatusNotFound},
		{http.MethodGet, "?limit=1", http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		broker.ServeHTTP(rec, httptest.NewRequest(tc.method, path+tc.suffix, nil))
		if rec.Code != tc.want || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s %s: got %d, want %d with no-store", tc.method, tc.suffix, rec.Code, tc.want)
		}
	}
}
