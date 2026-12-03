package spine

import (
	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
)

// UnboundWriteFeature is an optional local server interface for scenarios that
// do not require a SPINE binding. DeviceLocal consults it only after resolving
// both native feature addresses and confirming the local function is writable.
// The server remains responsible for application-level write approval.
type UnboundWriteFeature interface {
	AllowsUnboundWrite(model.FunctionType, api.FeatureRemoteInterface) bool
}

func allowsUnboundWrite(local api.FeatureLocalInterface, function model.FunctionType, remote api.FeatureRemoteInterface) bool {
	feature, ok := local.(UnboundWriteFeature)
	return ok && local.Role() == model.RoleTypeServer && remote.Role() == model.RoleTypeClient &&
		feature.AllowsUnboundWrite(function, remote)
}
