package calling

import (
	"container/list"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMediaCacheEvictsAndReloads(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.ogg")
	second := filepath.Join(dir, "other.ogg")
	writePacket := func(path string, packet byte) {
		t.Helper()
		page := make([]byte, 27)
		copy(page, "OggS")
		page[26] = 1
		require.NoError(t, os.WriteFile(path, append(page, 1, packet), 0600))
	}
	writePacket(first, 1)
	writePacket(second, 2)
	runtime := mediaRuntime{cache: make(map[string]*list.Element), budget: 400}
	offered, err := runtime.packets(first)
	require.NoError(t, err)
	require.Equal(t, [][]byte{{1}}, offered)
	require.Len(t, runtime.cache, 1)

	_, err = runtime.packets(second)
	require.NoError(t, err)
	require.NotContains(t, runtime.cache, first)
	require.Contains(t, runtime.cache, second)
	require.LessOrEqual(t, runtime.used, runtime.budget)
	require.Equal(t, [][]byte{{1}}, offered)

	writePacket(second, 3)
	runtime.invalidate(second)
	reloaded, err := runtime.packets(second)
	require.NoError(t, err)
	require.Equal(t, [][]byte{{3}}, reloaded)
}
