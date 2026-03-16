package specs

import (
	"github.com/blueprint-uservices/blueprint/blueprint/pkg/wiring"
	"github.com/blueprint-uservices/blueprint/plugins/cmdbuilder"
)

var Original = cmdbuilder.SpecOption{
	Name:        "original",
	Description: "Deploys the original configuration of the DeathStarBench-HotelReservation application",
	Build:       makeOriginalSpec,
}

func makeOriginalSpec(spec wiring.WiringSpec) ([]string, error) {
	allservices, frontend_service, trace_collector := define_workflow(spec)

	cntrs := apply_defaults(spec, allservices, frontend_service, trace_collector)

	return cntrs, nil
}
