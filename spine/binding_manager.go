package spine

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/ahmetb/go-linq/v3"
)

type BindingManager struct {
	localDevice api.DeviceLocalInterface

	bindingNum     uint64
	bindingEntries []*api.BindingEntry

	mux sync.Mutex
	// TODO: add persistence
}

func NewBindingManager(localDevice api.DeviceLocalInterface) *BindingManager {
	c := &BindingManager{
		bindingNum:  0,
		localDevice: localDevice,
	}

	return c
}

// is sent from the client (remote device) to the server (local device)
func (c *BindingManager) AddBinding(remoteDevice api.DeviceRemoteInterface, data model.BindingManagementRequestCallType) error {
	serverFeature := c.localDevice.FeatureByAddress(data.ServerAddress)
	if serverFeature == nil {
		return fmt.Errorf("server feature '%s' in local device '%s' not found", data.ServerAddress, *c.localDevice.Address())
	}
	if data.ServerFeatureType == nil {
		return errors.New("serverFeatureType is missing but required")
	}
	if err := c.checkRoleAndType(serverFeature, model.RoleTypeServer, *data.ServerFeatureType); err != nil {
		return err
	}

	clientFeature := remoteDevice.FeatureByAddress(data.ClientAddress)
	if clientFeature == nil {
		return fmt.Errorf("client feature '%s' in remote device '%s' not found", data.ClientAddress, *remoteDevice.Address())
	}
	if err := c.checkRoleAndType(clientFeature, model.RoleTypeClient, *data.ServerFeatureType); err != nil {
		return err
	}

	policy, scoped := serverFeature.(api.ServerBindingPolicy)
	var scope string
	if scoped {
		var admitted bool
		scope, admitted = policy.BindingScope(clientFeature)
		if !admitted || scope == "" {
			return errors.New("the client feature is not eligible for a binding scope")
		}
	}
	c.mux.Lock()
	defer c.mux.Unlock()

	for _, existing := range c.bindingEntries {
		if !reflect.DeepEqual(existing.ServerFeature.Address(), serverFeature.Address()) {
			continue
		}
		if !scoped {
			return errors.New("the server feature already has a binding")
		}
		if existing.Scope == scope || sameBindingClient(existing.ClientFeature, clientFeature) {
			return errors.New("the server feature binding scope is occupied")
		}
	}
	c.bindingEntries = append(c.bindingEntries, &api.BindingEntry{
		Id:            c.bindingId(),
		ServerFeature: serverFeature,
		ClientFeature: clientFeature,
		Scope:         scope,
	})

	payload := api.EventPayload{
		Ski:          remoteDevice.Ski(),
		EventType:    api.EventTypeBindingChange,
		ChangeType:   api.ElementChangeAdd,
		Data:         data,
		Device:       remoteDevice,
		Entity:       clientFeature.Entity(),
		Feature:      clientFeature,
		LocalFeature: serverFeature,
	}
	Events.Publish(payload)

	return nil
}

func (c *BindingManager) RemoveBinding(data model.BindingManagementDeleteCallType, remoteDevice api.DeviceRemoteInterface) error {
	clientFeature := remoteDevice.FeatureByAddress(data.ClientAddress)
	if clientFeature == nil {
		return fmt.Errorf("client feature '%s' in remote device '%s' not found", data.ClientAddress, *remoteDevice.Address())
	}

	serverFeature := c.localDevice.FeatureByAddress(data.ServerAddress)
	if serverFeature == nil {
		return fmt.Errorf("server feature '%s' in local device '%s' not found", data.ServerAddress, *c.localDevice.Address())
	}

	if err := c.checkRoleAndType(serverFeature, model.RoleTypeServer, serverFeature.Type()); err != nil {
		return err
	}

	c.mux.Lock()
	defer c.mux.Unlock()

	index := slices.IndexFunc(c.bindingEntries, func(item *api.BindingEntry) bool {
		return reflect.DeepEqual(item.ServerFeature.Address(), serverFeature.Address()) &&
			sameBindingClient(item.ClientFeature, clientFeature)
	})
	if index < 0 {
		return fmt.Errorf("the feature '%s' address has no binding", data.ClientAddress)
	}
	c.bindingEntries = slices.Delete(c.bindingEntries, index, index+1)

	payload := api.EventPayload{
		Ski:          remoteDevice.Ski(),
		EventType:    api.EventTypeBindingChange,
		ChangeType:   api.ElementChangeRemove,
		Data:         data,
		Device:       remoteDevice,
		Entity:       clientFeature.Entity(),
		Feature:      clientFeature,
		LocalFeature: serverFeature,
	}
	Events.Publish(payload)

	return nil
}

