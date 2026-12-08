package calling

import (
	"errors"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/stretchr/testify/require"
)

func TestCloudflareTURNCacheSurvivesRefreshFailure(t *testing.T) {
	var cache cloudflareTURNCache
	now := time.Now()
	servers := []webrtc.ICEServer{{URLs: []string{"turn:relay.example.com"}}}
	cached, err := cache.get(now, func() ([]webrtc.ICEServer, time.Duration, error) {
		return servers, time.Hour, nil
	})
	require.NoError(t, err)
	require.Equal(t, servers, cached)

	fetches := 0
	unavailable := errors.New("provider unavailable")
	fetch := func() ([]webrtc.ICEServer, time.Duration, error) {
		fetches++
		return nil, 0, unavailable
	}
	refreshAt := now.Add(time.Hour - turnRefreshLead)
	cached, err = cache.get(refreshAt, fetch)
	require.NoError(t, err)
	require.Equal(t, servers, cached)

	cached, err = cache.get(refreshAt.Add(time.Second), fetch)
	require.NoError(t, err)
	require.Equal(t, servers, cached)
	require.Equal(t, 1, fetches)

	cached, err = cache.get(now.Add(time.Hour-turnMinValidity), fetch)
	require.ErrorIs(t, err, unavailable)
	require.Empty(t, cached)
	require.Equal(t, 2, fetches)

	_, err = cache.get(now.Add(time.Hour-turnMinValidity+time.Second), fetch)
	require.ErrorIs(t, err, unavailable)
	require.Equal(t, 2, fetches)
}
