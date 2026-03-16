package tracemodifier

import (
	"encoding/json"
	"io/ioutil"
	"os"
)

type Config struct {
	Targets []ServiceConfig `json:"targets"`
}

type ServiceConfig struct {
	Name               string `json:"name"`
	ModificationType   string `json:"mtype"`
	MaxDelay           int64  `json:"max_delay"`
	FailureProbability int    `json:"prob_fail"`
	MaxRetries         int64  `json:"max_retries"`
	Timeout            string `json:"timeout"`
}

func LoadModificationConfig(filename string) (*Config, error) {
	var modification_config Config

	config_file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer config_file.Close()

	bytes, err := ioutil.ReadAll(config_file)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal([]byte(bytes), &modification_config)
	if err != nil {
		return nil, err
	}

	return &modification_config, nil
}
