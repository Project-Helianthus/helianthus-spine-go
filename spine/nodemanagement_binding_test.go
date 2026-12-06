package spine

import (
	"testing"

	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/require"
)

func TestNodeManagementBindingDataRead(t *testing.T) {
	const featureType = model.FeatureTypeTypeLoadControl
	local, entity := createLocalDeviceAndEntity(1)
	_, server := createLocalFeatures(entity, featureType, "")
	writer := &WriteMessageHandler{}
	owner := createRemoteDevice(local, "binding-owner", NewSender(writer))
	client, _ := createRemoteEntityAndFeature(owner, 2, featureType, "")

	request := NewNodeManagementBindingRequestCallType(client.Address(), server.Address(), featureType)
	require.NoError(t, local.BindingManager().AddBinding(owner, *request.BindingRequest))
	cmd := model.CmdType{NodeManagementBindingData: &model.NodeManagementBindingDataType{}}

	t.Run("owner", func(t *testing.T) {
		reply := exchangeNodeManagementList(t, local, owner, writer, cmd, model.CmdClassifierTypeRead, model.CmdClassifierTypeReply)
		require.Nil(t, reply.ResultData)
		require.NotNil(t, reply.NodeManagementBindingData)
		entries := reply.NodeManagementBindingData.BindingEntry
		require.Len(t, entries, 1)
		require.Equal(t, server.Address(), entries[0].ServerAddress)
		require.Equal(t, client.Address(), entries[0].ClientAddress)
	})

	t.Run("other peer", func(t *testing.T) {
		otherWriter := &WriteMessageHandler{}
		other := createRemoteDevice(local, "binding-other", NewSender(otherWriter))
		reply := exchangeNodeManagementList(t, local, other, otherWriter, cmd, model.CmdClassifierTypeRead, model.CmdClassifierTypeReply)
		require.Nil(t, reply.ResultData)
		require.NotNil(t, reply.NodeManagementBindingData)
		require.Empty(t, reply.NodeManagementBindingData.BindingEntry)
	})

	t.Run("unsupported classifier", func(t *testing.T) {
		result := exchangeNodeManagementList(t, local, owner, writer, cmd, model.CmdClassifierTypeReply, model.CmdClassifierTypeResult)
		require.Nil(t, result.NodeManagementBindingData)
		require.NotNil(t, result.ResultData)
		require.Equal(t, util.Ptr(model.ErrorNumberTypeGeneralError), result.ResultData.ErrorNumber)
	})
}
