package api

import (
	"time"

	"github.com/Project-Helianthus/helianthus-spine-go/model"
)

type Message struct {
	RequestHeader *model.HeaderType
	CmdClassifier model.CmdClassifierType
	Cmd           model.CmdType
	FilterPartial *model.FilterType
	FilterDelete  *model.FilterType
	FeatureRemote FeatureRemoteInterface
	EntityRemote  EntityRemoteInterface
	DeviceRemote  DeviceRemoteInterface

	// WriteApprovalDeadline is local to the pending write approval. It is zero
	// when no approval timer was started.
	WriteApprovalDeadline time.Time `json:"-"`
}

type ResponseMessage struct {
	MsgCounterReference model.MsgCounterType   // required
	Data                any                    // required
	FeatureLocal        FeatureLocalInterface  // required
	FeatureRemote       FeatureRemoteInterface // required
	EntityRemote        EntityRemoteInterface  // required
	DeviceRemote        DeviceRemoteInterface  // required
}
