package dataengine

import (
	"testing"

	longhorn "github.com/longhorn/longhorn-manager/k8s/pkg/apis/longhorn/v1beta2"
)

// TestDataEngineTable pins each engine's declaration, so a capability change
// is a reviewed table edit and never an accident.
func TestDataEngineTable(t *testing.T) {
	for _, tc := range []struct {
		dataEngine longhorn.DataEngineType
		diskType   longhorn.DiskType
		want       Capabilities
	}{
		{
			dataEngine: longhorn.DataEngineTypeV1,
			diskType:   longhorn.DiskTypeFilesystem,
			want: Capabilities{
				EngineProcess:       true,
				EngineImage:         true,
				BlockDeviceEndpoint: true,
				MultiReplica:        true,
				Rebuild:             true,
				Snapshot:            true,
				Backup:              true,
				BackingImage:        true,
				BackingImageCreate:  true,
				BackupBackingImage:  true,
				Clone:               true,
				RWX:                 true,
				Encryption:          true,
				FilesystemTrim:      true,
				TrimWhileDegraded:   true,
				RevisionCounter:     true,
				SnapshotChainUnmap:  true,
				FilesystemFreeze:    true,
			},
		},
		{
			dataEngine: longhorn.DataEngineTypeV2,
			diskType:   longhorn.DiskTypeBlock,
			want: Capabilities{
				EngineProcess:               true,
				SingleActiveInstanceManager: true,
				MultiReplica:                true,
				Rebuild:                     true,
				Snapshot:                    true,
				Backup:                      true,
				BackingImage:                true,
				Clone:                       true,
				LinkedClone:                 true,
				RWX:                         true,
				Encryption:                  true,
				FilesystemTrim:              true,
				RebuildQoS:                  true,
				ShardedDataLayout:           true,
			},
		},
		{
			dataEngine: longhorn.DataEngineTypeLocal,
			diskType:   longhorn.DiskTypeLVM,
			want: Capabilities{
				SingleActiveInstanceManager: true,
				BlockDeviceEndpoint:         true,
			},
		},
	} {
		engine, ok := Get(tc.dataEngine)
		if !ok {
			t.Fatalf("Get(%q) found no engine", tc.dataEngine)
		}
		if engine.Type() != tc.dataEngine {
			t.Errorf("Get(%q).Type() = %q", tc.dataEngine, engine.Type())
		}
		if engine.DiskType() != tc.diskType {
			t.Errorf("%v DiskType() = %q, want %q", tc.dataEngine, engine.DiskType(), tc.diskType)
		}
		if engine.Capabilities() != tc.want {
			t.Errorf("%v Capabilities() = %+v, want %+v", tc.dataEngine, engine.Capabilities(), tc.want)
		}
		if ForDiskType(tc.diskType) != tc.dataEngine {
			t.Errorf("ForDiskType(%q) = %q, want %q", tc.diskType, ForDiskType(tc.diskType), tc.dataEngine)
		}
	}
}

func TestGetFallbacks(t *testing.T) {
	engine, ok := Get("")
	if !ok || engine.Type() != longhorn.DataEngineTypeV1 {
		t.Errorf("an unset data engine must resolve to v1, got %v %v", engine, ok)
	}
	if _, ok := Get("v3"); ok {
		t.Error("an unknown data engine must not resolve")
	}
	if caps := CapabilitiesOf("v3"); caps != (Capabilities{}) {
		t.Errorf("an unknown data engine must support nothing, got %+v", caps)
	}
	if ForDiskType("") != longhorn.DataEngineTypeV1 {
		t.Errorf("an unknown disk type must map to v1, got %q", ForDiskType(""))
	}
}
