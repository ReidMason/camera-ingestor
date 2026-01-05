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

// copyFile copies a file from src to dst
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

func main() {
	photoSourcePath := filepath.Join(SD_CARD_PATH, PHOTO_SOURCE_FOLDER)
	videoSourcePath := filepath.Join(SD_CARD_PATH, VIDEO_SOURCE_FOLDER)

	os.MkdirAll(filepath.Join(OUTPUT_PATH, JPEG_PHOTO_DESTINATION_FOLDER), 0755)
	os.MkdirAll(filepath.Join(OUTPUT_PATH, RAW_PHOTO_DESTINATION_FOLDER), 0755)
	os.MkdirAll(filepath.Join(OUTPUT_PATH, VIDEO_DESTINATION_FOLDER), 0755)

	// Collect all photo files recursively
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
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Copying %d photos...", len(photoFiles))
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
		err = copyFile(filePath, destinationPath)
		if err != nil {
			log.Fatal(err)
			continue
		}
	}

	videoFiles, err := os.ReadDir(videoSourcePath)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Copying %d videos...", len(videoFiles))
	for i, file := range videoFiles {
		if file.IsDir() || !hasExtension(file.Name(), VIDEO_EXTENSIONS) {
			continue
		}

		filePath := filepath.Join(videoSourcePath, file.Name())
		destinationPath := filepath.Join(OUTPUT_PATH, VIDEO_DESTINATION_FOLDER, file.Name())

		// Check if file already exists in destination
		if _, err := os.Stat(destinationPath); err == nil {
			log.Printf("Skipping %d/%d (already exists): %s", i+1, len(videoFiles), file.Name())
			continue
		}

		log.Printf("Copying %d/%d: %s", i+1, len(videoFiles), file.Name())
		err = copyFile(filePath, destinationPath)
		if err != nil {
			log.Fatal(err)
			continue
		}
	}
}
