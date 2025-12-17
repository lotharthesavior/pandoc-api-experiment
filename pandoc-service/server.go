package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

var mediaTypeToPandoc = map[string]string{
	"application/pdf":  "pdf",
	"text/html":        "html",
	"text/markdown":    "markdown",
	"text/plain":       "plain",
	"application/json": "json",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": "docx",
	"application/epub+zip":                   "epub",
	"application/x-latex":                    "latex",
	"application/vnd.oasis.opendocument.text": "odt",
	"application/rtf":                        "rtf",
}

func getPandocFormat(mediaType string) string {
	if format, ok := mediaTypeToPandoc[mediaType]; ok {
		return format
	}
	return mediaType
}

func pandocConvert(inputFile, outputFile, from, to string) error {
	args := []string{"-f", from, "-o", outputFile, inputFile}

	if to != "pdf" {
		args = append([]string{"-f", from, "-t", to, "-o", outputFile, inputFile}, []string{}...)
		args = []string{"-f", from, "-t", to, "-o", outputFile, inputFile}
	}

	cmd := exec.Command("pandoc", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pandoc error: %v - %s", err, string(output))
	}
	return nil
}

func handleConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST is supported", http.StatusBadRequest)
		return
	}

	contentType := r.Header.Get("Content-Type")
	accept := r.Header.Get("Accept")

	if contentType == "" || accept == "" {
		http.Error(w, "Content-Type and Accept headers are required", http.StatusBadRequest)
		return
	}

	inputType := getPandocFormat(contentType)
	outputType := getPandocFormat(accept)

	fmt.Printf("Converting: %s -> %s\n", inputType, outputType)

	timestamp := time.Now().UnixNano()
	inputFile := filepath.Join("/tmp", fmt.Sprintf("in-%d", timestamp))
	outputFile := filepath.Join("/tmp", fmt.Sprintf("out-%d", timestamp))

	if outputType == "pdf" {
		outputFile += ".pdf"
	}

	defer os.Remove(inputFile)
	defer os.Remove(outputFile)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read request body: %v", err), http.StatusInternalServerError)
		return
	}

	if err := os.WriteFile(inputFile, body, 0644); err != nil {
		http.Error(w, fmt.Sprintf("Failed to write input file: %v", err), http.StatusInternalServerError)
		return
	}

	if err := pandocConvert(inputFile, outputFile, inputType, outputType); err != nil {
		http.Error(w, fmt.Sprintf("Conversion failed: %v", err), http.StatusInternalServerError)
		return
	}

	result, err := os.ReadFile(outputFile)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read output file: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", accept)
	w.Write(result)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}

	http.HandleFunc("/", handleConvert)

	fmt.Printf("Server started on port %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
