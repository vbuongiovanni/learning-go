package main

import (
	"html/template"
	"path/filepath"
	"time"

	"snippetbox.vinceb.net/internal/models"
)

// template functions:
func humanDate(t time.Time) string {
	return t.Format("02 Jan 2006 at 15:04")
}

// template function map:
var functions = template.FuncMap{
	"humanDate" : humanDate,
}

func NewTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}
	pages, err := filepath.Glob("./ui/html/pages/*.html")
	if err != nil {
		return nil, err
	}

	for _, page := range pages{
		name := filepath.Base(page)

		ts, err := template.New(name).Funcs(functions).ParseFiles("./ui/html/base.tmpl.html")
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
	CurrentYear int
	Snippet models.Snippet
	Snippets []models.Snippet
}

