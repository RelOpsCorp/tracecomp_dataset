package specs

import (
	"github.com/RelOpsCorp/tracecomp_dataset/tracemodifier"
	"github.com/blueprint-uservices/blueprint/blueprint/pkg/wiring"
	"github.com/blueprint-uservices/blueprint/plugins/cmdbuilder"
)

var Modify = cmdbuilder.SpecOption{
	Name:        "modify",
	Description: "Modifies the original configuration of the system to change the traces structurally or temporally according to the -modify_config flag",
	Build:       makeModifySpec,
}

func makeModifySpec(spec wiring.WiringSpec) ([]string, error) {
	allservices, frontend_service, trace_collector := define_workflow(spec)

	err := tracemodifier.Modify(spec)
	if err != nil {
		return []string{}, err
	}

	cntrs := apply_defaults(spec, allservices, frontend_service, trace_collector)

	return cntrs, nil
}
