package main

import (
	"html/template"
	"path/filepath"

	"snippetbox.vinceb.net/internal/models"
)

func NewTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}
	pages, err := filepath.Glob("./ui/html/pages/*.html")
	if err != nil {
		return nil, err
	}

	for _, page := range pages{
		name := filepath.Base(page)

		ts, err := template.ParseFiles("./ui/html/base.tmpl.html")
		if err != nil {
			return nil, err
		}
		ts, err = ts.ParseGlob("./ui/html/partials/*.html")
		if err != nil {
			return nil, err
		}

		// parse files into template set
		ts, err = ts.ParseFiles(page)
		if err != nil {
			return nil, err
		}
		// add to map
		cache[name] = ts

	}

	return cache, nil

}

type templateData struct {
	Snippet models.Snippet
	Snippets []models.Snippet
}

