package spine

import (
	"testing"
	"time"

	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/require"
)

type dataFilterEvents struct {
	client api.FeatureLocalInterface
	events chan api.EventPayload
}

func (h *dataFilterEvents) HandleEvent(event api.EventPayload) {
	if event.EventType == api.EventTypeDataChange && event.LocalFeature == h.client {
		h.events <- event
	}
}

func TestIncomingDataEventCarriesItsFilters(t *testing.T) {
	device, entity := createLocalDeviceAndEntity(1)
	kind := model.FeatureTypeTypeDeviceDiagnosis
	client, _ := createLocalFeatures(entity, kind, "")
	peer := createRemoteDevice(device, "fixture", nil)
	_, target := createRemoteEntityAndFeature(peer, 1, kind, model.FunctionTypeDeviceDiagnosisStateData)
	handler := &dataFilterEvents{client: client, events: make(chan api.EventPayload, 1)}
	require.NoError(t, Events.Subscribe(handler))
	t.Cleanup(func() { _ = Events.Unsubscribe(handler) })

	partial := model.NewFilterTypePartial()
	for _, tc := range []struct {
		classifier model.CmdClassifierType
		partial    *model.FilterType
		state      model.DeviceDiagnosisStateDataType
		wantCode   *model.LastErrorCodeType
	}{
		{classifier: model.CmdClassifierTypeReply, state: model.DeviceDiagnosisStateDataType{LastErrorCode: util.Ptr(model.LastErrorCodeType("original"))}, wantCode: util.Ptr(model.LastErrorCodeType("original"))},
		{classifier: model.CmdClassifierTypeReply, partial: partial, wantCode: util.Ptr(model.LastErrorCodeType("original"))},
		{classifier: model.CmdClassifierTypeNotify, partial: partial, wantCode: util.Ptr(model.LastErrorCodeType("original"))},
		{classifier: model.CmdClassifierTypeReply},
	} {
		message := &api.Message{
			FeatureRemote: target, CmdClassifier: tc.classifier,
			FilterPartial: tc.partial,
			Cmd:           model.CmdType{DeviceDiagnosisStateData: &tc.state},
		}
		if err := client.HandleMessage(message); err != nil {
			t.Fatalf("%s with partial=%v: %s", tc.classifier, tc.partial != nil, err.String())
		}
		select {
		case event := <-handler.events:
			require.Equal(t, tc.classifier, *event.CmdClassifier)
			require.Equal(t, tc.partial, event.FilterPartial)
			require.Nil(t, event.FilterDelete)
			require.Equal(t, &tc.state, event.Data)
			data := target.DataCopy(model.FunctionTypeDeviceDiagnosisStateData).(*model.DeviceDiagnosisStateDataType)
			require.Equal(t, tc.wantCode, data.LastErrorCode)
		case <-time.After(time.Second):
			t.Fatal("addressed data event was not delivered")
		}
	}
}

func TestIncomingListEventCarriesDeleteFilter(t *testing.T) {
	device, entity := createLocalDeviceAndEntity(1)
	kind := model.FeatureTypeTypeLoadControl
	client, _ := createLocalFeatures(entity, kind, "")
	peer := createRemoteDevice(device, "fixture", nil)
	_, target := createRemoteEntityAndFeature(peer, 1, kind, model.FunctionTypeLoadControlLimitListData)
	handler := &dataFilterEvents{client: client, events: make(chan api.EventPayload, 1)}
	require.NoError(t, Events.Subscribe(handler))
	t.Cleanup(func() { _ = Events.Unsubscribe(handler) })
	deletion := &model.FilterType{CmdControl: &model.CmdControlType{Delete: &model.ElementTagType{}}}
	message := &api.Message{
		FeatureRemote: target, CmdClassifier: model.CmdClassifierTypeNotify, FilterDelete: deletion,
		Cmd: model.CmdType{LoadControlLimitListData: &model.LoadControlLimitListDataType{}},
	}
	if err := client.HandleMessage(message); err != nil {
		t.Fatal(err.String())
	}
	select {
	case event := <-handler.events:
		require.Nil(t, event.FilterPartial)
		require.Equal(t, deletion, event.FilterDelete)
	case <-time.After(time.Second):
		t.Fatal("addressed data event was not delivered")
	}
}
