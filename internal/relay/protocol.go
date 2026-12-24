package relay

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	connectPath  = "/remote/v1/connect"
	desktopPath  = "/remote/v1/desktops/"
	maxBody      = 1 << 20
	maxPairBody  = 2 << 10
	maxFrame     = maxBody * 2
	maxPending   = 8
	requestLimit = 10 * time.Second
	pingEvery    = 20 * time.Second
	readLimit    = 65 * time.Second
	writeLimit   = 5 * time.Second
)

var (
	keyPattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	taskPattern = regexp.MustCompile(`(?i)^mobile/publish-tasks/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

type request struct {
	ID          uint64 `json:"id"`
	Method      string `json:"method"`
	Path        string `json:"path"`
	Query       string `json:"query,omitempty"`
	Credential  string `json:"credential"`
	DesktopID   string `json:"desktopId,omitempty"`
	OperationID string `json:"operationId,omitempty"`
	Body        []byte `json:"body,omitempty"`
}

type response struct {
	ID     uint64 `json:"id"`
	Status int    `json:"status"`
	Body   []byte `json:"body,omitempty"`
}

func keyID(key string) string {
	digest := sha256.Sum256([]byte(key))
	return hex.EncodeToString(digest[:])
}

func bearer(header string) string {
	scheme, credential, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || !keyPattern.MatchString(credential) {
		return ""
	}
	return credential
}

func allowed(method, path, query string) bool {
	if len(query) > 120 {
		return false
	}
	if method == http.MethodGet && path == "mobile/publish-tasks" {
		return true
	}
	if query != "" {
		return false
	}
	switch method {
	case http.MethodGet:
		return path == "mobile/workspace" || path == "mobile/sites" || path == "mobile/articles" || taskPattern.MatchString(path)
	case http.MethodPost:
		return path == "pair" || path == "mobile/publish-tasks"
	}
	return false
}

func writeError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}
