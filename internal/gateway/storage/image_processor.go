package storage

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"

	"golang.org/x/image/draw"
)

var ErrUnsupportedMIME = errors.New("unsupported MIME type")

func ValidateMIME(data []byte) (string, error) {
	mime := http.DetectContentType(data)
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "application/pdf":
		return mime, nil
	default:
		return "", ErrUnsupportedMIME
	}
}

func ResizeAndCompress(data []byte, maxW, maxH, quality int) ([]byte, error) {
	mime, err := ValidateMIME(data)
	if err != nil {
		return nil, err
	}
	if mime == "application/pdf" {
		return data, nil
	}

	var src image.Image
	switch mime {
	case "image/jpeg":
		src, err = jpeg.Decode(bytes.NewReader(data))
	case "image/png":
		src, err = png.Decode(bytes.NewReader(data))
	default:
		src, _, err = image.Decode(bytes.NewReader(data))
	}
	if err != nil {
		return nil, err
	}

	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	newW, newH := w, h
	if w > maxW || h > maxH {
		ratioW := float64(maxW) / float64(w)
		ratioH := float64(maxH) / float64(h)
		ratio := ratioW
		if ratioH < ratio {
			ratio = ratioH
		}
		newW = int(float64(w) * ratio)
		newH = int(float64(h) * ratio)
	}

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func StripEXIF(data []byte) ([]byte, error) {
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return data, nil
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func BuildKey(bucket, domain, filename string) string {
	return bucket + "/" + domain + "/" + filename
}
