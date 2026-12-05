package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
)

type environmentItem struct {
	Name  string
	Value string
}

type contactItem struct {
	Name  string
	Value string
}

type technology struct {
	Name string
	Icon string
}

type technologyCategory struct {
	Name  string
	Items []technology
}

type pageData struct {
	Languages   []technologyCategory
	Frameworks  []technologyCategory
	Projects    []project
	Environment []environmentItem
	Expertise   []string
	Interests   []string
	Contacts    []contactItem
}

type notFoundData struct {
	Path string
}

func main() {
	tmpl, err := template.ParseFiles(
		"templates/index.html",
		"templates/project.html",
		"templates/not-found.html",
	)
	if err != nil {
		log.Fatalf("parse page templates: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("portfolio server listening on %s", addr)
	if err := http.ListenAndServe(addr, newHandler(tmpl, portfolioData())); err != nil {
		log.Fatalf("serve portfolio: %v", err)
	}
}

func portfolioData() pageData {
	return pageData{
		Languages: []technologyCategory{
			{
				Name: "Currently Using",
				Items: []technology{
					{Name: "C", Icon: "c.svg"},
					{Name: "C++", Icon: "cplusplus.svg"},
					{Name: "Rust", Icon: "rust.svg"},
					{Name: "Go", Icon: "go.svg"},
					{Name: "Bash", Icon: "bash.svg"},
					{Name: "TypeScript", Icon: "typescript.svg"},
					{Name: "Python", Icon: "python.svg"},
					{Name: "JavaScript", Icon: "javascript.svg"},
				},
			},
			{
				Name: "Currently Exploring",
				Items: []technology{
					{Name: "C#", Icon: "csharp.svg"},
				},
			},
			{
				Name: "Previously Used / Experimented",
				Items: []technology{
					{Name: "Assembly", Icon: "assembly.svg"},
					{Name: "Ruby", Icon: "ruby.svg"},
					{Name: "Lua", Icon: "lua.svg"},
					{Name: "Java", Icon: "java.svg"},
					{Name: "Swift", Icon: "swift.svg"},
					{Name: "Kotlin", Icon: "kotlin.svg"},
					{Name: "Dart", Icon: "dart.svg"},
					{Name: "PHP", Icon: "php.svg"},
				},
			},
		},
		Frameworks: []technologyCategory{
			{
				Name: "Currently Using",
				Items: []technology{
					{Name: "React", Icon: "react.svg"},
					{Name: "Next.js", Icon: "nextjs.svg"},
				},
			},
			{
				Name: "Currently Exploring",
				Items: []technology{
					{Name: "ASP.NET Core", Icon: "aspnet-core.svg"},
				},
			},
			{
				Name: "Previously Used / Experimented",
				Items: []technology{
					{Name: "Spring Boot", Icon: "spring-boot.svg"},
					{Name: "Ruby on Rails", Icon: "rails.svg"},
					{Name: "Laravel", Icon: "laravel.svg"},
					{Name: "Flutter", Icon: "flutter.svg"},
					{Name: "ASP.NET Framework (Classic)", Icon: "aspnet-framework.svg"},
				},
			},
		},
		Projects: projects,
		Environment: []environmentItem{
			{Name: "Operating System", Value: "Arch Linux"},
			{Name: "Window Manager", Value: "bspwm"},
			{Name: "Editors", Value: "Vim, Neovim, Emacs, VS Code"},
			{Name: "Second Brain", Value: "Org mode / Org-roam"},
			{Name: "Shells", Value: "Bash, Zsh"},
			{Name: "Containerization", Value: "Docker, Podman"},
			{Name: "Version Control", Value: "Git"},
			{Name: "Platforms", Value: "GitLab, Forgejo, Codeberg"},
		},
		Expertise: []string{
			"Linux administration", "Vulnerability research", "Cybersecurity",
			"Web application penetration testing", "Backend and API development",
			"Software development", "Web development", "Application development",
		},
		Interests: []string{
			"Linux and Unix philosophy", "Open-source software", "Terminal utilities",
			"Cybersecurity", "Systems programming", "Self-hosting",
			"Reverse engineering", "Infrastructure and automation",
		},
		Contacts: []contactItem{
			{Name: "Email", Value: "Not provided"},
			{Name: "GitHub", Value: "Not provided"},
			{Name: "GitLab", Value: "Not provided"},
			{Name: "Codeberg", Value: "Not provided"},
		},
	}
}

func newHandler(tmpl *template.Template, data pageData) http.Handler {
	projectsBySlug := make(map[string]project, len(data.Projects))
	for _, item := range data.Projects {
		projectsBySlug[item.Slug] = item
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/projects/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		slug := strings.TrimPrefix(r.URL.Path, "/projects/")
		item, ok := projectsBySlug[slug]
		if !ok {
			renderTemplate(w, tmpl, "not-found.html", notFoundData{Path: r.URL.Path}, http.StatusNotFound)
			return
		}
		renderTemplate(w, tmpl, "project.html", item, http.StatusOK)
	})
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
		renderTemplate(w, tmpl, "index.html", data, http.StatusOK)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func renderTemplate(w http.ResponseWriter, tmpl *template.Template, name string, data any, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}
