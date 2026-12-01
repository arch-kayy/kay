package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
)

type project struct {
	Name        string
	Description string
	Stack       string
	URL         string
}

type environmentItem struct {
	Name  string
	Value string
}

type contactItem struct {
	Name  string
	Value string
}

type language struct {
	Name string
	Icon string
}

type pageData struct {
	Languages   []language
	Projects    []project
	Environment []environmentItem
	Expertise   []string
	Interests   []string
	Contacts    []contactItem
}

func main() {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("parse page template: %v", err)
	}

	data := pageData{
		Languages: []language{
			{Name: "C", Icon: "c.svg"},
			{Name: "C++", Icon: "cplusplus.svg"},
			{Name: "Rust", Icon: "rust.svg"},
			{Name: "Go", Icon: "go.svg"},
			{Name: "Python", Icon: "python.svg"},
			{Name: "Java", Icon: "java.svg"},
			{Name: "Kotlin", Icon: "kotlin.svg"},
			{Name: "Dart", Icon: "dart.svg"},
			{Name: "JavaScript", Icon: "javascript.svg"},
			{Name: "TypeScript", Icon: "typescript.svg"},
			{Name: "PHP", Icon: "php.svg"},
			{Name: "Bash", Icon: "bash.svg"},
			{Name: "C#", Icon: "csharp.svg"},
			{Name: "Assembly", Icon: "assembly-cpu.svg"},
		},
		Projects: []project{
			{Name: "EducationLearn", Description: "Project details coming soon.", Stack: "Not listed"},
			{Name: "InfoHub", Description: "Project details coming soon.", Stack: "Not listed"},
			{Name: "LMS", Description: "Project details coming soon.", Stack: "Not listed"},
			{Name: "Nursora", Description: "Project details coming soon.", Stack: "Not listed"},
			{Name: "Personal Chromium-based browser", Description: "Project details coming soon.", Stack: "Not listed"},
			{Name: "Arch Linux configuration", Description: "Project details coming soon.", Stack: "Not listed"},
		},
		Environment: []environmentItem{
			{Name: "Operating System", Value: "Arch Linux"},
			{Name: "Window Manager", Value: "bspwm"},
			{Name: "Editors", Value: "Vim, Neovim, Emacs"},
			{Name: "Notes", Value: "Org mode / org-roam"},
			{Name: "Shells", Value: "Bash, Zsh"},
			{Name: "Version Control", Value: "Git"},
		},
		Expertise: []string{
			"Software development", "Web development", "Application development",
			"Backend and API development", "Cybersecurity",
			"Web application penetration testing", "Vulnerability research",
			"Linux administration",
		},
		Interests: []string{
			"Linux and Unix philosophy", "Systems programming", "Open-source software",
			"Terminal utilities", "Cybersecurity", "Reverse engineering",
			"Self-hosting", "Infrastructure and automation",
		},
		Contacts: []contactItem{
			{Name: "Email", Value: "Not provided"},
			{Name: "GitHub", Value: "Not provided"},
			{Name: "GitLab", Value: "Not provided"},
			{Name: "Codeberg", Value: "Not provided"},
		},
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			log.Printf("render page: %v", err)
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("portfolio server listening on %s", addr)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("serve portfolio: %v", err)
	}
}
