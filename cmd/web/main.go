package main

import (
	"database/sql"
	"flag"
	"html/template"
	"log/slog"
	"net/http"
	"os"

	"snippetbox.vinceb.net/internal/models"

	_ "github.com/go-sql-driver/mysql"
)

type config struct {
	addr string
	dsn string
}

type application struct {
	logger *slog.Logger
	snippets *models.SnippetModel
	templateCache map[string]*template.Template
}

var cfg = config{}

func main() {
	// addr := flag.String("addr", ":4000", "HTTP network address")
	flag.StringVar(&cfg.addr, "addr", ":4000", "HTTP network address")
	flag.StringVar(&cfg.dsn, "dsn", "web:password@tcp(127.0.0.1:3306)/snippetbox?parseTime=true", "MySQL Data source name")
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		AddSource: true,
	}))



	db, err := openDB(cfg.dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	// defer close so that, when shutting donw, db will be closed
	defer db.Close()

	snippets, err := models.NewSnippetModel(db)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	templateCache, err := NewTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	app := &application{
		logger: logger,
		snippets: snippets,
		templateCache: templateCache,
	}


	logger.Info("Starting Server...", slog.String("addr", cfg.addr))
	err = http.ListenAndServe(cfg.addr, app.routes())
	logger.Error(err.Error())
	os.Exit(1)
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
