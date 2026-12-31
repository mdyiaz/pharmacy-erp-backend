package tests

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"pharmacy-erp-backend/src/util/uploads"
)

func TestParseImageFile(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 3))
	var buf bytes.Buffer
	png.Encode(&buf, img)
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	f, err := w.CreateFormFile("photo", "test.png")
	if err != nil {
		t.Fatal(err)
	}
	f.Write(buf.Bytes())
	w.Close()
	req := httptest.NewRequest("POST", "/upload", body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	file, err := uploads.Parse(req, "photo")
	if err != nil {
		t.Fatal(err)
	}
	if !file.IsImage() {
		t.Fatal("expected image")
	}
	width, height, err := file.ImageSize()
	if err != nil {
		t.Fatal(err)
	}
	if width != 2 || height != 3 {
		t.Fatalf("expected 2x3, got %dx%d", width, height)
	}
}

func TestIsAudio(t *testing.T) {
	f := &uploads.File{Filename: "voice.mp3"}
	if !f.IsAudio() {
		t.Fatal("expected audio")
	}
}

func TestIsPDF(t *testing.T) {
	f := &uploads.File{Filename: "inv.pdf"}
	if !f.IsPDF() {
		t.Fatal("expected pdf")
	}
}

func TestParseMissingField(t *testing.T) {
	req := httptest.NewRequest("POST", "/upload", nil)
	_, err := uploads.Parse(req, "photo")
	if err == nil {
		t.Fatal("expected error for missing field")
	}
}
