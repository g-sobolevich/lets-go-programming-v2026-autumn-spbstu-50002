package valute

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"

	"golang.org/x/net/html/charset"
)

type ValuteCosts struct {
	Valutes []Valute `xml:"Valute"`
}

func LoadXML(path string) (result *ValuteCosts, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open XML file: %w", err)
	}

	defer func() {
		if errClose := file.Close(); errClose != nil {
			err = errors.Join(err, fmt.Errorf("failed to close XML file: %w", errClose))
		}
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	var costs ValuteCosts

	if err := decoder.Decode(&costs); err != nil {
		return nil, fmt.Errorf("failed to decode XML file: %w", err)
	}

	return &costs, err
}
