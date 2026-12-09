// Tests for the facilities JSON file.

package facility_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/labibkamran/Rescue-Grid/internal/facility"
)

func TestReadRestoresWrittenFacilities(t *testing.T) {
	want := []facility.Facility{
		{ID: 0, Kind: facility.Hospital, Name: "Civil Hospital", Lat: 24.86, Lon: 67.01, Capacity: 50, Vertex: -1},
		{ID: 1, Kind: facility.Camp, Name: "Govt School", Lat: 24.92, Lon: 67.08, Capacity: 300, Vertex: -1},
	}
	var buf bytes.Buffer
	if err := facility.Write(&buf, want); err != nil {
		t.Fatalf("Write: %v", err)
	}

	got, err := facility.Read(&buf)

	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Read = %+v, want %+v", got, want)
	}
}

func TestReadRejectsInvalidFacilities(t *testing.T) {
	tests := []struct {
		name string
		json string
	}{
		{"unknown kind", `[{"id":0,"kind":"mall","lat":24.9,"lon":67,"capacity":5}]`},
		{"latitude out of range", `[{"id":0,"kind":"camp","lat":124.9,"lon":67,"capacity":5}]`},
		{"zero capacity", `[{"id":0,"kind":"hospital","lat":24.9,"lon":67,"capacity":0}]`},
		{"duplicate id", `[{"id":3,"kind":"camp","lat":24.9,"lon":67,"capacity":5},{"id":3,"kind":"camp","lat":24.8,"lon":67,"capacity":5}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := facility.Read(strings.NewReader(tt.json))

			if !errors.Is(err, facility.ErrInvalid) {
				t.Errorf("err = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestReadRejectsMalformedJSON(t *testing.T) {
	if _, err := facility.Read(strings.NewReader(`[{"id":`)); err == nil {
		t.Error("Read accepted truncated JSON")
	}
}
