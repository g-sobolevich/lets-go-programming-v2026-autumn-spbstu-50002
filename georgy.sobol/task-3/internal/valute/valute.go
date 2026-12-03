package valute

import (
	"fmt"
	"strconv"
	"strings"
)

type Valute struct {
	NumCode  int    `json:"num_code"`
	CharCode string `json:"char_code"`
	Value    Rate   `json:"value"`
}

type Rate float64

func (r *Rate) UnmarshalText(text []byte) error {
	valueStr := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return fmt.Errorf("failed to parse value: %w", err)
	}

	*r = Rate(value)

	return nil
}

func ConvertValutes(source []ValuteXML) []Valute {
	valutes := make([]Valute, 0, len(source))

	for _, current := range source {
		valutes = append(valutes, Valute{
			NumCode:  current.NumCode,
			CharCode: current.CharCode,
			Value:    current.Value,
		})
	}

	return valutes
}
