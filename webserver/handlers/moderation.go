package handlers

import (
	"net/http"

	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

func (s *ServerInterfaceImpl) GetUserDetails(w http.ResponseWriter, r *http.Request, userId string, params generated.GetUserDetailsParams) {
	s.h.middleware.RequireUserModerationScopeAccesstoken(s.h.moderation.GetUserDetails)(w, r)
}

func (s *ServerInterfaceImpl) GetUserTimeout(w http.ResponseWriter, r *http.Request, userId string, params generated.GetUserTimeoutParams) {
	s.h.middleware.RequireUserModerationScopeAccesstoken(func(w http.ResponseWriter, r *http.Request) {
		s.h.moderation.GetUserTimeout(userId, w)
	})(w, r)
}
