package main

import (
	"net/http"

	"github.com/justinas/alice"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static"))

		// register static file server
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))
	
	
    // Shorthand of route binding:
    mux.HandleFunc("/snippet/view", app.snippetBox)
    mux.HandleFunc("/snippet/create", app.snippetCreate)

	// mux.HandleFunc("/", home)
	// or:
	mux.Handle("/", http.HandlerFunc(app.home))


	standard := alice.New(app.recoverPanic, app.logRequest, secureHeader)
	return standard.Then(mux)

}