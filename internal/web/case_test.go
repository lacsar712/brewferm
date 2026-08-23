package web_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lacsar712/brewferm/internal/app"
	"github.com/lacsar712/brewferm/internal/config"
	"github.com/lacsar712/brewferm/internal/web"
)

func TestCase(t *testing.T) {
	a, err := app.New(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	api := web.NewAPI(a)
	req := httptest.NewRequest(http.MethodGet, "/temp/band", nil)
	rec := httptest.NewRecorder()
	api.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "temp_out_of_band" {
		t.Fatalf("expected temp_out_of_band code, got %q", body.Error)
	}
}
