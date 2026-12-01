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
├── go.mod
├── templates/
│   └── index.html
└── static/
    ├── icons/
    ├── style.css
    └── script.js
```

`main.go` defines the portfolio content and HTTP routes. `templates/index.html`
renders the document, while `static/style.css` and `static/script.js` provide
its responsive styling and sequential command reveal. All content remains
available without JavaScript, the sequence can be skipped, and reduced-motion
preferences display everything immediately. Project details, repositories,
and contact details are intentionally left as placeholders until real
information is available.

Language and processor SVGs are stored locally under `static/icons/` and are
from Simple Icons, Devicon (Java and C#), and Lucide (the generic processor
icon used for Assembly).
