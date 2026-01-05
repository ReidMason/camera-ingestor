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

// Supported file extensions (case-insensitive)
var RAW_PHOTO_EXTENSIONS = []string{".ARW", ".CR2", ".NEF", ".DNG", ".RAF"}
var JPEG_PHOTO_EXTENSIONS = []string{".JPG", ".JPEG"}
var VIDEO_EXTENSIONS = []string{".MP4", ".MOV", ".AVI"}

type Media struct {
	Name string
	Path string
}

// hasExtension checks if a file has one of the given extensions (case-insensitive)
func hasExtension(filename string, extensions []string) bool {
	ext := strings.ToUpper(filepath.Ext(filename))
	for _, validExt := range extensions {
		if ext == strings.ToUpper(validExt) {
			return true
		}
	}
	return false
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

func collectPhotos(photoSourcePath string) ([]string, error) {
	var photoFiles []string
	err := filepath.WalkDir(photoSourcePath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		if hasExtension(d.Name(), RAW_PHOTO_EXTENSIONS) || hasExtension(d.Name(), JPEG_PHOTO_EXTENSIONS) {
			photoFiles = append(photoFiles, path)
		}
		return nil
	})

	return photoFiles, err
}

func copyPhotos(photoFiles []string) {
	for i, filePath := range photoFiles {
		fileName := filepath.Base(filePath)

		destinationPath := ""
		if hasExtension(fileName, RAW_PHOTO_EXTENSIONS) {
			destinationPath = filepath.Join(OUTPUT_PATH, RAW_PHOTO_DESTINATION_FOLDER, fileName)
		} else if hasExtension(fileName, JPEG_PHOTO_EXTENSIONS) {
			destinationPath = filepath.Join(OUTPUT_PATH, JPEG_PHOTO_DESTINATION_FOLDER, fileName)
		} else {
			continue
		}

		// Check if file already exists in destination
		if _, err := os.Stat(destinationPath); err == nil {
			log.Printf("Skipping %d/%d (already exists): %s", i+1, len(photoFiles), fileName)
			continue
		}

		log.Printf("Copying %d/%d: %s", i+1, len(photoFiles), fileName)
		err := copyFile(filePath, destinationPath)
		if err != nil {
			log.Println("Error copying file", err)
			continue
		}
	}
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
		// Check if file already exists in destination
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
	photoSourcePath := filepath.Join(SD_CARD_PATH, PHOTO_SOURCE_FOLDER)
	videoSourcePath := filepath.Join(SD_CARD_PATH, VIDEO_SOURCE_FOLDER)

	createRequiredDirectories()

	// Collect all photo files recursively
	photoFiles, err := collectPhotos(photoSourcePath)
	if err != nil {
		log.Fatal("Failed to find photos", err)
	}

	log.Printf("Copying %d photos...", len(photoFiles))
	copyPhotos(photoFiles)

	videoFiles, err := collectVideos(videoSourcePath)
	if err != nil {
		log.Fatal("Failed to find videos", err)
	}

	log.Printf("Copying %d videos...", len(videoFiles))
	copyVideos(videoFiles)
}
