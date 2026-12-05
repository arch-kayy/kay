package main

import (
	"bytes"
	"html"
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testTemplates(t *testing.T) *template.Template {
	t.Helper()

	tmpl, err := template.ParseFiles(
		"templates/index.html",
		"templates/project.html",
		"templates/not-found.html",
	)
	if err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	return tmpl
}

func TestProjectDetailRoutes(t *testing.T) {
	handler := newHandler(testTemplates(t), portfolioData())

	for _, item := range projects {
		t.Run(item.Slug, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/projects/"+item.Slug, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			body := response.Body.String()
			for _, expected := range []string{
				item.Name,
				"Additional project details are not available yet.",
				`href="/">Back to portfolio</a>`,
			} {
				if !strings.Contains(body, expected) {
					t.Errorf("response missing %q", expected)
				}
			}
			if strings.Contains(body, "project-detail-section") {
				t.Error("empty project details should not render empty sections")
			}
		})
	}
}

func TestProjectDetailLinksOnLandingPage(t *testing.T) {
	handler := newHandler(testTemplates(t), portfolioData())
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	if strings.Contains(body, "<h4><a") {
		t.Error("project names should not be links")
	}
	for _, item := range projects {
		link := `href="/projects/` + item.Slug + `">View project details</a>`
		if !strings.Contains(body, link) {
			t.Errorf("landing page missing detail link for %q", item.Name)
		}
	}
}

func TestUnknownProjectRouteRendersTerminal404(t *testing.T) {
	handler := newHandler(testTemplates(t), portfolioData())
	request := httptest.NewRequest(http.MethodGet, "/projects/not-a-project", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	body := response.Body.String()
	for _, expected := range []string{
		"Project not found",
		"/projects/not-a-project",
		`href="/">Back to portfolio</a>`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("404 response missing %q", expected)
		}
	}
}

func TestProjectRouteRejectsUnsupportedMethods(t *testing.T) {
	handler := newHandler(testTemplates(t), portfolioData())
	request := httptest.NewRequest(http.MethodPost, "/projects/educationlearn", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if got := response.Header().Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow = %q, want %q", got, "GET, HEAD")
	}
}

func TestProjectTemplateRendersOptionalStructuredDetails(t *testing.T) {
	item := project{
		Slug: "sample",
		Name: "Sample",
		Details: projectDetails{
			Sections: []projectSection{
				{
					Command:    "cat features.md",
					Title:      "Features",
					Paragraphs: []string{"A verified project description."},
					Items:      []string{"A real feature"},
					Images: []projectImage{
						{Src: "/static/projects/sample.png", Alt: "Sample interface", Caption: "Interface screenshot"},
					},
				},
			},
			Links: []projectLink{
				{Label: "Repository", URL: "https://example.test/repository"},
			},
		},
	}

	var body bytes.Buffer
	if err := testTemplates(t).ExecuteTemplate(&body, "project.html", item); err != nil {
		t.Fatalf("render project template: %v", err)
	}
	for _, expected := range []string{
		"cat features.md",
		"A verified project description.",
		"A real feature",
		`alt="Sample interface"`,
		"Interface screenshot",
		`href="https://example.test/repository"`,
	} {
		if !strings.Contains(body.String(), expected) {
			t.Errorf("project page missing %q", expected)
		}
	}

	if strings.Contains(body.String(), "Additional project details are not available yet.") {
		t.Error("populated project details should not show the unavailable notice")
	}
}

