package dataset

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

type spectrumDocument struct {
	XMLName xml.Name       `xml:"ResultDataFile"`
	Records []energyRecord `xml:"ResultDataList>ResultData"`
}

type energyRecord struct {
	Spectra []energySpectrum `xml:"EnergySpectrum"`
}

type energySpectrum struct {
	Duration    *float64  `xml:"MeasurementTime"`
	Channels    *int      `xml:"NumberOfChannels"`
	Calibration []float64 `xml:"EnergyCalibration>Coefficients>Coefficient"`
	Counts      []uint32  `xml:"Spectrum>DataPoint"`
}

func validateSpectrum(data []byte) error {
	if bytes.Contains(data, []byte("<!DOCTYPE")) {
		return errors.New("spectrum XML must not contain a DOCTYPE")
	}

	var document spectrumDocument
	if err := xml.Unmarshal(data, &document); err != nil {
		return err
	}

	if len(document.Records) != 1 || len(document.Records[0].Spectra) != 1 {
		return errors.New("expected exactly one RadiaCode energy spectrum")
	}

	spectrum := document.Records[0].Spectra[0]
	if spectrum.Duration == nil || !finite(*spectrum.Duration) || *spectrum.Duration <= 0 {
		return errors.New("invalid measurement time")
	}

	if len(spectrum.Counts) == 0 || len(spectrum.Counts) > 16384 ||
		(spectrum.Channels != nil && *spectrum.Channels != len(spectrum.Counts)) {
		return errors.New("invalid spectrum channel count")
	}

	if len(spectrum.Calibration) != 3 {
		return errors.New("expected three calibration coefficients")
	}

	for _, coefficient := range spectrum.Calibration {
		if !finite(coefficient) {
			return errors.New("invalid calibration coefficient")
		}
	}

	return nil
}

func finite(value float64) bool { return !math.IsInf(value, 0) && !math.IsNaN(value) }

// ReadSpectrum checks a RadiaCode file and returns the original bytes.
func ReadSpectrum(path string) ([]byte, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer root.Close()

	data, err := readFile(root, filepath.Base(path), MaxObjectSize)
	if err != nil {
		return nil, err
	}

	if err := validateSpectrum(data); err != nil {
		return nil, fmt.Errorf("invalid spectrum XML: %w", err)
	}

	return data, nil
}
