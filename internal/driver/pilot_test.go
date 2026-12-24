package driver

import (
	"context"
	"os"
	"testing"

	"github.com/tmasterson/go-chirp/internal/radio"
	"github.com/tmasterson/go-chirp/internal/serial"
)

func TestGenericCSVDetectDecodeEditAndEncode(t *testing.T) {
	data, err := os.ReadFile("../../tests/images/Generic_CSV.csv")
	if err != nil {
		t.Fatal(err)
	}
	registry := NewBuiltinRegistry()
	detection, err := registry.Detect(context.Background(), ProbeInput{
		Name: "Generic_CSV.csv", Data: data,
	})
	if err != nil {
		t.Fatal(err)
	}
	if detection.Best().DriverID != genericCSVID {
		t.Fatalf("driver = %q", detection.Best().DriverID)
	}
	implementation := registry.drivers[genericCSVID]
	image, err := implementation.ImageCodec.Decode(context.Background(), data)
	if err != nil {
		t.Fatal(err)
	}
	memories, err := implementation.Adapter.DecodeMemories(image)
	if err != nil {
		t.Fatal(err)
	}
	if len(memories) != 95 || memories[0].FrequencyHz != 443100000 {
		t.Fatalf("decoded memories = %d, first = %#v", len(memories), memories[0])
	}
	memories[0].Name = "EDITED"
	edited, err := implementation.Adapter.EncodeMemories(image, memories)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := implementation.ImageCodec.Encode(context.Background(), edited)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := implementation.Adapter.DecodeMemories(Image{
		DriverID: genericCSVID, Payload: encoded,
	})
	if err != nil {
		t.Fatal(err)
	}
	if decoded[0].Name != "EDITED" {
		t.Fatalf("edited name = %q", decoded[0].Name)
	}
	if _, err := implementation.ImageCodec.Decode(context.Background(),
		[]byte("Location,Frequency\n1,not-a-frequency\n")); err == nil {
		t.Fatal("expected malformed CSV to fail")
	}
}

func TestUV5RImageAndFakeProtocolRoundTrip(t *testing.T) {
	data, err := os.ReadFile("../../tests/images/Baofeng_UV-5R.img")
	if err != nil {
		t.Fatal(err)
	}
	registry := NewBuiltinRegistry()
	implementation := registry.drivers[uv5rID]
	image, err := implementation.ImageCodec.Decode(context.Background(), data)
	if err != nil {
		t.Fatal(err)
	}
	memories, err := implementation.Adapter.DecodeMemories(image)
	if err != nil {
		t.Fatal(err)
	}
	if len(memories) != 128 || memories[0].FrequencyHz != 146000000 {
		t.Fatalf("decoded UV-5R memory = %#v", memories[0])
	}
	encoded, err := implementation.ImageCodec.Encode(context.Background(), image)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != string(data) {
		t.Fatal("UV-5R image codec did not preserve bytes")
	}
	if _, err := implementation.ImageCodec.Decode(context.Background(), []byte{1, 2, 3}); err == nil {
		t.Fatal("expected truncated UV-5R image to fail")
	}

	downloadReads := [][]byte{{0x06}, {0xaa, 'B', 'F', 'B', '2', '3', '1', 0xdd}, {0x06}}
	for address := 0x0008; address < uv5rImageMin; address += 0x40 {
		if address != 0x0008 {
			downloadReads = append(downloadReads, []byte{0x06})
		}
		block := make([]byte, 0x40)
		downloadReads = append(downloadReads,
			[]byte{'X', byte(address >> 8), byte(address), 0x40}, block)
	}
	downloadTransport := serial.NewFakeTransport(downloadReads...)
	downloaded, err := implementation.Protocol.Download(context.Background(), downloadTransport)
	if err != nil {
		t.Fatal(err)
	}
	if len(downloaded.Payload) != uv5rImageMin ||
		downloaded.Payload[0] != 0xaa {
		t.Fatalf("downloaded image = %d bytes", len(downloaded.Payload))
	}

	uploadReads := [][]byte{{0x06}, {0xaa, 'B', 'F', 'B', '2', '3', '1', 0xdd}, {0x06}}
	for range make([]byte, 96) {
		uploadReads = append(uploadReads, []byte{0x06})
	}
	uploadTransport := serial.NewFakeTransport(uploadReads...)
	if err := implementation.Protocol.Upload(context.Background(), uploadTransport, image); err != nil {
		t.Fatal(err)
	}
	if len(uploadTransport.Writes()) != 99 {
		t.Fatalf("upload writes = %d, want 99", len(uploadTransport.Writes()))
	}
}

func TestUV5RAdapterEditsMemory(t *testing.T) {
	data, err := os.ReadFile("../../tests/images/Baofeng_UV-5R.img")
	if err != nil {
		t.Fatal(err)
	}
	implementation := NewBuiltinRegistry().drivers[uv5rID]
	image, err := implementation.ImageCodec.Decode(context.Background(), data)
	if err != nil {
		t.Fatal(err)
	}
	edited, err := implementation.Adapter.EncodeMemories(image, []radio.Memory{{
		Number: 0, Name: "TEST", FrequencyHz: 146520000, Mode: radio.ModeFM,
		Duplex: radio.DuplexNone,
	}})
	if err != nil {
		t.Fatal(err)
	}
	memories, err := implementation.Adapter.DecodeMemories(edited)
	if err != nil {
		t.Fatal(err)
	}
	if memories[0].Name != "TEST" || memories[0].FrequencyHz != 146520000 ||
		memories[0].Mode != radio.ModeFM {
		t.Fatalf("edited memory = %#v", memories[0])
	}
}

func TestUV6ImageAndProtocolFamilyVariant(t *testing.T) {
	data, err := os.ReadFile("../../tests/images/Baofeng_UV-5R.img")
	if err != nil {
		t.Fatal(err)
	}
	implementation := NewBuiltinRegistry().drivers[uv6ID]
	image, err := implementation.ImageCodec.Decode(context.Background(), data)
	if err != nil {
		t.Fatal(err)
	}
	memories, err := implementation.Adapter.DecodeMemories(image)
	if err != nil {
		t.Fatal(err)
	}
	if len(memories) != 128 || memories[0].FrequencyHz != 146000000 {
		t.Fatalf("decoded UV-6 family memory = %#v", memories[0])
	}

	reads := [][]byte{{0x06}, {'B', 'F', '1', 0x01, 0x02, 0x03, 0x04, 0x05,
		0x06, 0x07, 0x08, 0xdd}, {0x06}}
	for address := 0x0008; address < uv5rImageMin; address += 0x40 {
		if address != 0x0008 {
			reads = append(reads, []byte{0x06})
		}
		reads = append(reads, []byte{'X', byte(address >> 8), byte(address), 0x40},
			make([]byte, 0x40))
	}
	transport := serial.NewFakeTransport(reads...)
	downloaded, err := implementation.Protocol.Download(context.Background(), transport)
	if err != nil {
		t.Fatal(err)
	}
	if downloaded.DriverID != uv6ID || len(downloaded.Payload) != uv5rImageMin {
		t.Fatalf("downloaded UV-6 image = %#v", downloaded)
	}
}
