package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/richard-g/watchy-lastfm/imageproc"
	_ "image/jpeg"
	_ "image/png"
)

func main() {
	favsDir := flag.String("favs_dir", "favs", "Directory with favorite images")
	outputFile := flag.String("output_file", "output/images.h", "Output C++ header file")
	flag.Parse()

	files, err := ioutil.ReadDir(*favsDir)
	if err != nil {
		log.Fatal(err)
	}

	var buf bytes.Buffer

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		fmt.Printf("Processing %s...\n", file.Name())

		f, err := os.Open(filepath.Join(*favsDir, file.Name()))
		if err != nil {
			log.Printf("Error opening %s: %v", file.Name(), err)
			continue
		}
		defer f.Close()

		img, _, err := image.Decode(f)
		if err != nil {
			log.Printf("Error decoding %s: %v", file.Name(), err)
			continue
		}

		img = imageproc.ResizeImage(img, 200, 200)
		img = imageproc.DitherImage(img)

		// Create a C++ variable name from the file name
		varName := strings.TrimSuffix(file.Name(), filepath.Ext(file.Name()))
		reg := regexp.MustCompile("[^a-zA-Z0-9]+")
		varName = reg.ReplaceAllString(varName, "_")

		buf.WriteString(fmt.Sprintf("// '%s', 200x200px\n", file.Name()))
		buf.WriteString(fmt.Sprintf("const unsigned char epd_bitmap_%s [] PROGMEM = {\n", varName))

		// Convert image to monochrome and write to buffer
		for y := 0; y < 200; y++ {
			for x := 0; x < 200; x += 8 {
				var b byte
				for i := 0; i < 8; i++ {
					// Get the color of the pixel
					c := img.At(x+i, y)
					r, _, _, _ := c.RGBA()

					// If the pixel is white, set the bit
					if r == 0 {
						b |= 1 << (7 - i)
					}
				}
				buf.WriteString(fmt.Sprintf("0x%02x, ", b))
			}
			buf.WriteString("\n")
		}

		buf.WriteString("};\n\n");

	}

	if err := ioutil.WriteFile(*outputFile, buf.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nGenerated %s\n", *outputFile)
}
