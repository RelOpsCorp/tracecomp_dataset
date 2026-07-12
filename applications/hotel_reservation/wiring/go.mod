module github.com/RelOpsCorp/tracecomp_dataset/applications/hotel_reservation/wiring

go 1.26

require github.com/RelOpsCorp/tracecomp_dataset/applications/hotel_reservation/workloadgen v0.0.0

require github.com/RelOpsCorp/tracecomp_dataset/tracemodifier v0.0.0

require (
	github.com/blueprint-uservices/blueprint/blueprint v0.0.0-20260621220031-8ce9074a5ddc
	github.com/blueprint-uservices/blueprint/examples/dsb_hotel/workflow v0.0.0-20260621220031-8ce9074a5ddc
	github.com/blueprint-uservices/blueprint/plugins v0.0.0-20260621220031-8ce9074a5ddc
)

require (
	github.com/blueprint-uservices/blueprint/runtime v0.0.0-20260621220031-8ce9074a5ddc // indirect
	github.com/bradfitz/gomemcache v0.0.0-20260422231931-4d751bb6e37c // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.3 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/golang/snappy v1.0.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hailocab/go-geoindex v0.0.0-20160127134810-64631bfe9711 // indirect
	github.com/klauspost/compress v1.19.0 // indirect
	github.com/montanaflynn/stats v0.9.0 // indirect
	github.com/otiai10/copy v1.14.1 // indirect
	github.com/otiai10/mint v1.6.3 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/xdg-go/pbkdf2 v1.0.0 // indirect
	github.com/xdg-go/scram v1.2.0 // indirect
	github.com/xdg-go/stringprep v1.0.4 // indirect
	github.com/youmark/pkcs8 v0.0.0-20240726163527-a2c0da244d78 // indirect
	go.mongodb.org/mongo-driver v1.17.9 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel v1.44.0 // indirect
	go.opentelemetry.io/otel/exporters/jaeger v1.17.0 // indirect
	go.opentelemetry.io/otel/exporters/stdout/stdoutmetric v1.44.0 // indirect
	go.opentelemetry.io/otel/exporters/stdout/stdouttrace v1.44.0 // indirect
	go.opentelemetry.io/otel/metric v1.44.0 // indirect
	go.opentelemetry.io/otel/sdk v1.44.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.44.0 // indirect
	go.opentelemetry.io/otel/trace v1.44.0 // indirect
	golang.org/x/crypto v0.54.0 // indirect
	golang.org/x/exp v0.0.0-20260709172345-9ea1abe57597 // indirect
	golang.org/x/mod v0.38.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.40.0 // indirect
	golang.org/x/tools v0.48.0 // indirect
	gonum.org/v1/gonum v0.17.0 // indirect
)

replace github.com/RelOpsCorp/tracecomp_dataset/applications/hotel_reservation/workloadgen => ../workloadgen

replace github.com/RelOpsCorp/tracecomp_dataset/tracemodifier => ../../../tracemodifier
