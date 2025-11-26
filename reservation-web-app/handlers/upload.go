package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reservation-web-app/config"
	"strings"
	"time"
)

// UploadFile handles file uploads for reservation documents
func UploadFile(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, "Configuration error", http.StatusInternalServerError)
		return
	}

	// Parse the multipart form
	err = r.ParseMultipartForm(cfg.MaxFileSize) // Max memory: 10MB by default
	if err != nil {
		http.Error(w, fmt.Sprintf("Could not parse form: %v", err), http.StatusBadRequest)
		return
	}

	// Get the file from the form data
	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		http.Error(w, fmt.Sprintf("Could not get file: %v", err), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file size
	if fileHeader.Size > cfg.MaxFileSize {
		http.Error(w, fmt.Sprintf("File too large: max %d bytes", cfg.MaxFileSize), http.StatusBadRequest)
		return
	}

	// Validate file type
	fileExtension := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExtensions := []string{".jpg", ".jpeg", ".png", ".pdf", ".doc", ".docx"}
	isValidType := false
	for _, ext := range allowedExtensions {
		if fileExtension == ext {
			isValidType = true
			break
		}
	}
	if !isValidType {
		http.Error(w, fmt.Sprintf("Invalid file type: %s. Allowed types: jpg, jpeg, png, pdf, doc, docx", fileExtension), http.StatusBadRequest)
		return
	}

	// Create uploads directory if it doesn't exist
	err = os.MkdirAll(cfg.UploadPath, os.ModePerm)
	if err != nil {
		http.Error(w, fmt.Sprintf("Could not create upload directory: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate unique filename to prevent conflicts
	filename := fmt.Sprintf("%d_%s", getFileTimestamp(), fileHeader.Filename)
	filepath := filepath.Join(cfg.UploadPath, filename)

	// Create destination file
	dst, err := os.Create(filepath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Could not create destination file: %v", err), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Copy uploaded file to destination
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, fmt.Sprintf("Could not save file: %v", err), http.StatusInternalServerError)
		return
	}

	// Return success response with file path
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"success": true, "filepath": "%s", "filename": "%s"}`, filepath, filename)
}

// getFileTimestamp returns current timestamp for generating unique filenames
func getFileTimestamp() int64 {
	return int64(time.Now().UnixNano())
}