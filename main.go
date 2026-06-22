package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

type pageData struct {
	Result string
}


func generateAscii(text, banner string) (string, error) {
	text = strings.ReplaceAll(text, "\r", "")
	text = strings.ReplaceAll(text, "\\n", "\n")

	words := strings.Split(text, "\n")

	banner = banner + ".txt"

	content, err := os.ReadFile(banner)
	if err != nil {
		return "", err
	}

	data := strings.ReplaceAll(string(content), "\r", "")
	lines := strings.Split(data, "\n")

	var result strings.Builder

	for _, word := range words {
		if word == "" {
			result.WriteString("\n")
			continue
		}

		for i := 1; i < 9; i++ {
			for _, char := range word {
				if char < 32 || char > 126 {
					return "", fmt.Errorf("invalid character")
				}

				index := (int(char) - 32) * 9 + i
				result.WriteString(lines[index])
			}
			result.WriteByte('\n')
		}
	}

	return result.String(), nil
}

func homepage(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "Execution error", http.StatusInternalServerError)
	}
}

func asciiPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	result, err := generateAscii(text, banner)
	if err != nil {
		if err.Error() == "invalid character" {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	data := pageData{
		Result: result,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Execution error", http.StatusInternalServerError)
	}
}

func main() {
	http.HandleFunc("/", homepage)
	http.HandleFunc("/ascii-art", asciiPage)

	fmt.Println("Server starting at http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Failed to start server:", err)
	}
}