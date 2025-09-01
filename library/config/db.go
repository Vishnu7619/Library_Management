package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDb() {
	conStr := `host=localhost port=5432 user=postgres password=mngsd,g dbname=Library_management sslmode=disable `
	var err error
	DB, err = sql.Open("postgres", conStr)
	if err != nil {
		log.Fatal("Error opening database ", err)
	}
	err = DB.Ping()
	if err != nil {
		log.Fatal("Could not connect ", err)
	}
	fmt.Println("Connected to postgres")

}
