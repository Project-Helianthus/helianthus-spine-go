package spine

import (
	"testing"

	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/mocks"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/require"
)

func TestConnectedSubscriptionKeepsPeersWithEqualAddressesSeparate(t *testing.T) {
	device, entity := createLocalDeviceAndEntity(1)
	featureType := model.FeatureTypeTypeDeviceDiagnosis
	client := NewFeatureLocal(entity.NextFeatureId(), entity, featureType, model.RoleTypeClient)
	entity.AddFeature(client)
	addPeer := func(ski string) (api.FeatureRemoteInterface, *mocks.SenderInterface) {
		sender := mocks.NewSenderInterface(t)
		peer := createRemoteDevice(device, ski, sender)
		peer.address = util.Ptr(model.AddressDeviceType("shared"))
		_, feature := createRemoteEntityAndFeature(peer, 1, featureType, model.FunctionTypeDeviceDiagnosisStateData)
		device.AddRemoteDeviceForSki(ski, peer)
		return feature, sender
	}
	first, firstSender := addPeer("first")
	second, secondSender := addPeer("second")
	require.Equal(t, first.Address(), second.Address())

	subscribe := func(feature api.FeatureRemoteInterface, sender *mocks.SenderInterface) {
		sender.On("Subscribe", client.Address(), feature.Address(), featureType).
			Return(util.Ptr(model.MsgCounterType(1)), nil).Once()
		created, err := client.EnsureRemoteSubscription(feature)
		require.Nil(t, err)
		require.True(t, created)
	}
	subscribe(first, firstSender)
	subscribe(second, secondSender)

	device.RemoveRemoteDevice("first")
	created, err := client.EnsureRemoteSubscription(first)
	require.NotNil(t, err)
	require.False(t, created)
	created, err = client.EnsureRemoteSubscription(second)
	require.Nil(t, err)
	require.False(t, created)

	successor, successorSender := addPeer("first")
	subscribe(successor, successorSender)
	created, err = client.EnsureRemoteSubscription(first)
	require.NotNil(t, err)
	require.False(t, created)

	successorSender.On("Unsubscribe", client.Address(), successor.Address()).
		Return(util.Ptr(model.MsgCounterType(2)), nil).Once()
	secondSender.On("Unsubscribe", client.Address(), second.Address()).
		Return(util.Ptr(model.MsgCounterType(2)), nil).Once()
	client.RemoveAllRemoteSubscriptions()
	client.RemoveAllRemoteSubscriptions()
}
