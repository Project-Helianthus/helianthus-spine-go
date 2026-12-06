package spine

import (
	"encoding/json"
	"testing"

	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/require"
)

func TestNodeManagementSubscriptionDataRead(t *testing.T) {
	const featureType = model.FeatureTypeTypeDeviceClassification
	local, entity := createLocalDeviceAndEntity(1)
	_, server := createLocalFeatures(entity, featureType, "")
	writer := &WriteMessageHandler{}
	owner := createRemoteDevice(local, "subscription-owner", NewSender(writer))
	client, _ := createRemoteEntityAndFeature(owner, 2, featureType, "")

	request := NewNodeManagementSubscriptionRequestCallType(client.Address(), server.Address(), featureType)
	require.NoError(t, local.SubscriptionManager().AddSubscription(owner, *request.SubscriptionRequest))
	cmd := model.CmdType{NodeManagementSubscriptionData: &model.NodeManagementSubscriptionDataType{}}

	t.Run("owner", func(t *testing.T) {
		reply := exchangeNodeManagementList(t, local, owner, writer, cmd, model.CmdClassifierTypeRead, model.CmdClassifierTypeReply)
		require.Nil(t, reply.ResultData)
		require.NotNil(t, reply.NodeManagementSubscriptionData)
		entries := reply.NodeManagementSubscriptionData.SubscriptionEntry
		require.Len(t, entries, 1)
		require.Equal(t, server.Address(), entries[0].ServerAddress)
		require.Equal(t, client.Address(), entries[0].ClientAddress)
	})

	t.Run("other peer", func(t *testing.T) {
		otherWriter := &WriteMessageHandler{}
		other := createRemoteDevice(local, "subscription-other", NewSender(otherWriter))
		reply := exchangeNodeManagementList(t, local, other, otherWriter, cmd, model.CmdClassifierTypeRead, model.CmdClassifierTypeReply)
		require.Nil(t, reply.ResultData)
		require.NotNil(t, reply.NodeManagementSubscriptionData)
		require.Empty(t, reply.NodeManagementSubscriptionData.SubscriptionEntry)
	})

	t.Run("unsupported classifier", func(t *testing.T) {
		result := exchangeNodeManagementList(t, local, owner, writer, cmd, model.CmdClassifierTypeReply, model.CmdClassifierTypeResult)
		require.Nil(t, result.NodeManagementSubscriptionData)
		require.NotNil(t, result.ResultData)
		require.Equal(t, util.Ptr(model.ErrorNumberTypeGeneralError), result.ResultData.ErrorNumber)
	})
}

func exchangeNodeManagementList(t *testing.T, local *DeviceLocal, remote *DeviceRemote, writer *WriteMessageHandler, cmd model.CmdType, requestClassifier, responseClassifier model.CmdClassifierType) model.CmdType {
	t.Helper()

	source := NodeManagementAddress(remote.Address())
	destination := local.NodeManagement().Address()
	before := len(writer.sentMessages)
	counter := util.Ptr(model.MsgCounterType(42 + before))
	var reference *model.MsgCounterType
	if requestClassifier == model.CmdClassifierTypeReply {
		reference = util.Ptr(model.MsgCounterType(41))
	}
	request, err := json.Marshal(model.Datagram{Datagram: model.DatagramType{
		Header: model.HeaderType{
			SpecificationVersion: &SpecificationVersion,
			AddressSource:        source,
			AddressDestination:   destination,
			MsgCounter:           counter,
			MsgCounterReference:  reference,
			CmdClassifier:        &requestClassifier,
		},
		Payload: model.PayloadType{Cmd: []model.CmdType{cmd}},
	}})
	require.NoError(t, err)

	_, err = remote.HandleSpineMesssage(request)
	require.NoError(t, err)
	require.Len(t, writer.sentMessages[before:], 1)

	var response model.Datagram
	require.NoError(t, json.Unmarshal(writer.LastMessage(), &response))
	require.Equal(t, &responseClassifier, response.Datagram.Header.CmdClassifier)
	require.Equal(t, source, response.Datagram.Header.AddressDestination)
	require.Equal(t, counter, response.Datagram.Header.MsgCounterReference)
	require.Len(t, response.Datagram.Payload.Cmd, 1)
	return response.Datagram.Payload.Cmd[0]
}
