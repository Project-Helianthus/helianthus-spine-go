package spine

import (
	"sync"
	"testing"
	"time"

	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
	"github.com/stretchr/testify/require"
)

type scopedBindingTestFeature struct {
	api.FeatureLocalInterface
}

func (scopedBindingTestFeature) BindingScope(client api.FeatureRemoteInterface) (string, bool) {
	switch client.Entity().EntityType() {
	case model.EntityTypeTypeCEM, model.EntityTypeTypeGridGuard:
		return string(client.Entity().EntityType()), true
	default:
		return "", false
	}
}

type bindingScopePeer struct {
	device *DeviceRemote
	entity *EntityRemote
	client *FeatureRemote
}

func makeBindingScopePeer(device api.DeviceLocalInterface, ski, address string, role model.EntityTypeType) bindingScopePeer {
	remote := NewDeviceRemote(device, ski, NewSender(&WriteMessageHandler{}))
	remote.address = util.Ptr(model.AddressDeviceType(address))
	entity := NewEntityRemote(remote, role, []model.AddressEntityType{1})
	remote.AddEntity(entity)
	client := NewFeatureRemote(1, entity, model.FeatureTypeTypeLoadControl, model.RoleTypeClient)
	entity.AddFeature(client)
	return bindingScopePeer{remote, entity, client}
}

func (p bindingScopePeer) bind(m api.BindingManagerInterface, server api.FeatureLocalInterface) error {
	return m.AddBinding(p.device, model.BindingManagementRequestCallType{
		ClientAddress: p.client.Address(), ServerAddress: server.Address(), ServerFeatureType: util.Ptr(server.Type()),
	})
}

func (p bindingScopePeer) unbind(m api.BindingManagerInterface, server api.FeatureLocalInterface) error {
	return m.RemoveBinding(model.BindingManagementDeleteCallType{
		ClientAddress: p.client.Address(), ServerAddress: server.Address(),
	}, p.device)
}

func TestIndependentServerBindingScopes(t *testing.T) {
	device := NewDeviceLocal("test", "test", "test", "test", "test-device", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	entity := NewEntityLocal(device, model.EntityTypeTypeEV, []model.AddressEntityType{1}, time.Second)
	device.AddEntity(entity)
	local := NewFeatureLocal(entity.NextFeatureId(), entity, model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	server := &scopedBindingTestFeature{local}
	entity.AddFeature(server)
	otherEntity := NewEntityLocal(device, model.EntityTypeTypeEV, []model.AddressEntityType{2}, time.Second)
	device.AddEntity(otherEntity)
	second := NewFeatureLocal(otherEntity.NextFeatureId(), otherEntity, model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	otherEntity.AddFeature(second)
	manager := device.BindingManager()
	cem := makeBindingScopePeer(device, "cem-ski", "cem", model.EntityTypeTypeCEM)
	guard := makeBindingScopePeer(device, "guard-ski", "guard", model.EntityTypeTypeGridGuard)
	duplicate := makeBindingScopePeer(device, "another-cem-ski", "another-cem", model.EntityTypeTypeCEM)
	unqualified := makeBindingScopePeer(device, "unqualified-ski", "unqualified", model.EntityTypeTypeEVSE)

	require.NoError(t, cem.bind(manager, server))
	require.NoError(t, guard.bind(manager, server))
	require.Error(t, duplicate.bind(manager, server))
	require.Error(t, cem.bind(manager, server))
	require.Error(t, unqualified.bind(manager, server))
	require.Len(t, manager.BindingsOnFeature(*server.Address()), 2)
	require.NoError(t, cem.bind(manager, second))
	require.Error(t, guard.bind(manager, second), "default feature still rejects a second binding")
	require.NoError(t, cem.unbind(manager, server))
	require.True(t, manager.HasLocalFeatureRemoteBinding(second.Address(), cem.client.Address()))
	require.True(t, manager.HasLocalFeatureRemoteBinding(server.Address(), guard.client.Address()))

	require.NoError(t, cem.bind(manager, server))
	manager.RemoveBindingsForDevice(guard.device)
	require.False(t, manager.HasLocalFeatureRemoteBinding(server.Address(), guard.client.Address()))
	require.True(t, manager.HasLocalFeatureRemoteBinding(server.Address(), cem.client.Address()))
	require.True(t, manager.HasLocalFeatureRemoteBinding(second.Address(), cem.client.Address()))
	require.NoError(t, guard.bind(manager, server))
	manager.RemoveBindingsForEntity(cem.entity)
	require.True(t, manager.HasLocalFeatureRemoteBinding(server.Address(), guard.client.Address()))
	require.Empty(t, manager.Bindings(cem.device))
}

func TestConcurrentServerBindingScopeAdmission(t *testing.T) {
	device := NewDeviceLocal("test", "test", "test", "test", "test-device", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
	entity := NewEntityLocal(device, model.EntityTypeTypeEV, []model.AddressEntityType{1}, time.Second)
	device.AddEntity(entity)
	server := &scopedBindingTestFeature{NewFeatureLocal(entity.NextFeatureId(), entity, model.FeatureTypeTypeLoadControl, model.RoleTypeServer)}
	entity.AddFeature(server)
	manager := device.BindingManager()
	peers := []bindingScopePeer{
		makeBindingScopePeer(device, "cem-ski", "cem", model.EntityTypeTypeCEM),
		makeBindingScopePeer(device, "guard-ski", "guard", model.EntityTypeTypeGridGuard),
		makeBindingScopePeer(device, "duplicate-ski", "duplicate", model.EntityTypeTypeCEM),
	}
	start := make(chan struct{})
	results := make(chan error, len(peers))
	var workers sync.WaitGroup
	for _, peer := range peers {
		workers.Add(1)
		go func(peer bindingScopePeer) {
			defer workers.Done()
			<-start
			results <- peer.bind(manager, server)
		}(peer)
	}
	close(start)
	workers.Wait()
	close(results)
	var admitted int
	for err := range results {
		if err == nil {
			admitted++
		}
	}
	require.Equal(t, 2, admitted)
	require.Len(t, manager.Bindings(peers[1].device), 1)
	require.Len(t, manager.BindingsOnFeature(*server.Address()), 2)
}
