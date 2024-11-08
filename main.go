package main

import (
	"bufio"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
)

var templates = template.Must(template.ParseFiles("static/index.html", "pages/result.html"))

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)
	fmt.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}
	if err := templates.ExecuteTemplate(w, "index.html", nil); err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	if text == "" || banner == "" {
		http.Error(w, "Missing text or banner", http.StatusBadRequest)
		return
	}

	// Using the first implementation's ASCII art generation logic
	fontFile := fmt.Sprintf("banners/%s.txt", banner)
	result, err := printAsciiArt(text, fontFile)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating ASCII art: %v", err), http.StatusInternalServerError)
		return
	}

	// Pass the result to the template
	data := struct {
		AsciiArt string
	}{
		AsciiArt: strings.Join(result, "\n"),
	}

	if err := templates.ExecuteTemplate(w, "result.html", data); err != nil {
		http.Error(w, "Error rendering result", http.StatusInternalServerError)
	}
}

// Modified version of the first implementation's ASCII art generation
func printAsciiArt(word string, filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("font not available. You can choose between: standard, shadow, thinkertoy")
	}
	defer file.Close()

	// Handle newlines in input
	words := strings.Split(strings.ReplaceAll(word, "\r\n", "\n"), "\n")
	var allLines []string

	for wordIndex, currentWord := range words {
		if currentWord == "" {
			if wordIndex < len(words)-1 {
				allLines = append(allLines, "")
			}
			continue
		}

		lines := make([]string, 8) // Each letter has 8 lines in the ASCII art
		for _, letter := range currentWord {
			art, err := getAsciiArtForLetter(file, letter)
			if err != nil {
				return nil, fmt.Errorf("error reading ascii art for letter %c: %v", letter, err)
			}
			for j := 0; j < 8; j++ {
				lines[j] += art[j]
			}
		}
		allLines = append(allLines, lines...)

		// Add a blank line between words, except for the last word
		if wordIndex < len(words)-1 {
			allLines = append(allLines, "")
		}
	}

	return allLines, nil
}

func getAsciiArtForLetter(file *os.File, letter rune) ([]string, error) {
	if letter < 32 || letter > 126 {
		return nil, fmt.Errorf("character %c is not printable", letter)
	}

	line := int(letter)
	lineFromText := (line-32)*9 + 1

	_, err := file.Seek(0, 0)
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(file)

	// Skip to the correct starting line
	for i := 0; i < lineFromText; i++ {
		if !scanner.Scan() {
			return nil, fmt.Errorf("failed to find line %d for letter %c", lineFromText, letter)
		}
	}

	// Read the 8 lines for the character
	var asciiArt []string
	for i := 0; i < 8; i++ {
		if scanner.Scan() {
			asciiArt = append(asciiArt, scanner.Text())
		} else {
			return nil, fmt.Errorf("failed to read full ascii art for letter %c (expected 8 lines, got %d)", letter, i)
		}
	}

	return asciiArt, nil
}
