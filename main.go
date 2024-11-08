package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
)

var templates = template.Must(template.ParseFiles("templates/index.html", "templates/result.html"))

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Home page handler
// Home page handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}
	if err := templates.ExecuteTemplate(w, "index.html", nil); err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}

// ASCII Art handler
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate input
	if text == "" || banner == "" {
		http.Error(w, "Missing text or banner", http.StatusBadRequest)
		return
	}

	art, err := generateAsciiArt(text, banner)
	if err != nil {
		http.Error(w, "Error generating ASCII art", http.StatusInternalServerError)
		return
	}

	if err := templates.ExecuteTemplate(w, "result.html", art); err != nil {
		http.Error(w, "Error rendering result", http.StatusInternalServerError)
	}
}

// LocateLines calculates line positions in the ASCII banner file for each character.
func LocateLines(input string) [][]int {
	myString := strings.ReplaceAll(input, "\\n", "\n")
	myArray := strings.Split(myString, "\n")
	lines := make([][]int, len(myArray))

	for i, word := range myArray {
		lines[i] = []int{}
		for _, letter := range word {
			line := int(letter)
			lineFromText := (line-32)*9 + 2
			lines[i] = append(lines[i], lineFromText)
		}
	}
	return lines
}

// PrintLinesFromArray reads lines from the banner file and constructs ASCII art based on `lineNumbers`.
func PrintLinesFromArray(filename string, lineNumbers [][]int) ([]string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var lines []string
	if runtime.GOOS == "windows" {
		normalizedContent := strings.ReplaceAll(string(content), "\r\n", "\n")
		lines = strings.Split(normalizedContent, "\n")
	} else {
		lines = strings.Split(string(content), "\n")
	}

	var outputLines []string
	for _, lineArray := range lineNumbers {
		for i := 0; i < 8; i++ {
			if len(lineArray) == 0 {
				outputLines = append(outputLines, "")
				break
			}
			var currentLine string
			for j := 0; j < len(lineArray); j++ {
				currentLine += lines[lineArray[j]-1]
				lineArray[j]++
			}
			outputLines = append(outputLines, currentLine)
		}
	}
	return outputLines, nil
}

// generateAsciiArt generates ASCII art from input text and banner.
func generateAsciiArt(text, banner string) (string, error) {
	// Get line numbers for each letter based on the input text.
	lineNumbers := LocateLines(text)

	// Construct the path for the banner file based on the selected banner.
	bannerFile := fmt.Sprintf("banners/%s.txt", banner)

	// Read and construct ASCII art lines from the banner file.
	asciiLines, err := PrintLinesFromArray(bannerFile, lineNumbers)
	if err != nil {
		return "", err
	}

	// Join the ASCII art lines into a single string and return.
	return strings.Join(asciiLines, "\n"), nil
}
