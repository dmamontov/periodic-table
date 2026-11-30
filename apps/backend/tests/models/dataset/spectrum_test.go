package dataset_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
)

const example = `<ResultDataFile><ResultDataList><ResultData><EnergySpectrum>
  <NumberOfChannels>2</NumberOfChannels>
  <EnergyCalibration><Coefficients>
    <Coefficient>1</Coefficient><Coefficient>2</Coefficient><Coefficient>0.01</Coefficient>
  </Coefficients></EnergyCalibration>
  <MeasurementTime>60</MeasurementTime>
  <Spectrum><DataPoint>21</DataPoint><DataPoint>60</DataPoint></Spectrum>
</EnergySpectrum></ResultData></ResultDataList></ResultDataFile>`

func TestValidateSpectrum(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{"RadiaCode", example, true},
		{"doctype", "<!DOCTYPE ResultDataFile>" + example, false},
		{"missing counts", strings.ReplaceAll(example, "DataPoint", "Other"), false},
		{"wrong channel count", strings.Replace(example, "NumberOfChannels>2", "NumberOfChannels>3", 1), false},
		{"negative count", strings.Replace(example, "DataPoint>21", "DataPoint>-21", 1), false},
		{"invalid calibration", strings.Replace(example, "0.01", "NaN", 1), false},
		{"zero duration", strings.Replace(example, "MeasurementTime>60", "MeasurementTime>0", 1), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()

			path := filepath.Join(dir, "example.xml")
			if err := os.WriteFile(path, []byte(tc.input), 0600); err != nil {
				t.Fatal(err)
			}

			if _, err := dataset.ReadSpectrum(path); (err == nil) != tc.valid {
				t.Fatalf("expected valid=%t, got %v", tc.valid, err)
			}
		})
	}
}
