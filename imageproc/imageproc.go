
package imageproc

import (
	"image"
	"image/color"
	"net/http"

	"github.com/nfnt/resize"
	"github.com/makeworld-the-better-one/dither/v2"
	_ "golang.org/x/image/webp"
)

func DownloadImage(url string) (image.Image, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	img, _, err := image.Decode(resp.Body)
	if err != nil {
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
