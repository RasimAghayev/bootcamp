package persistence

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"log"
)

const (
	host     = "localhost" // Default
	port     = 5432        // Default
	user     = "postgres"  // Default
	password = "postgres"  // Custom
	dbname   = "postgres"  // Default
)

var connectionInfo = fmt.Sprintf(
"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
host, port, user, password, dbname)

var DB *sql.DB

func init() {
	err := connectDatabase()
	if err != nil {
		log.Println("Unable to connect database", err)
		return
	}

	dropTable(questionsTable)
	dropTable(answersTable)
	dropTable(questionAnswersTable)

	creatTable(questionsTable, createQuestionsTable)
	creatTable(answersTable, createAnswersTable)
	creatTable(questionAnswersTable, createQuestionAnswersTable)
}

func connectDatabase() error {
	connectionInfo := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)
	db, err := sql.Open("postgres", connectionInfo)
	if err != nil {
		log.Println("Unable to open database connection", err)
		return err
	}
	DB = db
	return nil
}

func creatTable(tableName string, createQuery string) {
	_, err := DB.Exec(createQuery)
	if err != nil {
		log.Println("Unable to create database table", err)
		dropTable(tableName)
	}
}

func dropTable(tableName string) {
	query := fmt.Sprintf("DROP TABLE IF EXISTS %s;", tableName)
	_, err := DB.Exec(query)
	if err != nil {
		log.Println("Unable to drop database table", err)
	}
}
