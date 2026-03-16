package tracemodifier

import (
	"errors"
	"flag"

	"github.com/blueprint-uservices/blueprint/blueprint/pkg/wiring"
	"github.com/blueprint-uservices/blueprint/plugins/faultinjector"
	"github.com/blueprint-uservices/blueprint/plugins/retries"
)

var modify_config_ptr = flag.String("modify_config", "", "Path to configuration file containing modifications to apply")

func Modify(spec wiring.WiringSpec) error {
	if *modify_config_ptr == "" {
		return errors.New("File for modification config is not specified")
	}
	config, err := LoadModificationConfig(*modify_config_ptr)
	if err != nil {
		return err
	}

	for _, sc := range config.Targets {
		switch sc.ModificationType {
		case "delay":
			AddTemporalDelay(spec, sc.Name, sc.MaxDelay)
		case "prob_fail":
			AddProbabilisticFailure(spec, sc.Name, sc.FailureProbability)
		case "retry_spans":
			AddRetrySpans(spec, sc.Name, sc.MaxRetries, sc.Timeout)
		default:
			return errors.New("Unsupported modification type: " + sc.ModificationType)
		}
	}

	return nil
}

func AddTemporalDelay(spec wiring.WiringSpec, service string, max_delay int64) {
	faultinjector.AddRandomDelay(spec, service, max_delay)
}

func AddProbabilisticFailure(spec wiring.WiringSpec, service string, probability int) {
	faultinjector.AddProbabilisticFailures(spec, service, probability)
}

func AddRetrySpans(spec wiring.WiringSpec, service string, max_retries int64, timeout string) {
	retries.AddRetriesWithTimeouts(spec, service, max_retries, timeout)
}
