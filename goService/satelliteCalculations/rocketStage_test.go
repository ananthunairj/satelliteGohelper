package satellitecalculations

import (
	"math"
	"testing"

	"github.com/Anandhu3301/satelliteGohelper/constants"
)

func TestAllVehicleTrajectoriesStayPositiveAndOrbital(t *testing.T) {
	vehicles := constants.GetAvailableVehicles()
	if len(vehicles) == 0 {
		t.Fatal("expected launch vehicles")
	}

	for _, v := range vehicles {
		pts := ComputeVehicleTrajectory(v.ID)
		if len(pts) == 0 {
			t.Fatalf("%s returned empty trajectory", v.ID)
		}

		for _, pt := range pts {
			if math.IsNaN(pt.PositionY) || math.IsInf(pt.PositionY, 0) {
				t.Fatalf("%s t=%.0f has invalid PositionY=%v", v.ID, pt.Time, pt.PositionY)
			}
			if pt.PositionY < 0 {
				t.Fatalf("%s t=%.0f dropped negative: PositionY=%.2f m", v.ID, pt.Time, pt.PositionY)
			}
		}

		last := pts[len(pts)-1]
		if last.PositionY < 100e3 {
			t.Fatalf("%s ended too low: PositionY=%.2f km", v.ID, last.PositionY/1000)
		}
		t.Logf("%s: steps=%d endAlt=%.1f km endDownrange=%.1f km endVel=%.2f km/s",
			v.ID, len(pts), last.PositionY/1000, last.PositionX/1000, last.Velocity/1000)
	}
}
