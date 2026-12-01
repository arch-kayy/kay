package main

type project struct {
	Slug        string
	Name        string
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
		Slug:        "educationlearn",
		Name:        "EducationLearn",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "infohub",
		Name:        "InfoHub",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "lms",
		Name:        "LMS",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "nursora",
		Name:        "Nursora",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "personal-chromium-based-browser",
		Name:        "Personal Chromium-based browser",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
	{
		Slug:        "arch-linux-configuration",
		Name:        "Arch Linux configuration",
		Description: "Project details coming soon.",
		Stack:       "Not listed",
	},
}
