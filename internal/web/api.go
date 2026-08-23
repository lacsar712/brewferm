package web

import (
	"encoding/json"
	"net/http"
)

type API struct{ ctrl Controller }

func NewAPI(ctrl Controller) *API { return &API{ctrl: ctrl} }

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", a.handleHealth)
	mux.HandleFunc("/snapshot", a.handleSnapshot)
	mux.HandleFunc("/telemetry", a.handleTelemetry)
	mux.HandleFunc("/alarms", a.handleAlarms)
	mux.HandleFunc("/recipes", a.handleRecipes)
	return mux
}

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, map[string]string{"status": "ok", "tank": a.ctrl.TankID()})
}

func (a *API) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, a.ctrl.Snapshot())
}

func (a *API) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, a.ctrl.Telemetry())
}

func (a *API) handleAlarms(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, a.ctrl.Alarms())
}

func (a *API) handleRecipes(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, map[string]string{"default": a.ctrl.TankID()})
}

func jsonResponse(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
