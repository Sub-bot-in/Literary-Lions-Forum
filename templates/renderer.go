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

	main_page, err := template.New("base.html").Funcs(funcs).ParseFiles(
		filepath.Join(dir, "layout", "base.html"),
		filepath.Join(dir, "pages", "main_page.html"),
		filepath.Join(dir, "partials", "category_icons.html"),
		filepath.Join(dir, "partials", "pagination.html"),
		filepath.Join(dir, "reaction_controls.html"),
	)
	if err != nil {
		return nil, fmt.Errorf("load main_page template: %w", err)
	}

	return &Renderer{pages: map[string]*template.Template{
		"main_page": main_page,
	}}, nil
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
