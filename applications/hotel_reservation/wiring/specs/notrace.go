package specs

import (
	"fmt"

	"github.com/RelOpsCorp/tracecomp_dataset/applications/hotel_reservation/workloadgen"
	"github.com/blueprint-uservices/blueprint/blueprint/pkg/wiring"
	"github.com/blueprint-uservices/blueprint/plugins/cmdbuilder"
	"github.com/blueprint-uservices/blueprint/plugins/goproc"
	"github.com/blueprint-uservices/blueprint/plugins/grpc"
	"github.com/blueprint-uservices/blueprint/plugins/http"
	"github.com/blueprint-uservices/blueprint/plugins/linuxcontainer"
	"github.com/blueprint-uservices/blueprint/plugins/workload"
)

var NoTrace = cmdbuilder.SpecOption{
	Name:        "notrace",
	Description: "Deploys the HotelReservation application with no tracing",
	Build:       makeNoTracingSpec,
}

func makeNoTracingSpec(spec wiring.WiringSpec) ([]string, error) {
	allservices, frontend_service, _ := define_workflow(spec)

	var cntrs []string
	for _, service := range allservices {
		if service == frontend_service {
			continue
		}
		procName := fmt.Sprintf("%s_process", service)
		cntrName := fmt.Sprintf("%s_container", service)

		grpc.Deploy(spec, service)
		goproc.CreateProcess(spec, procName, service)
		linuxcontainer.CreateContainer(spec, cntrName, procName)

		cntrs = append(cntrs, cntrName)
	}

	// Add frontend service
	http.Deploy(spec, frontend_service)
	proc_name := goproc.CreateProcess(spec, fmt.Sprintf("%s_process", frontend_service), frontend_service)
	cntr_name := linuxcontainer.CreateContainer(spec, fmt.Sprintf("%s_container", frontend_service), proc_name)
	cntrs = append(cntrs, cntr_name)

	wlgen := workload.Generator[workloadgen.ComplexWorkload](spec, "wlgen", frontend_service)
	cntrs = append(cntrs, wlgen)
	return cntrs, nil
}
