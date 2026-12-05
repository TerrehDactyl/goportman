package holdings

import (
	"os"

	"go.yaml.in/yaml/v2"
)

type Holdings struct {
	Assets []Asset `yaml:"assets"`
}

type Asset struct {
	Symbol  string  `yaml:"symbol"`
	AvgCost float64 `yaml:"avgCost"`
	Shares  float64 `yaml:"shares"`
	Goal    float64 `yaml:"goal"`
}

func LoadHoldings(path string) (*Holdings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Holdings
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}