// Remove all existing bindings for a given remote device
func (c *BindingManager) RemoveBindingsForDevice(remoteDevice api.DeviceRemoteInterface) {
	if remoteDevice == nil {
		return
	}

	for _, entity := range remoteDevice.Entities() {
		c.RemoveBindingsForEntity(entity)
	}
}

// Remove all existing bindings for a given remote device entity
func (c *BindingManager) RemoveBindingsForEntity(remoteEntity api.EntityRemoteInterface) {
	if remoteEntity == nil {
		return
	}

	c.mux.Lock()
	defer c.mux.Unlock()

	var newBindingEntries []*api.BindingEntry
	for _, item := range c.bindingEntries {
		if item.ClientFeature.Device().Ski() != remoteEntity.Device().Ski() ||
			!reflect.DeepEqual(item.ClientFeature.Address().Entity, remoteEntity.Address().Entity) {
			newBindingEntries = append(newBindingEntries, item)
			continue
		}

		payload := api.EventPayload{
			Ski:          remoteEntity.Device().Ski(),
			EventType:    api.EventTypeBindingChange,
			ChangeType:   api.ElementChangeRemove,
			Device:       remoteEntity.Device(),
			Entity:       remoteEntity,
			Feature:      item.ClientFeature,
			LocalFeature: item.ServerFeature,
		}
		Events.Publish(payload)
	}

	c.bindingEntries = newBindingEntries
}

func sameBindingClient(a, b api.FeatureRemoteInterface) bool {
	return a.Device().Ski() == b.Device().Ski() && reflect.DeepEqual(a.Address(), b.Address())
}

func (c *BindingManager) Bindings(remoteDevice api.DeviceRemoteInterface) []*api.BindingEntry {
	var result []*api.BindingEntry

	c.mux.Lock()
	defer c.mux.Unlock()

	linq.From(c.bindingEntries).WhereT(func(s *api.BindingEntry) bool {
		return s.ClientFeature.Device().Ski() == remoteDevice.Ski()
	}).ToSlice(&result)

	return result
}

// checks if a remote address has a binding on the local feature
func (c *BindingManager) HasLocalFeatureRemoteBinding(localAddress, remoteAddress *model.FeatureAddressType) bool {
	bindings := c.BindingsOnFeature(*localAddress)

	for _, item := range bindings {
		if reflect.DeepEqual(item.ClientFeature.Address(), remoteAddress) {
			return true
		}
	}

	return false
}

func (c *BindingManager) BindingsOnFeature(featureAddress model.FeatureAddressType) []*api.BindingEntry {
	var result []*api.BindingEntry

	c.mux.Lock()
	defer c.mux.Unlock()

	linq.From(c.bindingEntries).WhereT(func(s *api.BindingEntry) bool {
		return reflect.DeepEqual(*s.ServerFeature.Address(), featureAddress)
	}).ToSlice(&result)

	return result
}

func (c *BindingManager) bindingId() uint64 {
	i := atomic.AddUint64(&c.bindingNum, 1)
	return i
}

func (c *BindingManager) checkRoleAndType(feature api.FeatureInterface, role model.RoleType, featureType model.FeatureTypeType) error {
	if feature.Role() != model.RoleTypeSpecial && feature.Role() != role {
		return fmt.Errorf("found feature %s is not matching required role %s", feature.Type(), role)
	}

	if feature.Type() != featureType && feature.Type() != model.FeatureTypeTypeGeneric {
		return fmt.Errorf("found feature %s is not matching required type %s", feature.Type(), featureType)
	}

	return nil
}
