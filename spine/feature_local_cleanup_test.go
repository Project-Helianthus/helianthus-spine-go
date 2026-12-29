package spine

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/require"
)

func TestLocalFeatureConcurrentRemoteCleanup(t *testing.T) {
	for _, test := range []struct {
		name string
		add  func(*FeatureLocal, *model.FeatureAddressType) (*model.MsgCounterType, *model.ErrorType)
		has  func(*FeatureLocal, *model.FeatureAddressType) bool
	}{
		{"subscription", (*FeatureLocal).SubscribeToRemote, (*FeatureLocal).HasSubscriptionToRemote},
		{"binding", (*FeatureLocal).BindToRemote, (*FeatureLocal).HasBindingToRemote},
	} {
		t.Run(test.name, func(t *testing.T) {
			device, entity := createLocalDeviceAndEntity(1)
			retainedEntity := NewEntityLocal(device, model.EntityTypeTypeEVSE, []model.AddressEntityType{2}, time.Second)
			device.AddEntity(retainedEntity)
			featureType := model.FeatureTypeTypeDeviceClassification
			newClient := func(entity *EntityLocal) *FeatureLocal {
				client := NewFeatureLocal(entity.NextFeatureId(), entity, featureType, model.RoleTypeClient)
				entity.AddFeature(client)
				return client
			}
			client, retainedClient := newClient(entity), newClient(retainedEntity)

			writer := &cleanupPeerWriter{}
			peer := createRemoteDevice(device, "cleanup-peer", NewSender(writer))
			otherPeer := createRemoteDevice(device, "cleanup-other-peer", NewSender(writer))
			device.AddRemoteDeviceForSki(peer.Ski(), peer)
			device.AddRemoteDeviceForSki(otherPeer.Ski(), otherPeer)

			address := func(peer *DeviceRemote, entity model.AddressEntityType, feature model.AddressFeatureType) *model.FeatureAddressType {
				return &model.FeatureAddressType{
					Device: peer.Address(), Entity: []model.AddressEntityType{entity}, Feature: util.Ptr(feature),
				}
			}
			survivors := []*model.FeatureAddressType{
				address(peer, 2, 1),
				address(peer, 2, 2),
				address(otherPeer, 1, 1),
			}
			withdrawn := address(peer, 1, 1)
			remoteEntity := &model.EntityAddressType{Device: withdrawn.Device, Entity: withdrawn.Entity}
			addresses := append(survivors, withdrawn)
			for _, local := range []*FeatureLocal{client, retainedClient} {
				for _, remote := range addresses {
					_, err := test.add(local, remote)
					require.Nil(t, err)
					require.True(t, test.has(local, remote))
				}
			}
			writer.payloads = nil
			writer.onWrite = func() {
				// The transport can synchronously reenter cache cleanup.
				client.CleanRemoteEntityCaches(remoteEntity)
			}

			start := make(chan struct{})
			removed, cleaned := make(chan struct{}), make(chan struct{})
			go func() {
				defer close(removed)
				<-start
				device.RemoveEntity(entity)
			}()
			go func() {
				defer close(cleaned)
				<-start
				client.CleanRemoteEntityCaches(remoteEntity)
				retainedClient.CleanRemoteEntityCaches(remoteEntity)
			}()
			close(start)
			select {
			case <-removed:
			case <-time.After(5 * time.Second):
				t.Fatal("local removal stalled during remote cleanup or transport reentry")
			}
			<-cleaned

			require.Nil(t, device.Entity(entity.Address().Entity))
			require.Same(t, retainedEntity, device.Entity(retainedEntity.Address().Entity))
			for _, remote := range addresses {
				require.False(t, test.has(client, remote))
			}
			require.False(t, test.has(retainedClient, withdrawn))
			for _, remote := range survivors {
				require.True(t, test.has(retainedClient, remote))
			}

			var deleted []*model.FeatureAddressType
			for _, payload := range writer.payloads {
				var envelope model.Datagram
				require.NoError(t, json.Unmarshal(payload, &envelope))
				datagram := envelope.Datagram
				require.Equal(t, util.Ptr(model.CmdClassifierTypeCall), datagram.Header.CmdClassifier)
				require.Len(t, datagram.Payload.Cmd, 1)
				cmd := datagram.Payload.Cmd[0]
				var source, target *model.FeatureAddressType
				switch test.name {
				case "subscription":
					require.NotNil(t, cmd.NodeManagementSubscriptionDeleteCall)
					request := cmd.NodeManagementSubscriptionDeleteCall.SubscriptionDelete
					require.NotNil(t, request)
					source, target = request.ClientAddress, request.ServerAddress
				case "binding":
					require.NotNil(t, cmd.NodeManagementBindingDeleteCall)
					request := cmd.NodeManagementBindingDeleteCall.BindingDelete
					require.NotNil(t, request)
					source, target = request.ClientAddress, request.ServerAddress
				}
				require.Equal(t, client.Address(), source)
				require.NotNil(t, target)
				require.Equal(t, NodeManagementAddress(target.Device), datagram.Header.AddressDestination)
				deleted = append(deleted, target)
			}

			// A snapshot can include the withdrawn address only if it precedes cleanup.
			if len(deleted) == len(addresses) {
				require.Equal(t, addresses, deleted)
			} else {
				require.Equal(t, survivors, deleted)
			}
		})
	}
}

type cleanupPeerWriter struct {
	payloads [][]byte
	onWrite  func()
}

func (w *cleanupPeerWriter) WriteShipMessageWithPayload(payload []byte) {
	w.payloads = append(w.payloads, payload)
	if w.onWrite != nil {
		w.onWrite()
	}
}