func TestTechnologyCategoriesAndIcons(t *testing.T) {
	data := portfolioData()
	expectedLanguages := []struct {
		category string
		items    []string
	}{
		{"Currently Using", []string{"C", "C++", "Rust", "Go", "Bash", "TypeScript", "Python", "JavaScript"}},
		{"Currently Exploring", []string{"C#"}},
		{"Previously Used / Experimented", []string{"Assembly", "Ruby", "Lua", "Java", "Swift", "Kotlin", "Dart", "PHP"}},
	}
	if len(data.Languages) != len(expectedLanguages) {
		t.Fatalf("language category count = %d, want %d", len(data.Languages), len(expectedLanguages))
	}
	for index, category := range data.Languages {
		expected := expectedLanguages[index]
		if category.Name != expected.category || len(category.Items) != len(expected.items) {
			t.Fatalf("language category[%d] = %q with %d items, want %q with %d",
				index, category.Name, len(category.Items), expected.category, len(expected.items))
		}
		for itemIndex, item := range category.Items {
			if item.Name != expected.items[itemIndex] {
				t.Errorf("language %q item[%d] = %q, want %q", category.Name, itemIndex, item.Name, expected.items[itemIndex])
			}
			if _, err := os.Stat(filepath.Join("static", "icons", item.Icon)); err != nil {
				t.Errorf("language icon %q: %v", item.Icon, err)
			}
		}
	}

	expectedFrameworks := []struct {
		category string
		items    []technology
	}{
		{"Currently Using", []technology{{Name: "React", Icon: "react.svg"}, {Name: "Next.js", Icon: "nextjs.svg"}}},
		{"Currently Exploring", []technology{{Name: "ASP.NET Core", Icon: "aspnet-core.svg"}}},
		{"Previously Used / Experimented", []technology{
			{Name: "Spring Boot", Icon: "spring-boot.svg"},
			{Name: "Ruby on Rails", Icon: "rails.svg"},
			{Name: "Laravel", Icon: "laravel.svg"},
			{Name: "Flutter", Icon: "flutter.svg"},
			{Name: "ASP.NET Framework (Classic)", Icon: "aspnet-framework.svg"},
		}},
	}
	if len(data.Frameworks) != len(expectedFrameworks) {
		t.Fatalf("framework category count = %d, want %d", len(data.Frameworks), len(expectedFrameworks))
	}
	for index, category := range data.Frameworks {
		expected := expectedFrameworks[index]
		if category.Name != expected.category || len(category.Items) != len(expected.items) {
			t.Fatalf("framework category[%d] = %q with %d items, want %q with %d",
				index, category.Name, len(category.Items), expected.category, len(expected.items))
		}
		for itemIndex, item := range category.Items {
			expectedItem := expected.items[itemIndex]
			if item != expectedItem {
				t.Errorf("framework %q item[%d] = %+v, want %+v", category.Name, itemIndex, item, expectedItem)
			}
			if item.Icon != "" {
				if _, err := os.Stat(filepath.Join("static", "icons", item.Icon)); err != nil {
					t.Errorf("framework icon %q: %v", item.Icon, err)
				}
			}
		}
	}
}

func TestTechnologySectionsRenderInOrder(t *testing.T) {
	handler := newHandler(testTemplates(t), portfolioData())
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	body := html.UnescapeString(response.Body.String())

	expectedOrder := []string{
		`<h3 class="technology-category-title">Currently Using</h3>`,
		`<span>C</span>`, `<span>C++</span>`, `<span>Rust</span>`, `<span>Go</span>`,
		`<span>Bash</span>`, `<span>TypeScript</span>`, `<span>Python</span>`, `<span>JavaScript</span>`,
		`<h3 class="technology-category-title">Currently Exploring</h3>`,
		`<span>C#</span>`,
		`<h3 class="technology-category-title">Previously Used / Experimented</h3>`,
		`<span>Assembly</span>`, `<span>Ruby</span>`, `<span>Lua</span>`, `<span>Java</span>`,
		`<span>Swift</span>`, `<span>Kotlin</span>`, `<span>Dart</span>`, `<span>PHP</span>`,
		`<h3 class="technology-category-title">Currently Using</h3>`,
		`<span>React</span>`, `<span>Next.js</span>`,
		`<h3 class="technology-category-title">Currently Exploring</h3>`,
		`<span>ASP.NET Core</span>`,
		`<h3 class="technology-category-title">Previously Used / Experimented</h3>`,
		`<span>Spring Boot</span>`, `<span>Ruby on Rails</span>`, `<span>Laravel</span>`,
		`<span>Flutter</span>`, `<span>ASP.NET Framework (Classic)</span>`,
	}
	lastIndex := -1
	for _, item := range expectedOrder {
		index := strings.Index(body[lastIndex+1:], item)
		if index < 0 {
			t.Errorf("technology content %q is missing or out of order", item)
			continue
		}
		lastIndex += index + 1
	}

	if strings.Contains(response.Body.String(), `src="/static/icons/"`) {
		t.Error("technology without an icon should not render an empty icon path")
	}
	classicIndex := strings.Index(body, `<span>ASP.NET Framework (Classic)</span>`)
	if classicIndex < 0 {
		t.Fatal("ASP.NET Framework (Classic) entry is missing")
	}
	classicStart := strings.LastIndex(body[:classicIndex], `<li class="language-item">`)
	classicEndOffset := strings.Index(body[classicIndex:], `</li>`)
	if classicStart < 0 || classicEndOffset < 0 {
		t.Fatal("ASP.NET Framework (Classic) entry markup is incomplete")
	}
	classicMarkup := body[classicStart : classicIndex+classicEndOffset]
	if !strings.Contains(classicMarkup, `src="/static/icons/aspnet-framework.svg"`) {
		t.Error("ASP.NET Framework (Classic) should render its legacy ASP.NET icon")
	}
	if strings.Contains(classicMarkup, `aspnet-core.svg`) {
		t.Error("ASP.NET Framework (Classic) should not use the ASP.NET Core icon")
	}

	frameworks := response.Body.String()
	if !strings.Contains(frameworks, `data-command="cat frameworks-and-libraries.md"`) {
		t.Error("frameworks section is missing its terminal command")
	}
	if count := strings.Count(frameworks, "cat frameworks-and-libraries.md"); count != 2 {
		t.Errorf("frameworks command occurs %d times in markup, want one attribute and one text node", count)
	}
	if strings.Contains(frameworks, `<h2 id="frameworks-title"`) {
		t.Error("frameworks section should not render a visible heading")
	}
	lastSectionIndex := -1
	for _, id := range []string{
		"intro", "languages", "frameworks", "projects",
		"environment", "expertise", "interests", "contact",
	} {
		index := strings.Index(frameworks, `id="`+id+`"`)
		if index <= lastSectionIndex {
			t.Errorf("landing page section %q is missing or out of order", id)
		}
		lastSectionIndex = index
	}
}

