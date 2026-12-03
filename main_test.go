package main

import (
	"bytes"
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

func TestLanguageIconsExist(t *testing.T) {
	data := portfolioData()
	if len(data.Languages) != 16 {
		t.Fatalf("language count = %d, want 16", len(data.Languages))
	}

	for _, item := range data.Languages {
		t.Run(item.Name, func(t *testing.T) {
			if _, err := os.Stat(filepath.Join("static", "icons", item.Icon)); err != nil {
				t.Errorf("language icon %q: %v", item.Icon, err)
			}
		})
	}
}
