package catalogdata_test

import (
	"encoding/json"
	"testing"

	"github.com/dmamontov/periodic-table/apps/backend/internal/transformers/catalogdata"
)

func TestCompositeRoundTrip(t *testing.T) {
	codec, err := catalogdata.CatalogCodec()
	if err != nil {
		t.Fatal(err)
	}

	input := catalogdata.Object{
		"physical": catalogdata.Object{
			"description":     "Quoted \"sample\", with \\ and newlines\n",
			"allotrope":       catalogdata.Object{"en": "Graphite", "zh": nil},
			"manufactureDate": catalogdata.Object{"from": "1980"},
			"weight":          catalogdata.Object{"mg": json.Number("50.1250"), "approx": false},
		},
		"spectrum": catalogdata.Object{"annotations": []any{}},
	}

	encoded, err := codec.Encode("catalog_sample", input)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := codec.Object("catalog_sample", encoded)
	if err != nil {
		t.Fatal(err)
	}

	catalogdata.RestoreShape(decoded, catalogdata.Shape(input))

	actualJSON, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}

	expectedJSON, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}

	if string(actualJSON) != string(expectedJSON) {
		t.Fatalf("the typed record changed the wire representation: %s", actualJSON)
	}
}
