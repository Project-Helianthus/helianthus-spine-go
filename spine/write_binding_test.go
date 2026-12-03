package spine

import (
	"testing"
	"time"

	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/mock"
)

type unboundWriteTestServer struct {
	*FeatureLocal
	peer api.FeatureRemoteInterface
}

func (server *unboundWriteTestServer) AllowsUnboundWrite(function model.FunctionType, peer api.FeatureRemoteInterface) bool {
	return function == model.FunctionTypeLoadControlLimitListData && peer == server.peer
}

func (s *LocalFeatureTestSuite) TestUnboundWriteOnlyForAdmittedFunctionAndRemote() {
	approved := s.remoteSubFeature
	other, _ := createRemoteEntityAndFeature(s.remote2Feature.Device().(*DeviceRemote), 2, s.subFeatureType, s.serverWriteFunction)
	writable := model.FunctionTypeLoadControlLimitListData
	unrelated := model.FunctionTypeLoadControlLimitDescriptionListData
	entity := NewEntityLocal(s.localDevice, model.EntityTypeTypeGeneric, NewAddressEntityType([]uint{2}), time.Second)
	s.localDevice.AddEntity(entity)
	raw := NewFeatureLocal(entity.NextFeatureId(), entity, s.subFeatureType, model.RoleTypeServer)
	server := &unboundWriteTestServer{FeatureLocal: raw, peer: approved}
	entity.AddFeature(server)
	server.AddFunctionType(writable, true, true)
	server.AddFunctionType(unrelated, true, true)
	pending := make(chan *api.Message, 2)
	s.Require().NoError(server.AddWriteApprovalCallback(func(msg *api.Message) { pending <- msg }))
	write := func(target api.FeatureLocalInterface, peer api.FeatureRemoteInterface, counter model.MsgCounterType, cmd model.CmdType) error {
		return s.localDevice.ProcessCmd(model.DatagramType{
			Header: model.HeaderType{AddressSource: peer.Address(), AddressDestination: target.Address(),
				CmdClassifier: util.Ptr(model.CmdClassifierTypeWrite), MsgCounter: &counter, AckRequest: util.Ptr(true)},
			Payload: model.PayloadType{Cmd: []model.CmdType{cmd}},
		}, peer.Device())
	}
	limit := model.CmdType{LoadControlLimitListData: &model.LoadControlLimitListDataType{}}
	description := model.CmdType{LoadControlLimitDescriptionListData: &model.LoadControlLimitDescriptionListDataType{}}
	refuse := model.NewErrorTypeFromString("write denied due to missing binding")
	for _, item := range []struct {
		target api.FeatureLocalInterface
		peer   api.FeatureRemoteInterface
		cmd    model.CmdType
	}{
		{s.localServerFeatureWrite, approved, limit},
		{server, approved, description},
		{server, other, limit},
	} {
		s.senderMock.On("ResultError", mock.Anything, item.target.Address(), refuse).Return(nil).Once()
		s.Require().Error(write(item.target, item.peer, 1, item.cmd))
	}
	s.Require().Empty(pending)

	s.Require().NoError(write(server, approved, 2, limit))
	msg := waitNativeWrite(s.T(), pending)
	s.Require().False(msg.WriteApprovalDeadline.IsZero())
	s.senderMock.EXPECT().ResultSuccess(msg.RequestHeader, server.Address()).Return(nil).Once()
	server.CompleteExternalWrite(msg, model.ErrorType{})

	manager := s.localDevice.BindingManager()
	s.Require().NoError(manager.AddBinding(approved.Device(), model.BindingManagementRequestCallType{
		ClientAddress: approved.Address(), ServerAddress: server.Address(), ServerFeatureType: util.Ptr(server.Type()),
	}))
	s.Require().NoError(write(server, approved, 3, description))
	msg = waitNativeWrite(s.T(), pending)
	s.senderMock.EXPECT().ResultSuccess(msg.RequestHeader, server.Address()).Return(nil).Once()
	server.CompleteExternalWrite(msg, model.ErrorType{})
}

func waitNativeWrite(t *testing.T, pending <-chan *api.Message) *api.Message {
	t.Helper()
	select {
	case msg := <-pending:
		return msg
	case <-time.After(5 * time.Second):
		t.Fatal("addressed write did not reach native approval")
		return nil
	}
}
