package recipe

import (
	"context"
	"testing"
	"time"

	"github.com/lacsar712/brewferm/internal/clock"
)

func TestCatalog(t *testing.T) {
	r, ok := Get("lager-standard")
	if !ok || len(r.Stages) != 3 {
		t.Fatal("lager missing")
	}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestStageAt(t *testing.T) {
	r, _ := Get("ale-fast")
	s, ok := r.StageAt(24 * time.Hour)
	if !ok || s.ID != "primary" {
		t.Fatal("stage at")
	}
}

func TestExecutor(t *testing.T) {
	r, _ := Get("lager-standard")
	clk := clock.NewProcessClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Hour)
	ex, err := NewExecutor(clk, r)
	if err != nil {
		t.Fatal(err)
	}
	stage, ok := ex.CurrentStage()
	if !ok || stage.ID != "primary" {
		t.Fatal(stage.ID)
	}
	ev, err := ex.EventForTransition(context.Background())
	if err != nil || ev != "pitch" {
		t.Fatalf("event %s %v", ev, err)
	}
}

func TestRegister(t *testing.T) {
	r := Recipe{ID: "test-recipe", Stages: []Stage{{ID: "s1", Duration: time.Hour}}}
	if err := Register(r); err != nil {
		t.Fatal(err)
	}
	got, ok := Get("test-recipe")
	if !ok || got.ID != "test-recipe" {
		t.Fatal("register failed")
	}
}

func TestRecipeDuration(t *testing.T) {
	r, _ := Get("lager-standard")
	if r.Duration() <= 0 {
		t.Fatal("duration")
	}
}

func TestListRecipes(t *testing.T) {
	all := List()
	if len(all) < 3 {
		t.Fatalf("expected catalog entries, got %d", len(all))
	}
}
