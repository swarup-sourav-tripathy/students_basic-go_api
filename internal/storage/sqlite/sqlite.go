package sqlite

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/swarup-sourav-tripathy/students-api/internal/config"
	"github.com/swarup-sourav-tripathy/students-api/internal/types"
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

func (s *Sqlite) GetStudentById(id int64) (types.Student, error) {
	stat, err := s.Db.Prepare("SELECT id, name, email, age FROM students WHERE id = ? LIMIT 1")

	if err != nil {
		return types.Student{}, err
	}

	defer stat.Close()

	var student types.Student

	err = stat.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %s", fmt.Sprint(id))
		}
		return types.Student{}, fmt.Errorf("query error: %w", err)
	}

	return student, nil
}

func (s *Sqlite) GetStudents() ([]types.Student, error) {
	stat, err := s.Db.Prepare("SELECT id, name, email, age FROM students")
	if err != nil {
		return nil, err
	}

	defer stat.Close()

	rows, err := stat.Query()

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var students []types.Student

	for rows.Next() {
		var student types.Student

		err := rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return nil, err
		}

		students = append(students, student)
	}

	return students, nil
}

func (s *Sqlite) UpdateStudent(id int64, name string, email string, age int) (types.Student, error) {

	var student types.Student

	err := s.Db.QueryRow(
		"SELECT id, name, email, age FROM students WHERE id = ? LIMIT 1",
		id,
	).Scan(&student.Id, &student.Name, &student.Email, &student.Age)

	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %d", id)
		}
		return types.Student{}, err
	}

	stat, err := s.Db.Prepare(
		"UPDATE students SET name = ?, email = ?, age = ? WHERE id = ?",
	)
	if err != nil {
		return student, err 
	}
	defer stat.Close()

	_, err = stat.Exec(name, email, age, id)
	if err != nil {
		return student, err
	}

	student.Name = name
	student.Email = email
	student.Age = age

	return student, nil
}


func (s *Sqlite) DeleteStudent(id int64) error {
	stat, err := s.Db.Prepare("DELETE FROM students WHERE id = ?")
	if err != nil {
		return err
	}
	defer stat.Close()

	res, err := stat.Exec(id)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("no student found with id %d", id)
	}

	return nil
}