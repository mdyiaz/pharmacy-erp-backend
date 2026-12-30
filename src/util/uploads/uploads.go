package uploads

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"path"
	"strings"
)

type File struct {
	Field      string
	Filename   string
	ContentType string
	Size       int64
	Body       []byte
}

func Parse(r *http.Request, field string) (*File, error) {
	if r.MultipartForm == nil {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			return nil, err
		}
	}
	f, header, err := r.FormFile(field)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	body, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	return &File{
		Field:       field,
		Filename:    header.Filename,
		ContentType: header.Header.Get("Content-Type"),
		Size:       int64(len(body)),
		Body:       body,
	}, nil
}

func (f *File) IsImage() bool {
	switch strings.ToLower(path.Ext(f.Filename)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".heic":
		return true
	}
	return false
}

func (f *File) IsAudio() bool {
	switch strings.ToLower(path.Ext(f.Filename)) {
	case ".mp3", ".wav", ".m4a":
		return true
	}
	return false
}

func (f *File) IsPDF() bool {
	return strings.ToLower(path.Ext(f.Filename)) == ".pdf"
}

func (f *File) ImageSize() (int, int, error) {
	if !f.IsImage() {
		return 0, 0, errors.New("not an image")
	}
	var img image.Image
	var err error
	switch strings.ToLower(path.Ext(f.Filename)) {
	case ".png":
		img, err = png.Decode(bytes.NewReader(f.Body))
	case ".jpg", ".jpeg":
		img, err = jpeg.Decode(bytes.NewReader(f.Body))
	default:
		return 0, 0, errors.New("unsupported image format")
	}
	if err != nil {
		return 0, 0, err
	}
	return img.Bounds().Dx(), img.Bounds().Dy(), nil
}
