package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmasterson/go-chirp/internal/driver"
)

func TestOpenEditValidateAndSaveCSV(t *testing.T) {
	input := filepath.Join("..", "..", "tests", "images", "Generic_CSV.csv")
	service := &Service{Registry: driver.NewBuiltinRegistry()}
	document, err := service.Open(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if document.DriverID != "Generic_CSV" || len(document.Memories) != 95 {
		t.Fatalf("document = %#v", document)
	}
	edited := document.Memories[0]
	edited.Name = "SERVICE"
	if err := service.EditMemory(context.Background(), &document, edited); err != nil {
		t.Fatal(err)
	}
	if messages := service.Validate(context.Background(), document); len(messages) != 0 {
		t.Fatalf("validation messages = %#v", messages)
	}
	output := filepath.Join(t.TempDir(), "edited.csv")
	if err := service.Save(context.Background(), &document, output, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatal(err)
	}
	reloaded, err := service.Open(context.Background(), output)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Memories[0].Name != "SERVICE" {
		t.Fatalf("reloaded name = %q", reloaded.Memories[0].Name)
	}
}

func TestOpenFTM350ExposesSubDeviceBoundary(t *testing.T) {
	service := &Service{Registry: driver.NewBuiltinRegistry()}
	document, err := service.Open(context.Background(),
		filepath.Join("..", "..", "tests", "images", "Yaesu_FTM-350.img"))
	if err != nil {
		t.Fatal(err)
	}
	if document.DriverID != "Yaesu_FTM-350" || len(document.Settings) != 2 {
		t.Fatalf("document = %#v", document)
	}
}
