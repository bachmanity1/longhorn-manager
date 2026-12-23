// Package dataengine is the control-plane view of the data engines: what
// each engine is built from and what it supports, declared in one place so
// that callers ask for a capability instead of branching on the engine name
// (longhorn/longhorn#14030). The next engine registers one implementation
// here instead of touching every caller.
package dataengine

import (
	"fmt"

	longhorn "github.com/longhorn/longhorn-manager/k8s/pkg/apis/longhorn/v1beta2"
)

// Capabilities declares what an engine supports. Fields are added as call
// sites move behind the interface; a capability that no caller checks yet is
// not declared.
type Capabilities struct {
	// How the engine is built.

	// EngineProcess: a live engine instance backs the Engine CR. Without
	// it the Engine CR is synthetic and there is no engine API to call.
	EngineProcess bool
	// EngineImage: instances run from an engine image; without it they run
	// from the instance manager image and no EngineImage CR is involved.
	EngineImage bool
	// SingleActiveInstanceManager: instances live in the one active
	// instance manager per node instead of one per image.
	SingleActiveInstanceManager bool
	// BlockDeviceEndpoint: the attachment endpoint is published on the
	// Engine CR as a block device path that CSI stages directly, rather
	// than discovered per node.
	BlockDeviceEndpoint bool

	// What the engine can do.

	// MultiReplica: a volume can keep more than one replica.
	MultiReplica bool
	// Rebuild: a replica can be rebuilt onto another disk, which is also
	// what replica eviction and replenishment rely on.
	Rebuild bool
	// Snapshot covers creating snapshots and everything derived from
	// them, such as snapshot data integrity checks.
	Snapshot bool
	Backup   bool
	// BackingImage: volumes of this engine can use a backing image.
	BackingImage bool
	// BackingImageCreate: new backing images can be prepared by this
	// engine, by upload, download, clone, or export from one of its
	// volumes.
	BackingImageCreate bool
	// BackupBackingImage: backing images of this engine can be backed up.
	BackupBackingImage bool
	// Clone: a volume can be created from another volume's snapshot.
	Clone       bool
	LinkedClone bool
	// RWX: shared access through the share manager and migratable volumes.
	RWX        bool
	Encryption bool
	// FilesystemTrim: the volume's filesystem can be trimmed, manually or
	// by a recurring job.
	FilesystemTrim bool
	// TrimWhileDegraded: trim stays safe while the volume is degraded.
	TrimWhileDegraded bool
	// RevisionCounter: replicas keep a revision counter that can be
	// disabled per volume.
	RevisionCounter bool
	// SnapshotChainUnmap: unmap requests can mark the snapshot chain
	// removed (the unmap-mark-snap-chain-removed setting).
	SnapshotChainUnmap bool
	// FilesystemFreeze: the filesystem can be frozen for a snapshot.
	FilesystemFreeze bool
	// RebuildQoS: replica rebuilding bandwidth can be limited.
	RebuildQoS bool
	// ShardedDataLayout: the volume data can be sharded across replicas.
	ShardedDataLayout bool
}

// DataEngine is the control-plane view of one data engine.
type DataEngine interface {
	Type() longhorn.DataEngineType
	// DiskType is the disk type that hosts this engine's replicas.
	DiskType() longhorn.DiskType
	Capabilities() Capabilities
}

var (
	dataEngines      = map[longhorn.DataEngineType]DataEngine{}
	diskTypeToEngine = map[longhorn.DiskType]longhorn.DataEngineType{}
)

func register(engine DataEngine) {
	if _, ok := dataEngines[engine.Type()]; ok {
		panic(fmt.Sprintf("data engine %v is registered twice", engine.Type()))
	}
	// ForDiskType relies on each disk type hosting exactly one engine.
	if other, ok := diskTypeToEngine[engine.DiskType()]; ok {
		panic(fmt.Sprintf("disk type %v already hosts the %v data engine", engine.DiskType(), other))
	}
	dataEngines[engine.Type()] = engine
	diskTypeToEngine[engine.DiskType()] = engine.Type()
}

// Get returns the implementation for dataEngine. An unset value is v1, for
// objects created before the field existed.
func Get(dataEngine longhorn.DataEngineType) (DataEngine, bool) {
	if dataEngine == "" {
		dataEngine = longhorn.DataEngineTypeV1
	}
	engine, ok := dataEngines[dataEngine]
	return engine, ok
}

// CapabilitiesOf returns the capabilities of dataEngine. An unknown engine
// supports nothing, which fails closed for feature checks; the CRD enum keeps
// unknown engines away from the checks that treat a missing capability as an
// exemption.
func CapabilitiesOf(dataEngine longhorn.DataEngineType) Capabilities {
	if engine, ok := Get(dataEngine); ok {
		return engine.Capabilities()
	}
	return Capabilities{}
}

// ForDiskType returns the data engine whose replicas the given disk type
// hosts. An unknown disk type is a filesystem disk from before the type
// field existed, so it maps to v1 like an unset data engine does.
func ForDiskType(diskType longhorn.DiskType) longhorn.DataEngineType {
	if engine, ok := diskTypeToEngine[diskType]; ok {
		return engine
	}
	return longhorn.DataEngineTypeV1
}
