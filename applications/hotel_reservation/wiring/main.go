package main

import (
	"github.com/RelOpsCorp/tracecomp_dataset/applications/hotel_reservation/wiring/specs"
	"github.com/blueprint-uservices/blueprint/plugins/cmdbuilder"
)

func main() {
	name := "Hotel"
	cmdbuilder.MakeAndExecute(
		name,
		specs.Original,
		specs.Modify,
		specs.NoTrace,
	)
}
