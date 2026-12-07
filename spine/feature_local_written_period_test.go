package spine

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/mocks"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/require"
)

func TestLocalFeatureWrittenRelativeEndApproval(t *testing.T) {
	device, entity := createLocalDeviceAndEntity(1)
	function := model.FunctionTypeLoadControlLimitListData
	featureType := model.FeatureTypeTypeLoadControl
	_, feature := createLocalFeatures(entity, featureType, function)
	remote := createRemoteDevice(device, "synthetic-peer", mocks.NewSenderInterface(t))
	client, _ := createRemoteEntityAndFeature(remote, 2, featureType, function)
	require.NoError(t, device.BindingManager().AddBinding(remote, model.BindingManagementRequestCallType{
		ClientAddress: client.Address(), ServerAddress: feature.Address(), ServerFeatureType: &featureType,
	}))

	type approval struct {
		request   *api.Message
		written   time.Duration
		decodedAt time.Time
		readAt    time.Time
		ok        bool
	}
	approvals := make(chan approval, 1)
	require.NoError(t, feature.AddWriteApprovalCallback(func(msg *api.Message) {
		time.Sleep(600 * time.Millisecond)
		period := msg.Cmd.LoadControlLimitListData.LoadControlLimitData[0].TimePeriod
		written, decodedAt, ok := period.WrittenRelativeEnd()
		approvals <- approval{msg, written, decodedAt, time.Now(), ok}
	}))

	datagram := model.Datagram{Datagram: model.DatagramType{
		Header: model.HeaderType{
			AddressSource:      client.Address(),
			AddressDestination: feature.Address(),
			MsgCounter:         util.Ptr(model.MsgCounterType(1)),
			CmdClassifier:      util.Ptr(model.CmdClassifierTypeWrite),
		},
		Payload: model.PayloadType{Cmd: []model.CmdType{{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{{
					LimitId: util.Ptr(model.LoadControlLimitIdType(1)),
					TimePeriod: &model.TimePeriodType{
						EndTime: util.Ptr(model.AbsoluteOrRelativeTimeType("PT27S")),
					},
				}},
			},
		}}},
	}}
	wire, err := json.Marshal(datagram)
	require.NoError(t, err)
	require.Contains(t, string(wire), `"endTime":"PT27S"`)

	beforeDecode := time.Now()
	_, err = remote.HandleSpineMesssage(wire)
	require.NoError(t, err)
	afterDispatch := time.Now()

	select {
	case result := <-approvals:
		require.True(t, result.ok)
		require.Equal(t, 27*time.Second, result.written)
		require.False(t, result.decodedAt.Before(beforeDecode))
		require.False(t, result.decodedAt.After(afterDispatch))
		require.GreaterOrEqual(t, result.readAt.Sub(result.decodedAt), 600*time.Millisecond)

		feature.ApproveOrDenyWrite(result.request, model.ErrorType{})
		period := result.request.Cmd.LoadControlLimitListData.LoadControlLimitData[0].TimePeriod
		stored := feature.DataCopy(function).(*model.LoadControlLimitListDataType).LoadControlLimitData[0].TimePeriod
		require.Equal(t, period, stored)
		end, err := stored.EndTime.GetTime()
		require.NoError(t, err)
		before := time.Now()
		storedWire, err := json.Marshal(stored)
		after := time.Now()
		require.NoError(t, err)
		wireAt := func(now time.Time) string {
			remaining := end.Sub(now).Round(time.Second)
			return `{"endTime":"` + string(*model.NewAbsoluteOrRelativeTimeTypeFromDuration(remaining)) + `"}`
		}
		require.Contains(t, []string{wireAt(before), wireAt(after)}, string(storedWire))
	case <-time.After(5 * time.Second):
		t.Fatal("write approval callback was not delivered")
	}
}
