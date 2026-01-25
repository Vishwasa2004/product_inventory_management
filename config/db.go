package config

import (
	"database/sql"

	_ "github.com/lib/pq"
)

func ConnectDB() *sql.DB {
	db, _ := sql.Open(
		"postgres",
		"postgres://adminlocalhost/inven?sslmode=disable",
	)
	return db
}
