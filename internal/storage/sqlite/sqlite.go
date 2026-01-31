package sqlite

import (
	"database/sql"

	"github.com/swarup-sourav-tripathy/students-api/internal/config"
	_"github.com/mattn/go-sqlite3"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {
	db, err := sql.Open("sqlite3", cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER
	)`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{
		Db: db,
	},nil

}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {

	stat, err := s.Db.Prepare("INSERT INTO students(name, email, age) VALUES(?, ?, ?)")

	if err != nil {
		return 0, err
	}

	defer stat.Close()

	res, err := stat.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	lastId, err :=res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return lastId,nil

}