

package main

import (
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/richard-g/watchy-lastfm/lastfm"
	"github.com/richard-g/watchy-lastfm/imageproc"
	"image/png"
)

const (
	outputDir = "output"
	imagesDir = "output/images"
)

func main() {
	user := flag.String("user", "", "Last.fm username")
	apiKey := flag.String("api_key", "", "Last.fm API key")
	limit := flag.Int("limit", 1000, "Number of albums to fetch")
	flag.Parse()

	if *user == "" || *apiKey == "" {
		log.Fatal("Usage: go run main.go -user=... -api_key=...")
	}

	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		log.Fatal(err)
	}

	client := lastfm.NewClient(*apiKey)

	albums, err := client.GetTopAlbums(*user, *limit)
	if err != nil {
		log.Fatal(err)
	}

	var processedAlbums []struct {
		Artist string
		Name   string
		Image  string
	}

	for i, album := range albums {
		fmt.Printf("Processing album %d/%d: %s - %s\n", i+1, len(albums), album.Artist.Name, album.Name)

		imageURL := album.Image[len(album.Image)-1].URL
		if imageURL == "" {
			fmt.Printf("Skipping album with no image: %s - %s\n", album.Artist.Name, album.Name)
			continue
		}

		img, err := imageproc.DownloadImage(imageURL)
		if err != nil {
			fmt.Printf("Error downloading image for %s - %s: %v\n", album.Artist.Name, album.Name, err)
			continue
		}

		img = imageproc.ResizeImage(img, 200, 200)
		img = imageproc.DitherImage(img)

		filename := fmt.Sprintf("%s - %s.png", album.Artist.Name, album.Name)
		sanitizedFilename := sanitizeFilename(filename)
		diskPath := filepath.Join(imagesDir, sanitizedFilename)

		f, err := os.Create(diskPath)
		if err != nil {
			fmt.Printf("Error creating image file for %s - %s: %v\n", album.Artist.Name, album.Name, err)
			continue
		}
		defer f.Close()

		if err := png.Encode(f, img); err != nil {
			fmt.Printf("Error encoding image for %s - %s: %v\n", album.Artist.Name, album.Name, err)
			continue
		}

		processedAlbums = append(processedAlbums, struct {
			Artist string
			Name   string
			Image  string
		}{
			Artist: album.Artist.Name,
			Name:   album.Name,
			Image:  filepath.ToSlash(filepath.Join("images", sanitizedFilename)),
		})
	}

	generateHTML(processedAlbums)
}

func sanitizeFilename(filename string) string {
	// Replace invalid characters with an underscore
	// A more robust solution could use a library, but this is a good start
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	return replacer.Replace(filename)
}

func generateHTML(albums []struct {
	Artist string
	Name   string
	Image  string
}) {
	tmpl, err := template.New("index.html").Parse(htmlTemplate)
	if err != nil {
		log.Fatal(err)
	}

	f, err := os.Create(filepath.Join(outputDir, "index.html"))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	if err := tmpl.Execute(f, albums); err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nGenerated index.html")
}

const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
	<title>Last.fm Dithered Album Art</title>
	<style>
		body {
			font-family: sans-serif;
		}
		.albums {
			display: grid;
			grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
			grid-gap: 1rem;
		}
		.album {
			text-align: center;
		}
		img {
			max-width: 100%;
		}
	</style>
</head>
<body>
	<h1>Last.fm Dithered Album Art</h1>
	<div class="albums">
		{{range .}}
		<div class="album">
			<img src="{{.Image}}" alt="{{.Artist}} - {{.Name}}">
			<p><b>{{.Artist}}</b></p>
			<p>{{.Name}}</p>
		</div>
		{{end}}
	</div>
</body>
</html>
`
