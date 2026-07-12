package specs

import (
	"fmt"

	"github.com/RelOpsCorp/tracecomp_dataset/applications/hotel_reservation/workloadgen"
	"github.com/blueprint-uservices/blueprint/blueprint/pkg/wiring"
	hr "github.com/blueprint-uservices/blueprint/examples/dsb_hotel/workflow/hotelreservation"
	"github.com/blueprint-uservices/blueprint/plugins/goproc"
	"github.com/blueprint-uservices/blueprint/plugins/grpc"
	"github.com/blueprint-uservices/blueprint/plugins/http"
	"github.com/blueprint-uservices/blueprint/plugins/jaeger"
	"github.com/blueprint-uservices/blueprint/plugins/linuxcontainer"
	"github.com/blueprint-uservices/blueprint/plugins/memcached"
	"github.com/blueprint-uservices/blueprint/plugins/mongodb"
	"github.com/blueprint-uservices/blueprint/plugins/opentelemetry"
	"github.com/blueprint-uservices/blueprint/plugins/workflow"
	"github.com/blueprint-uservices/blueprint/plugins/workload"
)

func define_workflow(spec wiring.WiringSpec) ([]string, string, string) {
	var services []string

	// Define backends
	trace_collector := jaeger.Collector(spec, "jaeger")
	user_db := mongodb.Container(spec, "user_db")
	recommendations_db := mongodb.Container(spec, "recomd_db")
	reserv_db := mongodb.Container(spec, "reserv_db")
	geo_db := mongodb.Container(spec, "geo_db")
	rate_db := mongodb.Container(spec, "rate_db")
	profile_db := mongodb.Container(spec, "profile_db")

	reserv_cache := memcached.Container(spec, "reserv_cache")
	rate_cache := memcached.Container(spec, "rate_cache")
	profile_cache := memcached.Container(spec, "profile_cache")

	// Define internal services
	user_service := workflow.Service[hr.UserService](spec, "user_service", user_db)
	services = append(services, user_service)

	recomd_service := workflow.Service[hr.RecommendationService](spec, "recomd_service", recommendations_db)
	services = append(services, recomd_service)

	reserv_service := workflow.Service[hr.ReservationService](spec, "reserv_service", reserv_cache, reserv_db)
	services = append(services, reserv_service)

	geo_service := workflow.Service[hr.GeoService](spec, "geo_service", geo_db)
	services = append(services, geo_service)

	rate_service := workflow.Service[hr.RateService](spec, "rate_service", rate_cache, rate_db)
	services = append(services, rate_service)

	profile_service := workflow.Service[hr.ProfileService](spec, "profile_service", profile_cache, profile_db)
	services = append(services, profile_service)

	search_service := workflow.Service[hr.SearchService](spec, "search_service", geo_service, rate_service)
	services = append(services, search_service)

	frontend_service := workflow.Service[hr.FrontEndService](spec, "frontend_service", search_service, profile_service, recomd_service, user_service, reserv_service)
	services = append(services, frontend_service)

	return services, frontend_service, trace_collector
}

func apply_defaults(spec wiring.WiringSpec, allservices []string, frontend_service string, trace_collector string) []string {
	var cntrs []string
	for _, service := range allservices {
		if service == frontend_service {
			continue
		}
		procName := fmt.Sprintf("%s_process", service)
		cntrName := fmt.Sprintf("%s_container", service)

		opentelemetry.Instrument(spec, service, trace_collector)
		grpc.Deploy(spec, service)
		goproc.CreateProcess(spec, procName, service)
		linuxcontainer.CreateContainer(spec, cntrName, procName)

		cntrs = append(cntrs, cntrName)
	}

	// Add frontend service
	opentelemetry.InstrumentWithoutClientSpans(spec, frontend_service, trace_collector)
	http.Deploy(spec, frontend_service)
	proc_name := goproc.CreateProcess(spec, fmt.Sprintf("%s_process", frontend_service), frontend_service)
	cntr_name := linuxcontainer.CreateContainer(spec, fmt.Sprintf("%s_container", frontend_service), proc_name)
	cntrs = append(cntrs, cntr_name)

	wlgen := workload.Generator[workloadgen.ComplexWorkload](spec, "wlgen", frontend_service)
	cntrs = append(cntrs, wlgen)
	return cntrs
}
