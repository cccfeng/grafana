package search

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/storage/unified/resource"
	"github.com/grafana/grafana/pkg/storage/unified/search/builders"
)

// TestBuildIndexSource_NeedsBuild tests the needsBuild method for buildIndexSource enum
func TestBuildIndexSource_NeedsBuild(t *testing.T) {
	tests := []struct {
		name     string
		source   buildIndexSource
		expected bool
	}{
		{
			name:     "new source needs build",
			source:   buildIndexSourceNew,
			expected: true,
		},
		{
			name:     "existing file does not need build",
			source:   buildIndexSourceExistingFile,
			expected: false,
		},
		{
			name:     "downloaded snapshot does not need build",
			source:   buildIndexSourceDownloadedSnapshot,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.source.needsBuild()
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestPreparedBuildIndex_Struct tests that preparedBuildIndex struct is correctly initialized
func TestPreparedBuildIndex_Struct(t *testing.T) {
	prepared := preparedBuildIndex{
		index:               nil,
		indexRV:             100,
		fileIndexName:       "test-index",
		indexStorage:        indexStorageFile,
		source:              buildIndexSourceNew,
		cleanupDir:          "/tmp/cleanup",
		coldStartLeaderLock: nil,
	}

	assert.Equal(t, int64(100), prepared.indexRV)
	assert.Equal(t, "test-index", prepared.fileIndexName)
	assert.Equal(t, indexStorageFile, prepared.indexStorage)
	assert.Equal(t, buildIndexSourceNew, prepared.source)
	assert.Equal(t, "/tmp/cleanup", prepared.cleanupDir)
	assert.Nil(t, prepared.coldStartLeaderLock)
	assert.Nil(t, prepared.index)
}

// TestCreateEmptyMemoryIndex tests the createEmptyMemoryIndex helper method
func TestCreateEmptyMemoryIndex(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 5,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	logger := log.New("test")
	prepared, err := backend.createEmptyMemoryIndex(mapper, nil, logger)
	require.NoError(t, err)

	assert.NotNil(t, prepared.index)
	assert.Equal(t, indexStorageMemory, prepared.indexStorage)
	assert.Equal(t, buildIndexSourceNew, prepared.source)
	assert.Empty(t, prepared.fileIndexName)

	// Cleanup
	require.NoError(t, prepared.index.Close())
}

// TestCreateEmptyFileIndex tests the createEmptyFileIndex helper method
func TestCreateEmptyFileIndex(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 5,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	logger := log.New("test")
	prepared, err := backend.createEmptyFileIndex(tmpdir, mapper, nil, logger)
	require.NoError(t, err)

	assert.NotNil(t, prepared.index)
	assert.Equal(t, indexStorageFile, prepared.indexStorage)
	assert.Equal(t, buildIndexSourceNew, prepared.source)
	assert.NotEmpty(t, prepared.fileIndexName)
	assert.NotEmpty(t, prepared.cleanupDir)

	// Cleanup
	require.NoError(t, prepared.index.Close())
	os.RemoveAll(prepared.cleanupDir)
}

// TestBuildIndexFromScratch tests the buildIndexFromScratch helper method
func TestBuildIndexFromScratch(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 5,
		BuildVersion:  "test-version",
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	// Create an empty index to build upon
	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	idx, err := newBleveIndex("", mapper, time.Now(), "test-version", nil)
	require.NoError(t, err)

	bleveIdx := &bleveIndex{
		index: idx,
	}

	logger := log.New("test")
	expectedRV := int64(123)

	// Test builder that returns the expected RV
	builder := func(idx resource.ResourceIndex) (int64, error) {
		return expectedRV, nil
	}

	err = backend.buildIndexFromScratch(bleveIdx, "test_reason", builder, logger)
	require.NoError(t, err)

	// Verify the resource version was set
	actualRV := bleveIdx.resourceVersion.Load()
	assert.Equal(t, expectedRV, actualRV)

	// Cleanup
	require.NoError(t, idx.Close())
}

// TestBuildIndexFromScratchWithError tests buildIndexFromScratch handles builder errors
func TestBuildIndexFromScratchWithError(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 5,
		BuildVersion:  "test-version",
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	idx, err := newBleveIndex("", mapper, time.Now(), "test-version", nil)
	require.NoError(t, err)

	bleveIdx := &bleveIndex{
		index: idx,
	}

	logger := log.New("test")
	expectedErr := assert.AnError

	builder := func(idx resource.ResourceIndex) (int64, error) {
		return 0, expectedErr
	}

	err = backend.buildIndexFromScratch(bleveIdx, "test_reason", builder, logger)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to build index")

	// Cleanup
	require.NoError(t, idx.Close())
}

// TestPrepareIndex_BelowFileThreshold tests that prepareIndex creates memory index when below threshold
func TestPrepareIndex_BelowFileThreshold(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 100, // Set high threshold
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	ctx := context.Background()
	key := resource.NamespacedResource{
		Namespace: "default",
		Group:     "test.group",
		Resource:  "test",
	}

	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	logger := log.New("test")
	resourceDir := backend.getResourceDir(key)

	prepared, err := backend.prepareIndex(ctx, key, 50, mapper, nil, false, time.Time{}, 0, resourceDir, logger)
	require.NoError(t, err)

	// Should create a memory index since docCount < FileThreshold
	assert.Equal(t, indexStorageMemory, prepared.indexStorage)
	assert.Equal(t, buildIndexSourceNew, prepared.source)
	assert.Empty(t, prepared.fileIndexName)

	// Cleanup
	require.NoError(t, prepared.index.Close())
}

// TestPrepareIndex_AboveFileThreshold tests that prepareIndex creates file index when above threshold
func TestPrepareIndex_AboveFileThreshold(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 10,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	ctx := context.Background()
	key := resource.NamespacedResource{
		Namespace: "default",
		Group:     "test.group",
		Resource:  "test",
	}

	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	logger := log.New("test")
	resourceDir := backend.getResourceDir(key)

	prepared, err := backend.prepareIndex(ctx, key, 100, mapper, nil, false, time.Time{}, 0, resourceDir, logger)
	require.NoError(t, err)

	// Should create a file index since docCount >= FileThreshold
	assert.Equal(t, indexStorageFile, prepared.indexStorage)
	assert.Equal(t, buildIndexSourceNew, prepared.source)
	assert.NotEmpty(t, prepared.fileIndexName)

	// Cleanup
	require.NoError(t, prepared.index.Close())
	os.RemoveAll(prepared.cleanupDir)
}

// TestPrepareIndex_WithRebuild tests prepareIndex behavior with rebuild flag
func TestPrepareIndex_WithRebuild(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 10,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	ctx := context.Background()
	key := resource.NamespacedResource{
		Namespace: "default",
		Group:     "test.group",
		Resource:  "test",
	}

	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	logger := log.New("test")
	resourceDir := backend.getResourceDir(key)

	// With rebuild=true and no cached index, should create empty file index
	prepared, err := backend.prepareIndex(ctx, key, 100, mapper, nil, true, time.Time{}, 0, resourceDir, logger)
	require.NoError(t, err)

	assert.Equal(t, indexStorageFile, prepared.indexStorage)
	assert.Equal(t, buildIndexSourceNew, prepared.source)

	// Cleanup
	require.NoError(t, prepared.index.Close())
	os.RemoveAll(prepared.cleanupDir)
}

// TestTryReuseFileIndex_NotStale tests tryReuseFileIndex when index is not stale
func TestTryReuseFileIndex_NotStale(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 5,
		BuildVersion:  "test-version",
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	// Create a valid file index
	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	indexPath := filepath.Join(tmpdir, "test-index")
	idx, err := newBleveIndex(indexPath, mapper, time.Now(), "test-version", nil)
	require.NoError(t, err)
	require.NoError(t, idx.Close())

	logger := log.New("test")

	// Zero lastImportTime means no staleness check
	index, name, rv, err := backend.tryReuseFileIndex(tmpdir, time.Time{}, logger)
	require.NoError(t, err)
	require.NotNil(t, index)

	assert.Equal(t, "test-index", name)
	assert.Greater(t, rv, int64(0))

	// Cleanup
	require.NoError(t, index.Close())
}

// TestTryReuseFileIndex_StaleIndex tests tryReuseFileIndex when index is stale
func TestTryReuseFileIndex_StaleIndex(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 5,
		BuildVersion:  "test-version",
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	// Create a file index built in the past
	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	indexPath := filepath.Join(tmpdir, "test-index")
	oldTime := time.Now().Add(-24 * time.Hour)
	idx, err := newBleveIndex(indexPath, mapper, oldTime, "test-version", nil)
	require.NoError(t, err)
	require.NoError(t, idx.Close())

	logger := log.New("test")

	// lastImportTime is after the build time, so index is stale
	lastImportTime := time.Now()

	index, name, rv, err := backend.tryReuseFileIndex(tmpdir, lastImportTime, logger)
	require.NoError(t, err)

	// Should return nil since index is stale
	assert.Nil(t, index)
	assert.Empty(t, name)
	assert.Equal(t, int64(0), rv)
}

// TestBuildIndex_Integration tests the full BuildIndex flow
func TestBuildIndex_Integration(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 5,
		BuildVersion:  "test-version",
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	ctx := context.Background()
	key := resource.NamespacedResource{
		Namespace: "default",
		Group:     "dashboard.grafana.app",
		Resource:  "dashboards",
	}

	info, err := builders.DashboardBuilder(nil)
	require.NoError(t, err)

	// Build a small index (memory-based since below FileThreshold)
	index, err := backend.BuildIndex(ctx, key, 2, info.Fields, "test", func(idx resource.ResourceIndex) (int64, error) {
		return int64(10), nil
	}, nil, false, time.Time{}, 0)
	require.NoError(t, err)
	require.NotNil(t, index)

	// Verify the index was created
	docCount, err := index.DocCount()
	require.NoError(t, err)
	assert.Equal(t, uint64(0), docCount) // No documents were indexed
}

// TestUploadColdStartLeaderSnapshot_LockLost tests uploadColdStartLeaderSnapshot when lock is lost
func TestUploadColdStartLeaderSnapshot_LockLost(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root:          tmpdir,
		FileThreshold: 5,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	ctx := context.Background()
	key := resource.NamespacedResource{
		Namespace: "default",
		Group:     "test.group",
		Resource:  "test",
	}

	mapper, err := GetBleveMappings(resource.SearchableDocumentFields{}, nil)
	require.NoError(t, err)

	idx, err := newBleveIndex("", mapper, time.Now(), "test-version", nil)
	require.NoError(t, err)

	bleveIdx := &bleveIndex{
		index: idx,
	}

	logger := log.New("test")

	// Create a fake lock that returns an error (simulating lock lost)
	lock := &fakeIndexStoreLock{err: assert.AnError}

	// Should not panic and should handle the error gracefully
	backend.uploadColdStartLeaderSnapshot(ctx, key, bleveIdx, lock, logger)

	// Cleanup
	require.NoError(t, idx.Close())
}

// fakeIndexStoreLock is a test implementation of IndexStoreLock
type fakeIndexStoreLock struct {
	err error
}

func (f *fakeIndexStoreLock) Release() error {
	return f.err
}

// TestNewBleveBackend_Validation tests NewBleveBackend input validation
func TestNewBleveBackend_Validation(t *testing.T) {
	// Test missing root
	_, err := NewBleveBackend(BleveOptions{
		Root: "",
	}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing root folder")

	// Test non-existent root
	_, err = NewBleveBackend(BleveOptions{
		Root: "/nonexistent/path",
	}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "opening bleve root folder")

	// Test file instead of directory
	tmpfile, err := os.CreateTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	tmpfile.Close()
	defer os.Remove(tmpfile.Name())

	_, err = NewBleveBackend(BleveOptions{
		Root: tmpfile.Name(),
	}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not folder")
}

// TestGetResourceDir tests the getResourceDir method
func TestGetResourceDir(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	backend, err := NewBleveBackend(BleveOptions{
		Root: tmpdir,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(backend.Stop)

	key := resource.NamespacedResource{
		Namespace: "ns1",
		Group:     "groupA",
		Resource:  "resource1",
	}

	dir := backend.getResourceDir(key)
	expectedPath := filepath.Join(tmpdir, "ns1", "groupA", "resource1")
	assert.Equal(t, expectedPath, dir)
}

// TestFormatIndexName tests the formatIndexName function produces valid directory names
func TestFormatIndexName(t *testing.T) {
	now := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	name := formatIndexName(now)
	assert.NotEmpty(t, name)
	assert.Contains(t, name, "bleve")
}

// TestIsPathWithinRoot tests the isPathWithinRoot security check
func TestIsPathWithinRoot(t *testing.T) {
	tmpdir, err := os.MkdirTemp("", "grafana-bleve-test")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpdir) })

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "valid path within root",
			path:     filepath.Join(tmpdir, "subdir", "file"),
			expected: true,
		},
		{
			name:     "path outside root",
			path:     "/tmp/outside",
			expected: false,
		},
		{
			name:     "path attempting traversal",
			path:     filepath.Join(tmpdir, "..", "outside"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isPathWithinRoot(tt.path, tmpdir)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// BenchmarkBuildIndexSource_NeedsBuild benchmarks the needsBuild method
func BenchmarkBuildIndexSource_NeedsBuild(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = buildIndexSourceNew.needsBuild()
		_ = buildIndexSourceExistingFile.needsBuild()
		_ = buildIndexSourceDownloadedSnapshot.needsBuild()
	}
}

func (f *fakeIndexStoreLock) Lost() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}
