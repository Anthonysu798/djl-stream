package indieauth

import (
	"encoding/json"
	"net/http"
	"net/url"

	ia "github.com/Anthonysu798/djl-stream/auth/indieauth"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// consentPage is where the admin answers a request. It is part of the admin, so
// it asks for the password first when needed.
const consentPage = "/admin/authorize/"

// HandleAuthEndpointGet passes a request from another website on to the
// consent page. Nothing is approved here, whoever the visitor is.
func (h *Handler) HandleAuthEndpointGet(w http.ResponseWriter, r *http.Request) {
	middleware.DisableCache(w)
	http.Redirect(w, r, consentPage+"?"+r.URL.RawQuery, http.StatusFound) //nolint:gosec // G710: always a page of this server
}

// AnswerAuthRequest takes the admin's answer from the consent page and returns
// where to send them next. It must stay behind RequireAdminAuth, which turns
// away requests made by other websites.
func (h *Handler) AnswerAuthRequest(w http.ResponseWriter, r *http.Request) {
	var answer struct {
		ClientID      string `json:"clientId"`
		RedirectURI   string `json:"redirectUri"`
		CodeChallenge string `json:"codeChallenge"`
		State         string `json:"state"`
		Me            string `json:"me"`
		Allow         bool   `json:"allow"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&answer); err != nil {
		webutils.WriteSimpleResponse(w, false, "unable to read the answer")
		return
	}
	if answer.CodeChallenge == "" || answer.State == "" {
		webutils.WriteSimpleResponse(w, false, "code_challenge and state are required")
		return
	}

	result := url.Values{"error": {"access_denied"}}
	if answer.Allow {
		request, err := h.indieAuth.StartServerAuth(answer.ClientID, answer.RedirectURI, answer.CodeChallenge, answer.State, answer.Me)
		if err != nil {
			webutils.WriteSimpleResponse(w, false, err.Error())
			return
		}
		result = url.Values{"code": {request.Code}}
	}

	redirect, err := ia.ServerAuthRedirect(answer.ClientID, answer.RedirectURI, answer.State, result)
	if err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}
	middleware.DisableCache(w)
	webutils.WriteResponse(w, map[string]string{"redirect": redirect})
}

func (h *Handler) HandleAuthEndpointPost(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	code := r.PostForm.Get("code")
	redirectURI := r.PostForm.Get("redirect_uri")
	clientID := r.PostForm.Get("client_id")
	codeVerifier := r.PostForm.Get("code_verifier")

	// If the server auth flow cannot be completed then return with specific
	// "invalid_client" error.
	response, err := h.indieAuth.CompleteServerAuth(code, redirectURI, clientID, codeVerifier)
	if err != nil {
		webutils.WriteResponse(w, ia.Response{
			Error:            "invalid_client",
			ErrorDescription: err.Error(),
		})
		return
	}

	webutils.WriteResponse(w, response)
}
