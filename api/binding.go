package api

// ServerBindingPolicy optionally specifies independent binding scopes on a
// local server feature. A feature without a policy permits one binding.
// BindingScope returns a nonempty scope for an admitted client. The manager
// records that scope until the binding is removed and permits one client per
// scope. The policy must not call the
// binding manager or acquire locks that depend on the binding manager.
type ServerBindingPolicy interface {
	BindingScope(FeatureRemoteInterface) (scope string, admitted bool)
}

type BindingEntry struct {
	Id            uint64
	ServerFeature FeatureLocalInterface
	ClientFeature FeatureRemoteInterface
	Scope         string // Empty when the server does not opt in.
}
