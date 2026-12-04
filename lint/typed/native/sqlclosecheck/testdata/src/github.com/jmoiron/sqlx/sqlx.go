package sqlx

import "database/sql"

type DB struct {
	*sql.DB
}

type Rows struct {
	*sql.Rows
}

type Row struct {
	err error
}

type Stmt struct {
	*sql.Stmt
}

type NamedStmt struct {
	Params      []string
	QueryString string
	Stmt        *Stmt
}

func (db *DB) Queryx(query string, args ...interface{}) (*Rows, error) {
	r, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	return &Rows{Rows: r}, err
}

func (db *DB) Preparex(query string) (*Stmt, error) {
	s, err := db.DB.Prepare(query)
	if err != nil {
		return nil, err
	}
	return &Stmt{Stmt: s}, err
}

func (db *DB) PrepareNamed(query string) (*NamedStmt, error) {
	s, err := db.Preparex(query)
	if err != nil {
		return nil, err
	}
	return &NamedStmt{QueryString: query, Stmt: s}, nil
}

func (n *NamedStmt) Close() error {
	return n.Stmt.Close()
}

func (s *Stmt) QueryRowx(args ...interface{}) *Row {
	return &Row{}
}
