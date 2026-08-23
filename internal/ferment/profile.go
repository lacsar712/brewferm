package ferment

import (
	"time"

	"github.com/lacsar712/brewferm/internal/model"
)

type ProfilePoint struct {
	At      time.Time
	Celsius float64
	CO2PSI  float64
	Stage   model.StageID
}

type Profile struct {
	TankID model.TankID
	Points []ProfilePoint
}

func NewProfile(tank model.TankID) *Profile {
	return &Profile{TankID: tank}
}

func (p *Profile) Append(at time.Time, celsius, co2 float64, stage model.StageID) {
	p.Points = append(p.Points, ProfilePoint{At: at, Celsius: celsius, CO2PSI: co2, Stage: stage})
}

func (p *Profile) Latest() (ProfilePoint, bool) {
	if len(p.Points) == 0 {
		return ProfilePoint{}, false
	}
	return p.Points[len(p.Points)-1], true
}

func (p *Profile) AverageTemp(since time.Time) float64 {
	var sum float64
	var n int
	for _, pt := range p.Points {
		if pt.At.Before(since) {
			continue
		}
		sum += pt.Celsius
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}