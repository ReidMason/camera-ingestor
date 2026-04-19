package main

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const SD_CARD_PATH = "/Volumes/Untitled"

const PHOTO_SOURCE_FOLDER = "DCIM"
const VIDEO_SOURCE_FOLDER = "PRIVATE/M4ROOT/CLIP"

const OUTPUT_PATH = "data"
const JPEG_PHOTO_DESTINATION_FOLDER = "photos/jpeg"
const RAW_PHOTO_DESTINATION_FOLDER = "photos/raw"
const VIDEO_DESTINATION_FOLDER = "videos"

var RAW_PHOTO_EXTENSIONS = []string{".ARW", ".CR2", ".NEF", ".DNG", ".RAF"}
var JPEG_PHOTO_EXTENSIONS = []string{".JPG", ".JPEG"}
var VIDEO_EXTENSIONS = []string{".MP4", ".MOV", ".AVI"}

type Filepath = string

type Media struct {
	Name string
	Path Filepath
}

type Move struct {
	Source      Filepath
	Destination Filepath
}

func hasExtension(filename string, extensions []string) bool {
	ext := strings.ToUpper(filepath.Ext(filename))
	for _, validExt := range extensions {
		if ext == strings.ToUpper(validExt) {
			return true
		}
	}
	return false
}

func copyFiles(files []Move) {
	for i, file := range files {
		if _, err := os.Stat(file.Destination); err == nil {
			log.Printf("Skipping %d/%d (already exists)", i+1, len(files))
			continue
		}

		log.Printf("Copying %d/%d", i+1, len(files))
		err := copyFile(file.Source, file.Destination)
		if err != nil {
			log.Printf("Error copying file from '%s' to '%s'", file.Source, file.Destination)
		}
	}
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	// Sync to ensure data is written to disk
	err = destFile.Sync()
	if err != nil {
		return err
	}

	return nil
}

func createRequiredDirectories() {
	os.MkdirAll(filepath.Join(OUTPUT_PATH, JPEG_PHOTO_DESTINATION_FOLDER), 0755)
	os.MkdirAll(filepath.Join(OUTPUT_PATH, RAW_PHOTO_DESTINATION_FOLDER), 0755)
	os.MkdirAll(filepath.Join(OUTPUT_PATH, VIDEO_DESTINATION_FOLDER), 0755)
}

func collectPhotos(photoSourcePath string) ([]Media, error) {
	var photoFiles []Media
	err := filepath.WalkDir(photoSourcePath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		if hasExtension(d.Name(), RAW_PHOTO_EXTENSIONS) || hasExtension(d.Name(), JPEG_PHOTO_EXTENSIONS) {
			photoFiles = append(photoFiles, Media{Name: d.Name(), Path: path})
		}

		return nil
	})

	return photoFiles, err
}

func collectVideos(videoSourcePath string) ([]Media, error) {
	videoPaths := make([]Media, 0)
	videoFiles, err := os.ReadDir(videoSourcePath)

	if err != nil {
		return videoPaths, err
	}

	for _, videoFile := range videoFiles {
		if videoFile.IsDir() || !hasExtension(videoFile.Name(), VIDEO_EXTENSIONS) {
			continue
		}

		filePath := filepath.Join(videoSourcePath, videoFile.Name())
		videoPaths = append(videoPaths, Media{Name: videoFile.Name(), Path: filePath})
	}

	return videoPaths, nil
}

func copyVideos(videoFiles []Media) {
	for i, file := range videoFiles {
		destinationPath := filepath.Join(OUTPUT_PATH, VIDEO_DESTINATION_FOLDER, file.Name)

		if _, err := os.Stat(destinationPath); err == nil {
			log.Printf("Skipping %d/%d (already exists): %s", i+1, len(videoFiles), file.Name)
			continue
		}

		log.Printf("Copying %d/%d: %s", i+1, len(videoFiles), file.Name)
		err := copyFile(file.Path, destinationPath)
		if err != nil {
			log.Println("Faoled to copy file", err)
			continue
		}
	}
}

func main() {
	log.Print("Starting camera import")
	photoSourcePath := filepath.Join(SD_CARD_PATH, PHOTO_SOURCE_FOLDER)
	videoSourcePath := filepath.Join(SD_CARD_PATH, VIDEO_SOURCE_FOLDER)

	createRequiredDirectories()

	log.Print("Collecting photo files")
	photoFiles, err := collectPhotos(photoSourcePath)
	if err != nil {
		log.Fatal("Failed to find photos", err)
	}

	rawPhotos := make([]Move, 0)
	jpegPhotos := make([]Move, 0)

	for _, photoFile := range photoFiles {
		destinationPath := ""
		if hasExtension(photoFile.Name, RAW_PHOTO_EXTENSIONS) {
			destinationPath = filepath.Join(OUTPUT_PATH, RAW_PHOTO_DESTINATION_FOLDER, photoFile.Name)
			rawPhotos = append(rawPhotos, Move{Source: photoFile.Path, Destination: destinationPath})
		} else if hasExtension(photoFile.Name, JPEG_PHOTO_EXTENSIONS) {
			destinationPath = filepath.Join(OUTPUT_PATH, JPEG_PHOTO_DESTINATION_FOLDER, photoFile.Name)
			jpegPhotos = append(jpegPhotos, Move{Source: photoFile.Path, Destination: destinationPath})
		} else {
			continue
		}
	}

	numRawPhotos := len(rawPhotos)
	if numRawPhotos > 0 {
		log.Printf("Copying %d raw photos...", numRawPhotos)
		copyFiles(rawPhotos)
	}

	numJpegPhotos := len(jpegPhotos)
	if numJpegPhotos > 0 {
		log.Printf("Copying %d jpeg photos...", numJpegPhotos)
		copyFiles(jpegPhotos)
	}

	log.Print("Collecting video files")
	videoFiles, err := collectVideos(videoSourcePath)
	if err != nil {
		log.Fatal("Failed to find videos", err)
	}

	numVideoFiles := len(videoFiles)
	if numVideoFiles > 0 {
		log.Printf("Copying %d videos...", len(videoFiles))
		copyVideos(videoFiles)
	}
}
