package db

import (
	"fmt"
	"log"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/jmoiron/sqlx"
)

func InitDB(server, port, database, user, password string) (*sqlx.DB, error) {
	var connString string
	if user == "" && password == "" {
		connString = fmt.Sprintf("server=%s;port=%s;database=%s;trusted_connection=yes;",
			server, port, database)
	} else {
		connString = fmt.Sprintf("server=%s;port=%s;database=%s;user id=%s;password=%s;",
			server, port, database, user, password)
	}

	db, err := sqlx.Open("sqlserver", connString)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	log.Println("Connected to MS SQL Server")
	return db, nil
}
