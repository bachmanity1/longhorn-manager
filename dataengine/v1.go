package dataengine

import (
	longhorn "github.com/longhorn/longhorn-manager/k8s/pkg/apis/longhorn/v1beta2"
)

// v1 is the longhorn-engine data engine: an engine process and one replica
// process per replica, running from an engine image on filesystem disks.
type v1 struct{}

func init() {
	register(v1{})
}

func (v1) Type() longhorn.DataEngineType {
	return longhorn.DataEngineTypeV1
}

func (v1) DiskType() longhorn.DiskType {
	return longhorn.DiskTypeFilesystem
}

func (v1) Capabilities() Capabilities {
	return Capabilities{
		EngineProcess:       true,
		EngineImage:         true,
		BlockDeviceEndpoint: true,

		MultiReplica:       true,
		Rebuild:            true,
		Snapshot:           true,
		Backup:             true,
		BackingImage:       true,
		BackingImageCreate: true,
		BackupBackingImage: true,
		Clone:              true,
		RWX:                true,
		Encryption:         true,
		FilesystemTrim:     true,
		TrimWhileDegraded:  true,
		RevisionCounter:    true,
		SnapshotChainUnmap: true,
		FilesystemFreeze:   true,
	}
}
