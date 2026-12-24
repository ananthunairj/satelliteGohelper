package constants

import "github.com/Anandhu3301/satelliteGohelper/helpers"


type RocketComponentMap map[helpers.StageType]map[helpers.RocketComponents]float64


const (
	G0      = 9.81
	sizeIsp = 3
	Cd      = 0.5   //drag coeefficient
	Rho0    = 1.225 //air density
	H       = 8500  //height for atmosphere(m)

)
const (
	Thrust helpers.RocketComponents = iota + 1
	Isp
	DryMass
	Fuel
	Burntime
	Diameter
)
const (
	StageOne   helpers.StageType = "booster"
	StageTwo   helpers.StageType = "propellant"
	StageThree helpers.StageType = "cryogenic"
)

var rocketData RocketComponentMap = RocketComponentMap{
	StageOne: {
		Thrust:   5150e3 * 2,
		Isp:      274,
		DryMass:  62e3 * 2,
		Fuel:     205e3 * 2,
		Burntime: 133,
		Diameter: 5,
	},
	StageTwo: {
		Thrust:   1588e3 ,
		Isp:      281,
		DryMass:  9e3,
		Fuel:     116e3,
		Burntime: 203,
		Diameter: 4,
	},
	StageThree: {
		Thrust:   186360,
		Isp:      434,
		DryMass:  5e3,
		Fuel:     28e3,
		Burntime: 637,
		Diameter: 4,
	},
}

func RocketDataSelector(stageChecker helpers.RocketDataFetcher) float64 {
	 return rocketData[stageChecker.Stage][stageChecker.RocketDataSpecific]
}

func GetAllRocketData() [][]float64 {
	var alldata [][]float64
	stageOrder := [3]helpers.StageType{StageOne, StageTwo, StageThree}
	for _, stage := range stageOrder {
		component := rocketData[stage]
		stageData := []float64{
			component[Thrust],
			component[Isp],
			component[DryMass],
			component[Fuel],
			component[Burntime],
			component[Diameter],
		}
		alldata = append(alldata, stageData)
	}
	return alldata
}

type StageSummary struct {
	Stage    string  `json:"stage"`
	ThrustN  float64 `json:"thrustN"`
	IspS     float64 `json:"ispS"`
	DryMass  float64 `json:"dryMassKg"`
	FuelMass float64 `json:"fuelMassKg"`
	BurnTime float64 `json:"burnTimeS"`
	Diameter float64 `json:"diameterM"`
}

type LaunchVehicleSpec struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Agency      string             `json:"agency"`
	TargetOrbit string             `json:"targetOrbit"`
	Stages      RocketComponentMap `json:"-"`
	StageSpecs  []StageSummary     `json:"stages"`
}

