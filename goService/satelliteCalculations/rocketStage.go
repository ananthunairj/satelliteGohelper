package satellitecalculations

import (
	"encoding/json"
	"log"
	"math"
	"time"

	"github.com/Anandhu3301/satelliteGohelper/constants"
	"github.com/Anandhu3301/satelliteGohelper/helpers"
	"github.com/Anandhu3301/satelliteGohelper/internal"
	"github.com/gorilla/websocket"
)

// func velocityCalculator(velocityStruct helpers.DragForceStruct[float64]) float64 {
// 	var vx float64 = velocityStruct.VelocityX
// 	var vy float64 = velocityStruct.VelocityY
// 	var velocity float64 = math.Sqrt(math.Pow(vx, 2) + math.Pow(vy, 2))
// 	return helpers.RoundFloatNumbers(velocity, 4)
// }

func ThrustCalculator(thrust float64, angle float64) (helpers.TwoDContainer[float64], error) {
	rad := angle * math.Pi / 180.0
	return helpers.TwoDContainer[float64]{
		XAxis: math.Cos(rad) * thrust,
		YAxis: math.Sin(rad) * thrust,
	}, nil
}

func FuelBurnRate(isp float64, thrust float64) (float64, error) {
	return helpers.RoundFloatNumbers(thrust/(isp*constants.G0), 2), nil
}

func RemainingMassCalculator(massvalue float64, fuelburnrate float64) (float64,error) {
	var activeMass float64 = float64(massvalue)
	var remainingmass float64 = helpers.RoundFloatNumbers(activeMass-fuelburnrate, 2)
	return remainingmass,nil
}

func StimulationCalculation(ws *websocket.Conn) {
	StimulationCalculationByVehicle(ws, "gslv-mk3")
}

// ComputeVehicleTrajectory simulates all stages of the selected launch vehicle and returns per-second telemetry.
func ComputeVehicleTrajectory(vehicleID string) []helpers.RocketPositionResult {
	rocketData := constants.GetRocketDataByVehicle(vehicleID)
	mass := make([]float64, len(rocketData))
	for idx := 0; idx < len(rocketData); idx++ {
		total := 0.0
		for j := idx; j < len(rocketData); j++ {
			total += rocketData[j][2] + rocketData[j][3]
		}
		mass[idx] = total
	}

	results := make([]helpers.RocketPositionResult, 0, 1200)
	timeCounter := 1
	x, y := 0.0, 0.0
	vx, vy := 0.0, 0.0
	v := 0.0

	for i := 0; i < len(rocketData); i++ {
		burnTime := uint(0)
		fuelBurned, _ := FuelBurnRate(rocketData[i][1], rocketData[i][0])
		stageEndMass := mass[i] - rocketData[i][3]
		dragForce := helpers.DragForceStruct[float64]{Diameter: rocketData[i][5]}

		for rocketData[i][4] > float64(burnTime) && mass[i] > stageEndMass+0.01 {
			dragForce.VelocityX, dragForce.VelocityY = vx, vy
			dragForce.Height, dragForce.Velocity = y, v

			dragResult, _ := internal.DragForceCalculator(dragForce)
			angle := helpers.InterPolatePitch(float64(timeCounter))
			thrustResult, _ := ThrustCalculator(rocketData[i][0], angle)
			stepBurn := math.Min(fuelBurned, mass[i]-stageEndMass)
			mass[i], _ = RemainingMassCalculator(mass[i], stepBurn)

			params := helpers.RocketPositionParameter[float64]{
				ThrustX:   thrustResult.XAxis,
				ThrustY:   thrustResult.YAxis,
				VelocityX: vx,
				VelocityY: vy,
				PositionX: x,
				PositionY: y,
				DragX:     dragResult.DragX,
				DragY:     dragResult.DragY,
				Mass:      mass[i],
			}

			result, _ := internal.RocketPositionCalculator(params)
			result.Angle = angle
			result.Time = float64(timeCounter)
			result.Stage = i + 1
			results = append(results, result)

			x, y = result.PositionX, result.PositionY
			vx, vy = result.VelocityX, result.VelocityY
			v = result.Velocity

			timeCounter++
			burnTime++
		}
	}

	return results
}

func StimulationCalculationByVehicle(ws *websocket.Conn, vehicleID string) {
	trajectory := ComputeVehicleTrajectory(vehicleID)
	packetCount := 0

	for _, result := range trajectory {
		packetCount++
		if packetCount%50 == 0 {
			time.Sleep(5 * time.Millisecond)
		}

		msg := helpers.StimulationResult{Data: result, Count: packetCount, Flag: true}
		data, _ := json.Marshal(msg)
		if err := ws.WriteMessage(websocket.BinaryMessage, data); err != nil {
			log.Println("WebSocket write error:", err)
			return
		}
	}

	finalPacket := helpers.StimulationResult{Data: helpers.RocketPositionResult{}, Flag: false}
	finalData, _ := json.Marshal(finalPacket)
	if err := ws.WriteMessage(websocket.BinaryMessage, finalData); err != nil {
		log.Println("Error sending termination packet:", err)
		return
	}

	_, message, err := ws.ReadMessage()
	if err != nil {
		log.Println("Error waiting for client ACK:", err)
	} else if string(message) == "ACK" {
		log.Println("Client acknowledged receipt of all packets.")
	}
	ws.Close() // Clean close
	log.Printf("Final termination packet sent. Total packets sent: %d\n", packetCount)
}
