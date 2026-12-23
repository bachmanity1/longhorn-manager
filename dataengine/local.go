package dataengine

import (
	longhorn "github.com/longhorn/longhorn-manager/k8s/pkg/apis/longhorn/v1beta2"
)

// local is the LVM data engine: a logical volume served on the node that
// holds its disk, with no engine or replica process behind the CRs.
type local struct{}

func init() {
	register(local{})
}

func (local) Type() longhorn.DataEngineType {
	return longhorn.DataEngineTypeLocal
}

func (local) DiskType() longhorn.DiskType {
	return longhorn.DiskTypeLVM
}

func (local) Capabilities() Capabilities {
	return Capabilities{
		SingleActiveInstanceManager: true,
		BlockDeviceEndpoint:         true,
	}
}