var launchVehicles = map[string]LaunchVehicleSpec{
	"gslv-mk3": {
		ID:          "gslv-mk3",
		Name:        "GSLV Mk III (LVM3)",
		Agency:      "ISRO",
		TargetOrbit: "GTO / Lunar",
		Stages:      rocketData,
	},
	"gslv-mk2": {
		ID:          "gslv-mk2",
		Name:        "GSLV Mk II",
		Agency:      "ISRO",
		TargetOrbit: "GTO / LEO",
		Stages: RocketComponentMap{
			StageOne: {
				Thrust:   4846.9e3 + 760e3*4,
				Isp:      250,
				DryMass:  28300 + 5500*4,
				Fuel:     138200 + 42700*4,
				Burntime: 100,
				Diameter: 2.8,
			},
			StageTwo: {
				Thrust:   846.8e3,
				Isp:      295,
				DryMass:  5500,
				Fuel:     39500,
				Burntime: 139,
				Diameter: 2.8,
			},
			StageThree: {
				Thrust:   75e3,
				Isp:      454,
				DryMass:  2100,
				Fuel:     14900,
				Burntime: 720,
				Diameter: 2.8,
			},
		},
	},
	"pslv-xl": {
		ID:          "pslv-xl",
		Name:        "PSLV-XL",
		Agency:      "ISRO",
		TargetOrbit: "SSO / LEO",
		Stages: RocketComponentMap{
			StageOne: {
				Thrust:   4800e3 + 719e3*6,
				Isp:      262,
				DryMass:  30000 + 1800*6,
				Fuel:     139000 + 12000*6,
				Burntime: 105,
				Diameter: 2.8,
			},
			StageTwo: {
				Thrust:   799e3,
				Isp:      293,
				DryMass:  5300,
				Fuel:     41500,
				Burntime: 150,
				Diameter: 2.8,
			},
			StageThree: {
				Thrust:   240e3,
				Isp:      295,
				DryMass:  1100,
				Fuel:     7600,
				Burntime: 83,
				Diameter: 2.0,
			},
		},
	},
	"falcon-9": {
		ID:          "falcon-9",
		Name:        "Falcon 9 Block 5",
		Agency:      "SpaceX",
		TargetOrbit: "LEO / GTO",
		Stages: RocketComponentMap{
			StageOne: {
				Thrust:   7607e3,
				Isp:      283,
				DryMass:  25600,
				Fuel:     395700,
				Burntime: 162,
				Diameter: 3.66,
			},
			StageTwo: {
				Thrust:   981e3,
				Isp:      348,
				DryMass:  4500,
				Fuel:     92670,
				Burntime: 397,
				Diameter: 3.66,
			},
			StageThree: {
				Thrust:   0,
				Isp:      1,
				DryMass:  0,
				Fuel:     0,
				Burntime: 0,
				Diameter: 3.66,
			},
		},
	},
	"saturn-v": {
		ID:          "saturn-v",
		Name:        "Saturn V",
		Agency:      "NASA",
		TargetOrbit: "TLI / LEO",
		Stages: RocketComponentMap{
			StageOne: {
				Thrust:   34020e3,
				Isp:      263,
				DryMass:  130000,
				Fuel:     2150000,
				Burntime: 168,
				Diameter: 10.1,
			},
			StageTwo: {
				Thrust:   5141e3,
				Isp:      421,
				DryMass:  40100,
				Fuel:     456100,
				Burntime: 360,
				Diameter: 10.1,
			},
			StageThree: {
				Thrust:   1033.1e3,
				Isp:      421,
				DryMass:  13500,
				Fuel:     109500,
				Burntime: 500,
				Diameter: 6.6,
			},
		},
	},
	"ariane-5": {
		ID:          "ariane-5",
		Name:        "Ariane 5 ECA",
		Agency:      "ESA / Arianespace",
		TargetOrbit: "GTO",
		Stages: RocketComponentMap{
			StageOne: {
				Thrust:   7080e3 * 2,
				Isp:      275,
				DryMass:  33000 * 2,
				Fuel:     240000 * 2,
				Burntime: 140,
				Diameter: 5.4,
			},
			StageTwo: {
				Thrust:   1390e3,
				Isp:      432,
				DryMass:  14700,
				Fuel:     170000,
				Burntime: 540,
				Diameter: 5.4,
			},
			StageThree: {
				Thrust:   64.8e3,
				Isp:      444.6,
				DryMass:  4540,
				Fuel:     14900,
				Burntime: 945,
				Diameter: 5.4,
			},
		},
	},
}

var vehicleOrder = []string{"gslv-mk3", "gslv-mk2", "pslv-xl", "falcon-9", "saturn-v", "ariane-5"}

func GetRocketDataByVehicle(vehicleID string) [][]float64 {
	spec, ok := launchVehicles[vehicleID]
	if !ok {
		spec = launchVehicles["gslv-mk3"]
	}
	var alldata [][]float64
	stageOrder := [3]helpers.StageType{StageOne, StageTwo, StageThree}
	for _, stage := range stageOrder {
		component := spec.Stages[stage]
		stageData := []float64{
			component[Thrust],
			component[Isp],
			component[DryMass],
			component[Fuel],
			component[Burntime],
			component[Diameter],
		}
		alldata = append(alldata, stageData)
	}
	return alldata
}

func GetAvailableVehicles() []LaunchVehicleSpec {
	stageOrder := [3]helpers.StageType{StageOne, StageTwo, StageThree}
	vehicles := make([]LaunchVehicleSpec, 0, len(vehicleOrder))
	for _, id := range vehicleOrder {
		spec := launchVehicles[id]
		stages := make([]StageSummary, 0, len(stageOrder))
		for _, stage := range stageOrder {
			c := spec.Stages[stage]
			stages = append(stages, StageSummary{
				Stage:    string(stage),
				ThrustN:  c[Thrust],
				IspS:     c[Isp],
				DryMass:  c[DryMass],
				FuelMass: c[Fuel],
				BurnTime: c[Burntime],
				Diameter: c[Diameter],
			})
		}
		spec.StageSpecs = stages
		vehicles = append(vehicles, spec)
	}
	return vehicles
}
