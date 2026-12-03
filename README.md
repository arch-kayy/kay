# Kay Portfolio

A terminal-inspired personal portfolio served with Go's standard library and
rendered with `html/template`. The full-page document uses standalone HTML,
CSS, and a small vanilla JavaScript command-typing sequence.

## Run locally

Install Go 1.22 or newer, then from this directory run:

```sh
go run .
```

Open [http://localhost:8080](http://localhost:8080). Set `PORT` to use a
different port:

```sh
PORT=3000 go run .
```

The HTML template is parsed when the server starts. Restart the Go process
after template changes; page and asset responses are marked `no-store`.

## Project layout

```text
.
├── main.go
├── projects.go
├── main_test.go
├── go.mod
├── templates/
│   ├── index.html
│   ├── not-found.html
│   └── project.html
└── static/
    ├── icons/
    ├── style.css
    └── script.js
```

`main.go` defines the HTTP routes and shared portfolio data. `projects.go`
contains project slugs and optional structured details; `/projects/{slug}`
uses one reusable template and omits empty detail sections. The index, project,
and 404 templates share `static/style.css`. The landing page's sequential
command reveal is in `static/script.js`; content remains available without
JavaScript and reduced-motion preferences display it immediately.

Project descriptions, stacks, links, screenshots, and additional documentation
remain placeholders until verified information is available.

Language SVGs are stored locally under `static/icons/`. Most are from
Devicon; the Assembly icon is from SVG Repo and the vscode-icons project.
License and source notices are in `static/icons/THIRD_PARTY_NOTICES.txt`.
