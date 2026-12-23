package dataengine

import (
	longhorn "github.com/longhorn/longhorn-manager/k8s/pkg/apis/longhorn/v1beta2"
)

// v2 is the SPDK data engine: engine and replica instances live in the one
// active instance manager per node and serve replicas on block disks.
type v2 struct{}

func init() {
	register(v2{})
}

func (v2) Type() longhorn.DataEngineType {
	return longhorn.DataEngineTypeV2
}

func (v2) DiskType() longhorn.DiskType {
	return longhorn.DiskTypeBlock
}

func (v2) Capabilities() Capabilities {
	return Capabilities{
		EngineProcess:               true,
		SingleActiveInstanceManager: true,

		MultiReplica: true,
		Rebuild:      true,
		Snapshot:     true,
		Backup:       true,
		BackingImage: true,
		// Creating v2 backing images is rejected while they are reworked;
		// see "reject v2 backing image creation and remove monitoring".
		BackingImageCreate: false,
		Clone:              true,
		LinkedClone:        true,
		RWX:                true,
		Encryption:         true,
		FilesystemTrim:     true,
		RebuildQoS:         true,
		ShardedDataLayout:  true,
	}
}
