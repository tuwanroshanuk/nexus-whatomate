package calling

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"
)

const (
	cloudflareTURNEndpoint = "https://rtc.live.cloudflare.com/v1/turn/keys/%s/credentials/generate-ice-servers"
	defaultCloudflareTTL   = 3600
	turnRefreshLead        = 5 * time.Minute
	turnMinValidity        = 30 * time.Second
	turnRefreshRetry       = 15 * time.Second
)

type cloudflareTURNCache struct {
	mu         sync.Mutex
	servers    []webrtc.ICEServer
	expiresAt  time.Time
	retryAt    time.Time
	refreshErr error
}

var cfTURNCache cloudflareTURNCache
var cfTURNClient = &http.Client{Timeout: 4 * time.Second}

type cloudflareTURNResponse struct {
	ICEServers []struct {
		URLs       []string `json:"urls"`
		Username   string   `json:"username"`
		Credential string   `json:"credential"`
	} `json:"iceServers"`
}

// resolveICEServers combines statically configured ICE servers with optional
// short-lived Cloudflare Realtime TURN credentials. Cloudflare secrets stay on
// the server and are never exposed to the browser.
func (m *Manager) resolveICEServers(now time.Time) ([]webrtc.ICEServer, error) {
	servers := make([]webrtc.ICEServer, 0, len(m.config.ICEServers)+2)
	for _, s := range m.config.ICEServers {
		ice := webrtc.ICEServer{URLs: s.URLs}
		if username, credential := s.ResolveCredentials(now); username != "" {
			ice.Username = username
			ice.Credential = credential
			ice.CredentialType = webrtc.ICECredentialTypePassword
		}
		servers = append(servers, ice)
	}

	keyID, apiToken := cloudflareTURNCredentials()
	if keyID == "" && apiToken == "" {
		return servers, nil
	}
	if keyID == "" || apiToken == "" {
		return nil, fmt.Errorf("configure both a key ID and an API token for Cloudflare TURN")
	}

	cfServers, err := getCloudflareTURNServers(context.Background(), now, keyID, apiToken)
	if err != nil {
		if !m.config.RelayOnly || hasTURNServer(servers) {
			m.log.Warn("Cloudflare TURN unavailable, using configured ICE servers", "error", err)
			return servers, nil
		}
		return nil, err
	}
	servers = append(servers, cfServers...)
	return servers, nil
}

func hasTURNServer(servers []webrtc.ICEServer) bool {
	for _, server := range servers {
		for _, url := range server.URLs {
			if strings.HasPrefix(url, "turn:") || strings.HasPrefix(url, "turns:") {
				return true
			}
		}
	}
	return false
}

func cloudflareTURNCredentials() (string, string) {
	return strings.TrimSpace(os.Getenv("WHATOMATE_CALLING__CLOUDFLARE_TURN_KEY_ID")),
		strings.TrimSpace(os.Getenv("WHATOMATE_CALLING__CLOUDFLARE_TURN_API_TOKEN"))
}

// KeepCloudflareTURNWarm fetches credentials after boot and refreshes them
// before they expire so a call rarely needs to wait for the provider API.
func (m *Manager) KeepCloudflareTURNWarm(ctx context.Context) {
	keyID, apiToken := cloudflareTURNCredentials()
	if keyID == "" || apiToken == "" {
		return
	}
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if _, err := getCloudflareTURNServers(ctx, time.Now(), keyID, apiToken); err != nil && ctx.Err() == nil {
			m.log.Warn("Could not warm Cloudflare TURN credentials", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *cloudflareTURNCache) get(now time.Time, fetch func() ([]webrtc.ICEServer, time.Duration, error)) ([]webrtc.ICEServer, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	valid := len(c.servers) > 0 && now.Add(turnMinValidity+cfTURNClient.Timeout).Before(c.expiresAt)
	if now.Before(c.retryAt) {
		if valid {
			return append([]webrtc.ICEServer(nil), c.servers...), nil
		}
		return nil, c.refreshErr
	}
	if valid && now.Before(c.expiresAt.Add(-turnRefreshLead)) {
		return append([]webrtc.ICEServer(nil), c.servers...), nil
	}

	servers, ttl, err := fetch()
	if err != nil {
		c.retryAt = now.Add(turnRefreshRetry)
		c.refreshErr = err
		if valid {
			return append([]webrtc.ICEServer(nil), c.servers...), nil
		}
		return nil, err
	}
	c.servers = append([]webrtc.ICEServer(nil), servers...)
	c.expiresAt = now.Add(ttl)
	c.retryAt = time.Time{}
	c.refreshErr = nil
	return servers, nil
}

func getCloudflareTURNServers(ctx context.Context, now time.Time, keyID, apiToken string) ([]webrtc.ICEServer, error) {
	return cfTURNCache.get(now, func() ([]webrtc.ICEServer, time.Duration, error) {
		return fetchCloudflareTURNServers(ctx, keyID, apiToken)
	})
}

func fetchCloudflareTURNServers(ctx context.Context, keyID, apiToken string) ([]webrtc.ICEServer, time.Duration, error) {
	ttl := defaultCloudflareTTL
	if raw := strings.TrimSpace(os.Getenv("WHATOMATE_CALLING__CLOUDFLARE_TURN_TTL")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 600 {
			return nil, 0, fmt.Errorf("invalid Cloudflare TURN TTL %q; use at least 600 seconds", raw)
		}
		ttl = parsed
	}

	body, _ := json.Marshal(map[string]int{"ttl": ttl})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf(cloudflareTURNEndpoint, keyID), bytes.NewReader(body))
	if err != nil {
		return nil, 0, fmt.Errorf("create Cloudflare TURN request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := cfTURNClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("generate Cloudflare TURN credentials: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("generate Cloudflare TURN credentials: unexpected HTTP status %d", resp.StatusCode)
	}

	var payload cloudflareTURNResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, 0, fmt.Errorf("decode Cloudflare TURN credentials: %w", err)
	}
	if len(payload.ICEServers) == 0 {
		return nil, 0, fmt.Errorf("generate Cloudflare TURN credentials: response had no ICE servers")
	}

	servers := make([]webrtc.ICEServer, 0, len(payload.ICEServers))
	for _, s := range payload.ICEServers {
		if len(s.URLs) == 0 {
			continue
		}
		ice := webrtc.ICEServer{
			URLs:           s.URLs,
			Username:       s.Username,
			Credential:     s.Credential,
			CredentialType: webrtc.ICECredentialTypePassword,
		}
		servers = append(servers, ice)
	}
	if !hasTURNServer(servers) {
		return nil, 0, fmt.Errorf("generate Cloudflare TURN credentials: response contained no usable TURN servers")
	}

	return servers, time.Duration(ttl) * time.Second, nil
}
