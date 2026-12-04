package main

type project struct {
	Slug        string
	Name        string
	Category    string
	Description string
	Stack       string
	Details     projectDetails
}

type projectDetails struct {
	Sections []projectSection
	Links    []projectLink
}

type projectSection struct {
	Command    string
	Title      string
	Paragraphs []string
	Items      []string
	Images     []projectImage
}

type projectLink struct {
	Label string
	URL   string
}

type projectImage struct {
	Src     string
	Alt     string
	Caption string
}

var projects = []project{
	{
		Slug:        "personal-chromium-based-browser",
		Name:        "Personal Chromium-based browser",
		Category:    "Personal Projects",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "arch-linux-configuration",
		Name:        "Arch Linux configuration",
		Category:    "Personal Projects",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "nursora",
		Name:        "Nursora",
		Category:    "Personal Projects",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "lms",
		Name:        "Learning Management System",
		Category:    "Client Projects",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "educationlearn",
		Name:        "EducationLearn",
		Category:    "Academic Projects",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "infohub",
		Name:        "InfoHub",
		Category:    "Academic Projects",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
}
