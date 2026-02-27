package models

import (
	"database/sql"
	"errors"
	"time"
)

var ErrNoRecord = errors.New("models: no matching record found")

type Snippet struct {
	ID int
	Title string
	Content string
	Created time.Time
	Expires    time.Time
}


type SnippetModel struct {
	DB *sql.DB
	InsertStmt *sql.Stmt
	GetStmt *sql.Stmt
}

func NewSnippetModel(db *sql.DB) (*SnippetModel, error) {
	insertStmt, err := db.Prepare(`INSERT INTO snippets (title, content, created, expires)
	VALUES(?, ?, UTC_TIMESTAMP(), DATE_ADD(UTC_TIMESTAMP(), INTERVAL ? DAY))`)
	if err != nil {
		return nil, err
	}
	
	getStmt, err := db.Prepare(`SELECT id, title, content, created, expires FROM snippets
	WHERE expires > UTC_TIMESTAMP() AND id = ?`)
	if err != nil {
		return nil, err
	}

	return &SnippetModel{DB: db, InsertStmt: insertStmt, GetStmt: getStmt}, nil
}


func (m *SnippetModel) Insert(title string, content string, expires int) (int, error) {
	// stmt := `INSERT INTO snippets (title, content, created, expires)
	// VALUES(?, ?, UTC_TIMESTAMP(), DATE_ADD(UTC_TIMESTAMP(), INTERVAL ? DAY))`
	// res, err := m.DB.Exec(stmt, title, content, expires)
	res, err := m.InsertStmt.Exec(title, content, expires)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	
	return int(id), nil
}

func (m *SnippetModel) Get(id int) (Snippet, error) {
	// stmt := `SELECT id, title, content, created, expires FROM snippets
	// WHERE expires > UTC_TIMESTAMP() AND id = ?`
	// row := m.DB.QueryRow(stmt, id)
	row := m.GetStmt.QueryRow(id)
	var s Snippet
	err := row.Scan(&s.ID, &s.Title, &s.Content, &s.Created, &s.Expires)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Snippet{}, ErrNoRecord
		} else {
			return Snippet{}, err
		}
	}

	return s, nil
}

func (m *SnippetModel) Latest() ([]Snippet, error) {
	stmt := `SELECT id, title, content, created, expires FROM snippets
	WHERE expires > UTC_TIMESTAMP() ORDER BY id DESC LIMIT 10`
	rows, err := m.DB.Query(stmt);
	if err != nil {
		return nil, err
	}
	// call defer close so that rows will close after finished
	defer rows.Close()
	
	var snippets []Snippet
	
	for rows.Next() {
		var s Snippet
		err := rows.Scan(&s.ID, &s.Title, &s.Content, &s.Created, &s.Expires)
		if err != nil {
			return nil, err
		}
		snippets = append(snippets, s)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}


	return snippets, nil
}