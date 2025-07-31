
# Product Requirements Document: Last.fm Dithered Album Art Generator

## 1. Introduction

This document outlines the requirements for the "Last.fm Dithered Album Art Generator." This project is a command-line application written in Go that fetches the top 100 artists for a given Last.fm user, downloads their album art, processes the images, and generates a simple web page to display the results. The primary purpose is to create a visually interesting, lo-fi collection of album art suitable for e-ink displays or other low-color environments.

## 2. Objectives

*   To create a simple, efficient tool for generating a personalized collection of dithered album art.
*   To interact with the public Last.fm API to retrieve user data.
*   To perform basic image manipulation (resizing and dithering) in Go.
*   To produce a static HTML page as a browsable output.

## 3. Features

### 3.1. Last.fm API Integration
*   The application will take a Last.fm username as a command-line argument.
*   It will make API calls to the `user.getTopArtists` endpoint of the Last.fm API.
*   It will fetch the top 100 artists for the specified user.
*   For each artist, it will fetch their top album using the `artist.getTopAlbums` endpoint.
*   It will extract the URL for the album art (in the highest available resolution).

### 3.2. Image Downloading and Processing
*   The application will download the album art image from the URL provided by the API.
*   Each downloaded image will be resized to 200x200 pixels.
*   A dithering algorithm (e.g., Floyd-Steinberg) will be applied to convert the resized image to a 1-bit color depth (black and white).

### 3.3. File Storage
*   The processed (dithered) images will be saved to a local directory named `output/images/`.
*   Each image will be saved in a common format like PNG.
*   The filename for each image will be in the format: `[Artist Name] - [Album Name].png`. Invalid filename characters will be sanitized.

### 3.4. Web Page Generation
*   After all images are processed, the application will generate a static `index.html` file in the `output/` directory.
*   This HTML file will display all the generated dithered images.
*   Each image will be displayed with the artist and album name beneath it.
*   The layout will be a simple grid.

### 3.5. API Response Caching
*   To speed up development and testing, the application will cache JSON responses from the Last.fm API.
*   Responses will be stored in a local `cache` directory.
*   If a valid cached response exists for a request, it will be used, skipping the live API call.
*   A command-line flag (e.g., `--no-cache`) will allow forcing a refresh of all data from the API.

## 4. Out of Scope

*   **User Interface (GUI):** This is a command-line-only application. There will be no graphical user interface for configuration or execution.
*   **Authentication:** The application will use a public Last.fm API key provided via configuration. It will not handle OAuth or user-level authentication.
*   **Image Caching:** While API responses will be cached, the images themselves will be downloaded on every run.
*   **Advanced Configuration:** Users will only be able to specify their username. API keys and other constants will be hardcoded or set in a simple config file.
*   **Web Server:** The application will only generate static files. It will not run a web server to serve the `index.html` page.

## 5. Technical Requirements

*   **Language:** Go
*   **API:** Last.fm Public API (v2.0)
*   **Image Processing:** Standard Go image libraries (e.g., `image`, `image/draw`) and a suitable dithering library or implementation.
*   **Dependencies:** All dependencies will be managed using Go modules.

## 6. User Flow

1.  The user obtains a Last.fm API key.
2.  The user runs the application from the command line, providing their Last.fm username and API key as arguments (e.g., `go run main.go -user=someuser -api_key=somekey`).
3.  The application prints status updates to the console (e.g., "Fetching top 100 artists for user 'someuser'...", "Processing artist X/100...").
4.  The application creates an `output/images/` directory.
5.  As images are downloaded and processed, they are saved into the `output/images/` directory.
6.  Once all images are processed, the application generates an `output/index.html` file.
7.  The user can open the `output/index.html` file in a web browser to view the gallery of dithered album art.

## 7. Future Considerations

*   Allowing users to specify the number of artists to fetch.
*   Implementing different dithering algorithms.
*   Adding support for different image output sizes.
*   Creating a more sophisticated web page with filtering or search capabilities.
*   Packaging the application as a distributable binary for different operating systems.
