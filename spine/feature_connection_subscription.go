package spine

import (
	"reflect"
	"slices"

	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
)

type connectionSubscription struct {
	peer    api.DeviceRemoteInterface
	address *model.FeatureAddressType
}

var _ api.ConnectedSubscriptionClient = (*FeatureLocal)(nil)

// EnsureRemoteSubscription sends only on the selected remote feature's current
// connection and records the subscription separately from address-only calls.
func (r *FeatureLocal) EnsureRemoteSubscription(remote api.FeatureRemoteInterface) (bool, *model.ErrorType) {
	if remote == nil || remote.Role() != model.RoleTypeServer || r.Role() == model.RoleTypeServer {
		return false, model.NewErrorTypeFromString("subscription requires a remote server and a local client")
	}
	peer, address := remote.Device(), remote.Address()
	if peer == nil || address == nil || address.Device == nil {
		return false, model.NewErrorTypeFromString("remote subscription address is unavailable")
	}

	r.connectionSubscriptionMu.Lock()
	defer r.connectionSubscriptionMu.Unlock()
	if r.Device().RemoteDeviceForSki(peer.Ski()) != peer {
		return false, model.NewErrorTypeFromString("remote subscription connection is no longer current")
	}
	for _, existing := range r.connectionSubscriptions {
		if existing.peer == peer && reflect.DeepEqual(existing.address, address) {
			return false, nil
		}
	}
	if _, err := peer.Sender().Subscribe(r.Address(), address, r.ftype); err != nil {
		return false, model.NewErrorTypeFromString(err.Error())
	}
	r.connectionSubscriptions = append(r.connectionSubscriptions, connectionSubscription{peer: peer, address: address})
	return true, nil
}

func (r *FeatureLocal) forgetConnectionSubscriptions(peer api.DeviceRemoteInterface, entity []model.AddressEntityType) {
	r.connectionSubscriptionMu.Lock()
	defer r.connectionSubscriptionMu.Unlock()
	r.connectionSubscriptions = slices.DeleteFunc(r.connectionSubscriptions, func(subscription connectionSubscription) bool {
		return subscription.peer == peer && (entity == nil || slices.Equal(entity, subscription.address.Entity))
	})
}

func (r *FeatureLocal) removeConnectionSubscriptions() {
	r.connectionSubscriptionMu.Lock()
	defer r.connectionSubscriptionMu.Unlock()
	for _, subscription := range r.connectionSubscriptions {
		if r.Device().RemoteDeviceForSki(subscription.peer.Ski()) == subscription.peer {
			_, _ = subscription.peer.Sender().Unsubscribe(r.Address(), subscription.address)
		}
	}
	r.connectionSubscriptions = nil
}
