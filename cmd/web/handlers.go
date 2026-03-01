package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"snippetbox.vinceb.net/internal/models"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        http.NotFound(w, r)
        return
    }

    snippets, err := app.snippets.Latest()
    if err != nil {
        app.serverError(w, r, err)
        return
    }

    data := app.newTemplateData(r)
    data.Snippets = snippets

    app.render(w, r, http.StatusOK, "home.tmpl.html", data)
}

func (app *application) snippetBox(w http.ResponseWriter, r *http.Request) {
    id := r.URL.Query().Get("id")
    if id == "" {
        app.notFound(w)
        return
    }
    v, err := strconv.Atoi(id)
    if err != nil || v < -1 {
        app.notFound(w)
        return
    }
    
    snippet, err := app.snippets.Get(v)
    if err != nil {
        if errors.Is(err, models.ErrNoRecord) {
            app.notFound(w)
        } else {
            app.serverError(w, r, err)
        }
        return
    }

    data := app.newTemplateData(r)
    data.Snippet = snippet
    app.render(w, r, http.StatusOK, "view.tmpl.html", data)
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
    if r.Method != "POST" {
        w.Header().Set("Allow", http.MethodPost)
        // http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
        // This is another way to accomplish virtually the same as above, just longer
        // w.WriteHeader(http.StatusMethodNotAllowed)
        // w.Write([]byte("Method not allowed"))
		app.clientError(w, http.StatusMethodNotAllowed)
        return
    }

    title := "Test Title"
    content := "test content"
    expires := 7

    id, err := app.snippets.Insert(title, content, expires)
    if err != nil {
        app.serverError(w, r, err)
        return
    }

    http.Redirect(w, r, fmt.Sprintf("/snippet/view?id=%d", id), http.StatusSeeOther)
}
