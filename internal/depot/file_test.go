// Tests for the depots JSON file.

package depot_test

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/depot"
)

func TestReadRestoresWrittenDepots(t *testing.T) {
	want := []depot.Depot{
		{ID: 0, Kind: depot.Ambulance, Name: "Edhi Centre", Lat: 24.86, Lon: 67.01, Vertex: -1},
		{ID: 1, Kind: depot.Boat, Name: "Fire Station", Lat: 24.92, Lon: 67.08, Vertex: -1},
	}
	var buf bytes.Buffer
	if err := depot.Write(&buf, want); err != nil {
		t.Fatalf("Write: %v", err)
	}

	got, err := depot.Read(&buf)

	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Read = %+v, %v; want %+v", got, err, want)
	}
}

func TestReadRejectsInvalidDepots(t *testing.T) {
	tests := []struct {
		name string
		json string
	}{
		{"unknown kind", `[{"id":0,"kind":"helicopter","lat":24.9,"lon":67}]`},
		{"longitude out of range", `[{"id":0,"kind":"boat","lat":24.9,"lon":267}]`},
		{"duplicate id", `[{"id":3,"kind":"boat","lat":24.9,"lon":67},{"id":3,"kind":"ambulance","lat":24.8,"lon":67}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := depot.Read(strings.NewReader(tt.json)); !errors.Is(err, depot.ErrInvalid) {
				t.Errorf("err = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestReadRejectsMalformedJSON(t *testing.T) {
	if _, err := depot.Read(strings.NewReader(`[{"id":`)); err == nil {
		t.Error("Read accepted truncated JSON")
	}
}
