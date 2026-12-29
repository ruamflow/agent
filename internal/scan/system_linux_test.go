package scan

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

func TestSANE(t *testing.T) {
	if os.Getenv("RUAMFLOW_TEST_LINUX") == "" {
		t.Skip("needs test/linux")
	}
	list, err := System().List(t.Context())
	if err != nil || len(list) == 0 || !list[0].Feeder {
		t.Fatalf("%+v %v", list, err)
	}
	pages := 0
	err = System().Scan(t.Context(), list[0].ID, Options{DPI: 100, Mode: "gray"}, func(b []byte) {
		if _, err := png.Decode(bytes.NewReader(b)); err != nil {
			t.Errorf("page %d: %v", pages+1, err)
		}
		pages++
	})
	if err != nil || pages != 10 { // the test scanner's feeder holds ten sheets
		t.Fatalf("%d pages: %v", pages, err)
	}
}
