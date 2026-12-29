package update

import (
	"bytes"
	"github.com/dsoprea/go-exif/v3"
	"github.com/dsoprea/go-exif/v3/common"
	"io"
	"os"
	"testing"
)

func TestUpdateExifShort(t *testing.T) {
	r, err := os.Open("fixtures/walrus.jpg")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	var buf bytes.Buffer
	err = PrepareAndUpdateExif(r, &buf, map[string]any{"Orientation": "6"})
	if err != nil {
		t.Fatal(err)
	}

	raw, err := exif.SearchAndExtractExif(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	tags, _, err := exif.GetFlatExifData(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range tags {
		if tag.TagName == "Orientation" {
			values, ok := tag.Value.([]uint16)
			if tag.TagTypeId != exifcommon.TypeShort || !ok || len(values) != 1 || values[0] != 6 {
				t.Fatalf("Unexpected Orientation tag: %s, %#v", tag.TagTypeName, tag.Value)
			}
			return
		}
	}
	t.Fatal("Missing Orientation tag")
}

func TestUpdateExifStrings(t *testing.T) {

	r, err := os.Open("fixtures/walrus.jpg")

	if err != nil {
		t.Fatalf("Failed to open test image, %v", err)
	}

	defer r.Close()

	wr := io.Discard

	props := map[string]any{
		"Artist": "Bob",
	}

	err = UpdateExif(r, wr, props)

	if err != nil {
		t.Fatalf("Failed to update EXIF data, %v", err)
	}

	// TO DO: READ AND VALIDATE TAGS
}

func TestUpdateExifRationals(t *testing.T) {

	r, err := os.Open("fixtures/walrus.jpg")

	if err != nil {
		t.Fatalf("Failed to open test image, %v", err)
	}

	defer r.Close()

	wr := io.Discard

	fnum, err := PrepareTag("FNumber", "11/1")

	if err != nil {
		t.Fatalf("Failed to prepare tag, %v", err)
	}

	xres, err := PrepareTag("XResolution", "72/1")

	if err != nil {
		t.Fatalf("Failed to prepare tag, %v", err)
	}

	props := map[string]any{
		"FNumber":     fnum,
		"XResolution": xres,
	}

	// update_test.go:52: Failed to update EXIF data, failed to set GPSLatitude tag: value not encodable: [float64] [37.61799]

	err = UpdateExif(r, wr, props)

	if err != nil {
		t.Fatalf("Failed to update EXIF data, %v", err)
	}

	// TO DO: READ AND VALIDATE TAGS
}

func TestUpdateExifGPS(t *testing.T) {

	r, err := os.Open("fixtures/walrus.jpg")

	if err != nil {
		t.Fatalf("Failed to open test image, %v", err)
	}

	defer r.Close()

	wr := io.Discard

	lat := 37.61799
	lon := -122.384864

	gps_lat, err := PrepareDecimalGPSLatitudeTag(lat)

	if err != nil {
		t.Fatalf("Failed to prepare GPSLatitudeTag, %v", err)
	}

	gps_lon, err := PrepareDecimalGPSLongitudeTag(lon)

	if err != nil {
		t.Fatalf("Failed to prepare GPSLatitudeTag, %v", err)
	}

	gps_lat_ref, err := PrepareDecimalGPSLatitudeRefTag(lat)

	if err != nil {
		t.Fatalf("Failed to prepare GPSLatitudeRefTag, %v", err)
	}

	gps_lon_ref, err := PrepareDecimalGPSLongitudeRefTag(lon)

	if err != nil {
		t.Fatalf("Failed to prepare GPSLatitudeRefTag, %v", err)
	}

	props := map[string]any{
		"GPSLatitude":     gps_lat,
		"GPSLatitudeRef":  gps_lat_ref,
		"GPSLongitude":    gps_lon,
		"GPSLongitudeRef": gps_lon_ref,
	}

	err = UpdateExif(r, wr, props)

	if err != nil {
		t.Fatalf("Failed to update EXIF data, %v", err)
	}

	// TO DO: READ AND VALIDATE TAGS
}
