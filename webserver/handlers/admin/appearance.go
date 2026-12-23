package admin

import (
	"encoding/json"
	"net/http"

	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

// SetCustomColorVariableValues sets the custom color variables.
func (a *Admin) SetCustomColorVariableValues(w http.ResponseWriter, r *http.Request) {
	if !requirePOST(w, r) {
		return
	}

	decoder := json.NewDecoder(r.Body)
	var values generated.SetCustomColorVariableValuesJSONBody

	if err := decoder.Decode(&values); err != nil {
		webutils.WriteSimpleResponse(w, false, "unable to update appearance variable values")
		return
	}

	if values.Value == nil {
		webutils.WriteSimpleResponse(w, false, "value field is required")
		return
	}

	if err := a.configRepository.SetCustomColorVariableValues(*values.Value); err != nil {
		webutils.WriteSimpleResponse(w, false, err.Error())
		return
	}

	webutils.WriteSimpleResponse(w, true, "custom appearance variables updated")
}
