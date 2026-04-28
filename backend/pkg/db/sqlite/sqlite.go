package sqlite

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func Connect(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	os.MkdirAll(dir, 0755)
	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return nil, err
	}
	db.Ping()
	return db, nil
}

func RunMigrations(db *sql.DB, migrationPath string) error {
	m, err := migrate.New("file://"+migrationPath, "sqlite3://file:"+os.Getenv("DB_PATH"))
	if err != nil {
		return migrateManual(db, migrationPath)
	}
	m.Up()
	return nil
}

func migrateManual(db *sql.DB, path string) error {
	files, _ := os.ReadDir(path)
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == ".sql" && filepath.Base(f.Name())[0] != '0' {
			continue
		}
		if !f.IsDir() && filepath.Ext(f.Name()) == ".sql" && filepath.Base(f.Name())[7:11] == "up" {
			content, _ := os.ReadFile(filepath.Join(path, f.Name()))
			db.Exec(string(content))
		}
	}
	return nil
}