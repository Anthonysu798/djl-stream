package middleware

import (
	"sync"

	"github.com/Anthonysu798/djl-stream/persistence/authrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
)

// Middleware bundles the dependencies needed by the HTTP middleware
// helpers in this package (admin basic-auth, external-API token auth,
// user-access-token auth, federation gating, etc.). Construct once in
// main() and inject into the components that wire HTTP routes.
type Middleware struct {
	configRepository configrepository.ConfigRepository
	authRepository   authrepository.AuthRepository
	userRepository   userrepository.UserRepository
	// adminSessions holds the sessions of browsers signed in to the admin.
	adminSessions *adminSessionStore
	// guesses limits how often somebody can try the admin password.
	guesses *passwordGuard
	// passwordChange is held while the admin password is being changed.
	passwordChange sync.Mutex
}

// Deps lists the services *Middleware consumes.
type Deps struct {
	ConfigRepository configrepository.ConfigRepository
	AuthRepository   authrepository.AuthRepository
	UserRepository   userrepository.UserRepository
}

// New constructs a *Middleware.
func New(deps Deps) *Middleware {
	return &Middleware{
		configRepository: deps.ConfigRepository,
		authRepository:   deps.AuthRepository,
		userRepository:   deps.UserRepository,
		adminSessions:    newAdminSessionStore(),
		guesses:          newPasswordGuard(),
	}
}
