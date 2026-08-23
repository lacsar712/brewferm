package model

import "testing"

func TestGlycolSetpointWithin(t *testing.T) {
	sp := GlycolSetpoint{LitersPerMinute: 100, TolerancePct: 5}
	if !sp.Within(102) {
		t.Fatal("expected within")
	}
	if sp.Within(200) {
		t.Fatal("expected outside")
	}
}

func TestFermentScheduleClone(t *testing.T) {
	s := FermentSchedule{ID: "sch-1", Version: 2, Entries: []FermentScheduleEntry{{ID: "e1"}}}
	c := s.Clone()
	if c.ID != s.ID || len(c.Entries) != 1 {
		t.Fatal("clone mismatch")
	}
	c.Entries[0].ID = "changed"
	if s.Entries[0].ID == "changed" {
		t.Fatal("clone not deep")
	}
}

func TestParseTankID(t *testing.T) {
	if _, err := ParseTankID(""); err == nil {
		t.Fatal("expected error")
	}
	id, err := ParseTankID("FV-01")
	if err != nil || id != "FV-01" {
		t.Fatalf("got %v %v", id, err)
	}
}