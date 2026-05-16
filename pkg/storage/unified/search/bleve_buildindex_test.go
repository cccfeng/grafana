package search

import (
	"testing"
	"time"
)

// TestBuildIndexSourceNeedsBuild tests the needsBuild method using table-driven tests
func TestBuildIndexSourceNeedsBuild(t *testing.T) {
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
			got := tt.source.needsBuild()
			if got != tt.expected {
				t.Errorf("needsBuild() = %v, want %v", got, tt.expected)
			}
		})
	}
}

// TestPreparedBuildIndexStruct tests the preparedBuildIndex struct initialization
func TestPreparedBuildIndexStruct(t *testing.T) {
	t.Run("empty preparedBuildIndex", func(t *testing.T) {
		prepared := &preparedBuildIndex{
			index:         nil,
			indexRV:       0,
			fileIndexName: "",
			indexStorage:  "",
			source:        buildIndexSourceNew,
		}

		if prepared.index != nil {
			t.Error("expected index to be nil")
		}
		if prepared.indexRV != 0 {
			t.Errorf("expected indexRV to be 0, got %d", prepared.indexRV)
		}
		if prepared.fileIndexName != "" {
			t.Errorf("expected fileIndexName to be empty, got %s", prepared.fileIndexName)
		}
		if prepared.indexStorage != "" {
			t.Errorf("expected indexStorage to be empty, got %s", prepared.indexStorage)
		}
		if !prepared.source.needsBuild() {
			t.Error("expected source.needsBuild() to be true for buildIndexSourceNew")
		}
	})

	t.Run("preparedBuildIndex with values", func(t *testing.T) {
		prepared := &preparedBuildIndex{
			index:         nil,
			indexRV:       12345,
			fileIndexName: "test-index",
			indexStorage:  "file",
			source:        buildIndexSourceExistingFile,
		}

		if prepared.indexRV != 12345 {
			t.Errorf("expected indexRV to be 12345, got %d", prepared.indexRV)
		}
		if prepared.fileIndexName != "test-index" {
			t.Errorf("expected fileIndexName to be 'test-index', got %s", prepared.fileIndexName)
		}
		if prepared.indexStorage != "file" {
			t.Errorf("expected indexStorage to be 'file', got %s", prepared.indexStorage)
		}
		if prepared.source.needsBuild() {
			t.Error("expected source.needsBuild() to be false for buildIndexSourceExistingFile")
		}
	})
}

// TestBleveOptions tests the BleveOptions struct validation
func TestBleveOptions(t *testing.T) {
	tests := []struct {
		name string
		opts BleveOptions
	}{
		{
			name: "valid memory options",
			opts: BleveOptions{
				RootPath: "",
			},
		},
		{
			name: "valid file options",
			opts: BleveOptions{
				RootPath: "/tmp/bleve-test",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Basic initialization test - validates struct can be created
			opts := BleveOptions{
				RootPath: tt.opts.RootPath,
			}
			if opts.RootPath != tt.opts.RootPath {
				t.Errorf("RootPath = %s, want %s", opts.RootPath, tt.opts.RootPath)
			}
		})
	}
}

// TestSnapshotOptions tests the SnapshotOptions struct
func TestSnapshotOptions(t *testing.T) {
	t.Run("default snapshot options", func(t *testing.T) {
		opts := SnapshotOptions{}

		// Verify zero values are as expected
		if opts.MaxFreshSnapshotAge != time.Duration(0) {
			t.Errorf("expected MaxFreshSnapshotAge to be 0, got %v", opts.MaxFreshSnapshotAge)
		}
		if opts.BeforeBuild != nil {
			t.Error("expected BeforeBuild to be nil")
		}
	})

	t.Run("snapshot options with values", func(t *testing.T) {
		opts := SnapshotOptions{
			MaxFreshSnapshotAge: 30 * time.Minute,
		}

		if opts.MaxFreshSnapshotAge != 30*time.Minute {
			t.Errorf("expected MaxFreshSnapshotAge to be 30 minutes, got %v", opts.MaxFreshSnapshotAge)
		}
	})
}

// TestBuildIndexSourceConstants tests the buildIndexSource constants
func TestBuildIndexSourceConstants(t *testing.T) {
	t.Run("constants have expected values", func(t *testing.T) {
		// Verify constants are ordered correctly (iota)
		if buildIndexSourceNew != buildIndexSource(0) {
			t.Errorf("buildIndexSourceNew = %v, want %v", buildIndexSourceNew, buildIndexSource(0))
		}
		if buildIndexSourceExistingFile != buildIndexSource(1) {
			t.Errorf("buildIndexSourceExistingFile = %v, want %v", buildIndexSourceExistingFile, buildIndexSource(1))
		}
		if buildIndexSourceDownloadedSnapshot != buildIndexSource(2) {
			t.Errorf("buildIndexSourceDownloadedSnapshot = %v, want %v", buildIndexSourceDownloadedSnapshot, buildIndexSource(2))
		}
	})

	t.Run("needsBuild behavior", func(t *testing.T) {
		// Only buildIndexSourceNew should need build
		if !buildIndexSourceNew.needsBuild() {
			t.Error("expected buildIndexSourceNew.needsBuild() to be true")
		}
		if buildIndexSourceExistingFile.needsBuild() {
			t.Error("expected buildIndexSourceExistingFile.needsBuild() to be false")
		}
		if buildIndexSourceDownloadedSnapshot.needsBuild() {
			t.Error("expected buildIndexSourceDownloadedSnapshot.needsBuild() to be false")
		}
	})
}

// TestBuildInfoStruct tests the buildInfo struct
func TestBuildInfoStruct(t *testing.T) {
	t.Run("empty buildInfo", func(t *testing.T) {
		info := &buildInfo{}

		if info.docCount != 0 {
			t.Errorf("expected docCount to be 0, got %d", info.docCount)
		}
		if info.indexExists {
			t.Error("expected indexExists to be false")
		}
		if info.isFileIndex {
			t.Error("expected isFileIndex to be false")
		}
	})

	t.Run("buildInfo with values", func(t *testing.T) {
		info := &buildInfo{
			docCount:    1000,
			indexExists: true,
			isFileIndex: true,
		}

		if info.docCount != 1000 {
			t.Errorf("expected docCount to be 1000, got %d", info.docCount)
		}
		if !info.indexExists {
			t.Error("expected indexExists to be true")
		}
		if !info.isFileIndex {
			t.Error("expected isFileIndex to be true")
		}
	})
}

// BenchmarkBuildIndexSourceNeedsBuild benchmarks the needsBuild method
func BenchmarkBuildIndexSourceNeedsBuild(b *testing.B) {
	sources := []buildIndexSource{
		buildIndexSourceNew,
		buildIndexSourceExistingFile,
		buildIndexSourceDownloadedSnapshot,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, s := range sources {
			_ = s.needsBuild()
		}
	}
}
