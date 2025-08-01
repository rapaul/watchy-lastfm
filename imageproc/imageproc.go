package imageproc

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"io"
	"net/http"

	"github.com/makeworld-the-better-one/dither/v2"
	"github.com/nfnt/resize"
	_ "golang.org/x/image/webp"
	_ "image/jpeg"
)

func DownloadImage(url string) (image.Image, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	img, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		if err.Error() == "image: unknown format" {
			return nil, fmt.Errorf("image: unknown format (format: %s)", http.DetectContentType(body))
		}
		return nil, err
	}

	return img, nil
}

func ResizeImage(img image.Image, width, height uint) image.Image {
	return resize.Resize(width, height, img, resize.Lanczos3)
}

func DitherImage(img image.Image) image.Image {
	palette := []color.Color{color.Black, color.White}
	d := dither.NewDitherer(palette)
	d.Matrix = dither.FloydSteinberg
	return d.Dither(img)
}