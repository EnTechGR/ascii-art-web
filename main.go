package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
)


var templates = template.Must(template.ParseFiles("templates/index.html", "templates/result.html"))

func main() {
    // Serve static files from the 'static' directory
    http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))	
    http.Handle("/api/", http.StripPrefix("/api/", http.FileServer(http.Dir("api"))))
	

    // Handle root and form submission routes
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/ascii-art", asciiArtHandler)
	http.HandleFunc("/api/ascii-art", apiAsciiArtHandler)

    fmt.Println("Server started at http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}

// Home handler for displaying the form
func homeHandler(w http.ResponseWriter, r *http.Request) {
    // Check for unsupported paths
    if r.URL.Path != "/" {
        http.NotFound(w, r) // 404 Not Found
        return
    }
    // Handle only GET requests
    if r.Method != http.MethodGet {
        http.Error(w, "Invalid request method", http.StatusMethodNotAllowed) // 405 Method Not Allowed
        return
    }
    // Render the index page template
    if err := templates.ExecuteTemplate(w, "index.html", nil); err != nil {
        http.Error(w, "Error rendering template", http.StatusInternalServerError) // 500 Internal Server Error
    }
}

// Handler for generating ASCII art
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Invalid request method", http.StatusMethodNotAllowed) // 405 Method Not Allowed
        return
    }

    text := r.FormValue("text")
    banner := r.FormValue("banner")

    if text == "" || banner == "" {
        http.Error(w, "Missing text or banner", http.StatusBadRequest) // 400 Bad Request
        return
    }

    // Use the banner file to generate ASCII art
    fontFile := fmt.Sprintf("banners/%s.txt", banner)
    result, err := printAsciiArt(text, fontFile)
    if err != nil {
        http.Error(w, fmt.Sprintf("Error generating ASCII art: %v", err), http.StatusInternalServerError) // 500 Internal Server Error
        return
    }

    // Pass the ASCII art result to the result page template
    data := struct {
        AsciiArt string
    }{
        AsciiArt: strings.Join(result, "\n"),
    }

    // Render the result page
    if err := templates.ExecuteTemplate(w, "result.html", data); err != nil {
        http.Error(w, "Error rendering result", http.StatusInternalServerError) // 500 Internal Server Error
    }
}

// Handler for generating ASCII art via API and returning it in JSON format with formatted lines
func apiAsciiArtHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Invalid request method", http.StatusMethodNotAllowed) // 405 Method Not Allowed
        return
    }

    // Create a struct to hold the incoming JSON data
    var requestData struct {
        Text   string `json:"text"`
        Banner string `json:"banner"`
    }

    // Parse the JSON request body
    if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest) // 400 Bad Request
        return
    }

    // Check if text or banner are empty
    if requestData.Text == "" || requestData.Banner == "" {
        http.Error(w, "Missing text or banner", http.StatusBadRequest) // 400 Bad Request
        return
    }

    // Construct the font file path based on the banner
    fontFile := fmt.Sprintf("banners/%s.txt", requestData.Banner)
    result, err := printAsciiArt(requestData.Text, fontFile)
    if err != nil {
        http.Error(w, fmt.Sprintf("Error generating ASCII art: %v", err), http.StatusInternalServerError) // 500 Internal Server Error
        return
    }

    // Create JSON response with each line of ASCII art as a separate item in an array
    response := struct {
        AsciiArt []string `json:"ascii_art"`
    }{
        AsciiArt: result,
    }

    // Set content type to JSON and send the response
    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(response); err != nil {
        http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
    }
}


// Print ASCII art for the given text and banner
func printAsciiArt(word string, filename string) ([]string, error) {
    file, err := os.Open(filename)
    if err != nil {
        return nil, fmt.Errorf("font not available. You can choose between: standard, shadow, thinkertoy")
    }
    defer file.Close()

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
        if wordIndex < len(words)-1 {
            allLines = append(allLines, "")
        }
    }

    return allLines, nil
}

// Get ASCII art for a specific letter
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
