package templates

import (
	"bytes"
	"fmt"
	"html/template"
	"path/filepath"

	"forum/helper"
)

type Renderer struct {
	pages map[string]*template.Template
}

func New(dir string) (*Renderer, error) {
	funcs := template.FuncMap{
		"lines":   helper.Lines,
		"preview": helper.Preview,
	}

	pageFiles := map[string][]string{
		"main_page": {
			"pages/main_page.html",
			"partials/category_icons.html",
			"partials/pagination.html",
			"partials/reaction_controls.html",
			"partials/post_preview.html",
			"partials/timestamp.html",
		},

		"category": {
			"pages/category_page.html",
			"partials/category_icons.html",
			"partials/pagination.html",
			"partials/reaction_controls.html",
			"partials/post_preview.html",
			"partials/timestamp.html",
		},

		"search": {
			"pages/search_page.html",
			"partials/category_icons.html",
			"partials/pagination.html",
			"partials/reaction_controls.html",
			"partials/post_preview.html",
			"partials/timestamp.html",
		},

		"post": {
			"pages/post_page.html",
			"partials/reaction_controls.html",
			"partials/timestamp.html",
		},

		"login": {"pages/login_page.html"},

		"register": {"pages/register_page.html"},

		"error": {"pages/error_page.html"},

		"profile_page": {"pages/profile_page.html"},
	}

	pages := make(map[string]*template.Template, len(pageFiles))
	for name, files := range pageFiles {
		paths := []string{filepath.Join(dir, "layout", "base.html")}
		for _, file := range files {
			paths = append(paths, filepath.Join(dir, file))
		}
		page, err := template.New("base.html").Funcs(funcs).ParseFiles(paths...)
		if err != nil {
			return nil, fmt.Errorf("load %s template: %w", name, err)
		}
		pages[name] = page
	}

	return &Renderer{pages: pages}, nil
}

func (r *Renderer) Render(page string, data any) ([]byte, error) {
	tmpl, ok := r.pages[page]
	if !ok {
		return nil, fmt.Errorf("unknown page %q", page)
	}

	var output bytes.Buffer
	if err := tmpl.ExecuteTemplate(&output, "base.html", data); err != nil {
		return nil, fmt.Errorf("render %q: %w", page, err)
	}
	return output.Bytes(), nil
}
