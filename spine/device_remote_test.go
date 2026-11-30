package spine

import (
	"testing"

	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const (
	nm_usecaseinformationlistdata_recv_reply_file_path = "../spine/testdata/nm_usecaseinformationlistdata_recv_reply.json"
)

func TestDeviceRemoteSuite(t *testing.T) {
	suite.Run(t, new(DeviceRemoteSuite))
}

type DeviceRemoteSuite struct {
	suite.Suite

	localDevice  api.DeviceLocalInterface
	remoteDevice api.DeviceRemoteInterface
	remoteEntity api.EntityRemoteInterface
}

func (s *DeviceRemoteSuite) WriteShipMessageWithPayload([]byte) {}

func (s *DeviceRemoteSuite) SetupSuite() {}

func (s *DeviceRemoteSuite) BeforeTest(suiteName, testName string) {
	s.localDevice = NewDeviceLocal("brand", "model", "serial", "code", "address", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)

	ski := "test"
	sender := NewSender(s)
	s.remoteDevice = NewDeviceRemote(s.localDevice, ski, sender)
	desc := &model.NetworkManagementDeviceDescriptionDataType{
		DeviceAddress: &model.DeviceAddressType{
			Device: util.Ptr(model.AddressDeviceType("test")),
		},
	}
	s.remoteDevice.UpdateDevice(desc)
	_ = s.localDevice.SetupRemoteDevice(ski, s)

	s.remoteEntity = NewEntityRemote(s.remoteDevice, model.EntityTypeTypeEVSE, []model.AddressEntityType{1})

	feature := NewFeatureRemote(0, s.remoteEntity, model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer)
	s.remoteEntity.AddFeature(feature)

	s.remoteDevice.AddEntity(s.remoteEntity)
}

func (s *DeviceRemoteSuite) Test_RemoveByAddress() {
	assert.Equal(s.T(), 2, len(s.remoteDevice.Entities()))

	s.remoteDevice.RemoveEntityByAddress([]model.AddressEntityType{2})
	assert.Equal(s.T(), 2, len(s.remoteDevice.Entities()))

	s.remoteDevice.RemoveEntityByAddress([]model.AddressEntityType{1})
	assert.Equal(s.T(), 1, len(s.remoteDevice.Entities()))
}

func (s *DeviceRemoteSuite) Test_FeatureByEntityTypeAndRole() {
	entity := s.remoteDevice.Entity([]model.AddressEntityType{1})
	assert.NotNil(s.T(), entity)

	assert.Equal(s.T(), 1, len(entity.Features()))

	feature := s.remoteDevice.FeatureByEntityTypeAndRole(entity, model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeClient)
	assert.Nil(s.T(), feature)

	feature = s.remoteDevice.FeatureByEntityTypeAndRole(entity, model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer)
	assert.NotNil(s.T(), feature)

	s.remoteDevice.RemoveEntityByAddress([]model.AddressEntityType{1})
	assert.Equal(s.T(), 1, len(s.remoteDevice.Entities()))

	_ = s.remoteDevice.Entity([]model.AddressEntityType{0})
	s.remoteDevice.RemoveEntityByAddress([]model.AddressEntityType{0})
	assert.Equal(s.T(), 0, len(s.remoteDevice.Entities()))

	feature = s.remoteDevice.FeatureByEntityTypeAndRole(entity, model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer)
	assert.Nil(s.T(), feature)
}

func (s *DeviceRemoteSuite) Test_Usecases() {
	uc := s.remoteDevice.UseCases()
	assert.Nil(s.T(), uc)

	_, _ = s.remoteDevice.HandleSpineMesssage(loadFileData(s.T(), nm_usecaseinformationlistdata_recv_reply_file_path))

	uc = s.remoteDevice.UseCases()
	assert.NotNil(s.T(), uc)
}

type incomingCommandRecorder struct {
	api.DeviceLocalInterface
	commands []model.DatagramType
}

func (r *incomingCommandRecorder) ProcessCmd(datagram model.DatagramType, _ api.DeviceRemoteInterface) error {
	r.commands = append(r.commands, datagram)
	return nil
}

func TestDeviceRemoteIncentiveTableDeleteDispatch(t *testing.T) {
	local := &incomingCommandRecorder{}
	remote := NewDeviceRemote(local, "test", nil)

	for i, id := range []model.TariffIdType{0, 17} {
		message := incentiveTableDeleteMessage("write", "delete", "incentiveTableData", tariffSelector(id))
		counter, err := remote.HandleSpineMesssage(message)
		require.NoError(t, err)
		require.Equal(t, util.Ptr(model.MsgCounterType(1)), counter)

		require.Len(t, local.commands, i+1)
		command := local.commands[i].Payload.Cmd[0]
		require.NotNil(t, command.IncentiveTableData)
		_, deletion := command.ExtractFilter()
		require.NotNil(t, deletion)
		require.Equal(t, &model.IncentiveTableDataSelectorsType{
			Tariff: &model.TariffListDataSelectorsType{TariffId: util.Ptr(id)},
		}, deletion.IncentiveTableDataSelectors)
	}
	narrower := `"incentiveTableDataSelectors":{"tariff":{"tariffId":17},"incentiveSlot":{}}`
	counter, err := remote.HandleSpineMesssage(incentiveTableDeleteMessage("write", "delete", "incentiveTableData", narrower))
	require.Error(t, err)
	require.Nil(t, counter)
	require.Len(t, local.commands, 2)
}
