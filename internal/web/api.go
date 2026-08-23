package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/lacsar712/brewferm/internal/model"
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
	mux.HandleFunc("/temp/band", a.handleTempBand)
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

func (a *API) handleTempBand(w http.ResponseWriter, r *http.Request) {
	if err := a.ctrl.CheckTempBand(a.ctrl.Telemetry()["target_c"].(float64) + 20); err != nil {
		body := map[string]string{"error": "update failed"}
		if code, ok := classifyTempError(err); ok {
			body["category"] = code
			body["detail"] = "temperature out of band"
		}
		jsonResponse(w, http.StatusConflict, body)
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"status": "ok"})
}

func classifyTempError(err error) (string, bool) {
	if errors.Is(err, model.ErrTempOutOfBand) {
		return "temp_out_of_band", true
	}
	return "", false
}

func jsonResponse(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