func TestProjectCategoryOrder(t *testing.T) {
	expected := []struct {
		category string
		name     string
	}{
		{"Personal Projects", "Personal Chromium-based browser"},
		{"Personal Projects", "Arch Linux configuration"},
		{"Personal Projects", "Nursora"},
		{"Client Projects", "Learning Management System"},
		{"Academic Projects", "EducationLearn"},
		{"Academic Projects", "InfoHub"},
	}
	if len(projects) != len(expected) {
		t.Fatalf("project count = %d, want %d", len(projects), len(expected))
	}
	for index, item := range projects {
		if item.Category != expected[index].category || item.Name != expected[index].name {
			t.Errorf("project[%d] = (%q, %q), want (%q, %q)",
				index, item.Category, item.Name, expected[index].category, expected[index].name)
		}
	}

	handler := newHandler(testTemplates(t), portfolioData())
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	body := html.UnescapeString(response.Body.String())

	if strings.Count(body, "project-category-title--separated") != 2 {
		t.Errorf("category separators = %d, want one between each of three categories",
			strings.Count(body, "project-category-title--separated"))
	}

	lastIndex := -1
	for _, name := range []string{
		"Personal Projects", "Personal Chromium-based browser", "Arch Linux configuration",
		"Nursora", "Client Projects", "Learning Management System", "Academic Projects", "EducationLearn", "InfoHub",
	} {
		index := strings.Index(body, name)
		if index <= lastIndex {
			t.Errorf("project category content %q is missing or out of order", name)
		}
		if strings.Count(body, name) != 1 {
			t.Errorf("project category content %q appears %d times, want once", name, strings.Count(body, name))
		}
		lastIndex = index
	}
}

func TestEnvironmentSectionRows(t *testing.T) {
	handler := newHandler(testTemplates(t), portfolioData())
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	body := response.Body.String()
	expectedRows := []string{
		`<div><dt>Editors</dt><dd>Vim, Neovim, Emacs, VS Code</dd></div>`,
		`<div><dt>Second Brain</dt><dd>Org mode / Org-roam</dd></div>`,
		`<div><dt>Shells</dt><dd>Bash, Zsh</dd></div>`,
		`<div><dt>Containerization</dt><dd>Docker, Podman</dd></div>`,
		`<div><dt>Version Control</dt><dd>Git</dd></div>`,
		`<div><dt>Platforms</dt><dd>GitLab, Forgejo, Codeberg</dd></div>`,
	}
	lastIndex := strings.Index(body, `<dl class="config-list">`)
	for _, row := range expectedRows {
		index := strings.Index(body[lastIndex:], row)
		if index < 0 {
			t.Errorf("environment section missing row %q", row)
			continue
		}
		lastIndex += index + len(row)
	}

	versionControlIndex := strings.Index(body, expectedRows[4])
	platformsIndex := strings.Index(body, expectedRows[5])
	if versionControlIndex >= 0 && platformsIndex >= 0 &&
		strings.TrimSpace(body[versionControlIndex+len(expectedRows[4]):platformsIndex]) != "" {
		t.Error("Platforms row should immediately follow Version Control")
	}
}
