package persistence

import (
	"errors"
	"fmt"
	"github.com/google/uuid"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"log"
	"strings"
)

const (
	usersTable = "users"
	questionsTable = "questions"
	answersTable = "answers"
	questionAnswersTable = "question_answers"
	upvotesTable = "upvotes"

	createUsersTable           = `
CREATE TABLE IF NOT EXISTS users(
    user_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    username VARCHAR(32) NOT NULL UNIQUE, 
    password_hash VARCHAR(255) NOT NULL);`
	createQuestionsTable       = `
CREATE TABLE IF NOT EXISTS questions(
    question_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    user_uuid VARCHAR(36) NOT NULL, title VARCHAR(255) NOT NULL, 
    description VARCHAR(255) NOT NULL, created_at TIMESTAMP NOT NULL);`
	createAnswersTable         = `
CREATE TABLE IF NOT EXISTS answers(
    answer_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    user_uuid VARCHAR(36) NOT NULL, 
    content VARCHAR(255) NOT NULL, 
    created_at TIMESTAMP NOT NULL);`
	createQuestionAnswersTable = `
CREATE TABLE IF NOT EXISTS question_answers(
    question_uuid VARCHAR(36) NOT NULL, 
    answer_uuid VARCHAR(36) NOT NULL);`
	createUpvotesTable         = `
CREATE TABLE IF NOT EXISTS upvotes(
    upvote_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    question_uuid VARCHAR(36) NOT NULL, 
    answer_uuid VARCHAR(36) NOT NULL);`
	createSessionsTable         = `
CREATE TABLE IF NOT EXISTS sessions(
    user_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    token VARCHAR(36) NOT NULL;`

	selectUsersTable           = `SELECT user_uuid, username, password_hash from users`
	selectQuestionsTable       = `SELECT question_uuid, user_uuid, title, description, created_at from questions`
	selectAnswersTable         = `SELECT answer_uuid, user_uuid, content, created_at from answers`
	selectQuestionAnswersTable = `SELECT question_uuid, answer_uuid from question_answers`
	selectUpvotesTable         = `SELECT user_uuid, question_uuid, answer_uuid from upvotes`
	selectSessionsTable        = `SELECT user_uuid, token from sessions`

	upsertUsersTable = `
INSERT INTO users(user_uuid, username, password_hash) 
VALUES('{user_uuid}', '{username}', '{password_hash}') 
ON CONFLICT(user_uuid)
DO
UPDATE SET username='{username}', password_hash='{password_hash}'`
	upsertSessionsTable = `
INSERT INTO sessions(user_uuid, token) 
VALUES('{user_uuid}', '{token}') 
ON CONFLICT(user_uuid)
DO
UPDATE SET token='{token}'`

	deleteUsersTable = `DELETE FROM users WHERE user_uuid='{user_uuid}'`
	deleteSessionsTable = `DELETE FROM sessions WHERE user_uuid='{user_uuid}'`
)

var Users UserDao
var Questions QuestionDao
var Answers AnswerDao
var Upvotes UpvoteDao
var Sessions SessionDao

type UserDao interface {
	SelectUserByUserUuid(userUuid uuid.UUID) (models.User, bool)
	SelectUserByUsername(username string) (models.User, bool)
	UpsertUser(user models.User) error
	DeleteUser(userUuid uuid.UUID) error
}

type UserDaoImpl struct {
}

func (userDao UserDaoImpl) SelectUserByUserUuid(userUuid uuid.UUID) (models.User, bool) {
	selectQuery := fmt.Sprintf("%s WHERE user_uuid='%s';", selectUsersTable, userUuid)
	rows, err := DB.Query(selectQuery)
	if err != nil {
		log.Println("Unable to select row", err)
		return models.User{}, false
	}

	for rows.Next() {
		user := models.User{}
		err := rows.Scan(&user.UserUuid, &user.Username, &user.Password)
		if err != nil {
			log.Println("Unable to scan row", err)
			return models.User{}, false
		}
		return user, true
	}
	return models.User{}, false
}

func (userDao UserDaoImpl) SelectUserByUsername(username string) (models.User, bool) {
	selectQuery := fmt.Sprintf("%s WHERE username='%s';", selectUsersTable, username)
	rows, err := DB.Query(selectQuery)
	if err != nil {
		log.Println("Unable to select row", err)
		return models.User{}, false
	}

	for rows.Next() {
		user := models.User{}
		err := rows.Scan(&user.UserUuid, &user.Username, &user.Password)
		if err != nil {
			log.Println("Unable to scan row", err)
			return models.User{}, false
		}
		return user, true
	}
	return models.User{}, false
}

func (userDao UserDaoImpl) UpsertUser(user models.User) error {
	upsertQuery := upsertUsersTable
	upsertQuery = strings.ReplaceAll(upsertQuery, "{user_uuid}", user.UserUuid.String())
	upsertQuery = strings.ReplaceAll(upsertQuery, "{username}", user.Username)
	upsertQuery = strings.ReplaceAll(upsertQuery, "{password_hash}", user.Password)
	_, err := DB.Exec(upsertQuery)
	if err != nil {
		log.Println("Unable to upsert row", err)
		return err
	}
	return nil
}


func (userDao UserDaoImpl) DeleteUser(userUuid uuid.UUID) error {
	deleteQuery := strings.ReplaceAll(deleteUsersTable, "{user_uuid}", userUuid.String())
	_, err := DB.Exec(deleteQuery)
	if err != nil {
		log.Println("Unable to delete user", err)
	}
	return err
}

type QuestionDao interface {
	SelectQuestion(questionUuid uuid.UUID) models.Question
	UpsertQuestion(question models.Question) bool
	DeleteQuestion(questionUuid uuid.UUID) bool
}

type AnswerDao interface {
	SelectAnswer(answerUuid uuid.UUID) models.Answer
	UpsertAnswer(questionAnswers models.QuestionAnswers, answer models.Answer) bool
	DeleteAnswer(answerUuid uuid.UUID) bool
	SelectAnswers(questionUuid uuid.UUID) []models.Answer
}

type UpvoteDao interface {
	SelectUpvote(questionUuid uuid.UUID) []models.Upvote
}

type SessionDao interface {
	CreateSession(userUuid uuid.UUID) error
	DeleteSession(userUuid uuid.UUID) error
}

type SessionDaoImpl struct {

}

func (s SessionDaoImpl)SelectSession(userUuid uuid.UUID) (models.Session, bool) {
	selectQuery := fmt.Sprintf("%s WHERE user_uuid='%s';", selectUsersTable, userUuid)
	rows, err := DB.Query(selectQuery)
	if err != nil {
		log.Println("Unable to select row", err)
		return models.Session{}, false
	}

	for rows.Next() {
		session := models.Session{}
		err := rows.Scan(&session.UserUuid, &session.Token)
		if err != nil {
			log.Println("Unable to scan row", err)
			return models.Session{}, false
		}
		return session, true
	}
	return models.Session{}, false
}

func (s SessionDaoImpl)CreateSession(userUuid uuid.UUID) error {
	_, exists := s.SelectSession(userUuid)
	if exists {
		return errors.New("unable to create session that already exists")
	}

	upsertQuery := upsertSessionsTable
	upsertQuery = strings.ReplaceAll(upsertQuery, "{user_uuid}", userUuid.String())
	upsertQuery = strings.ReplaceAll(upsertQuery, "{token}", uuid.New().String())
	_, err := DB.Exec(upsertQuery)
	if err != nil {
		log.Println("Unable to upsert row", err)
		return err
	}
	return nil
}

func (s SessionDaoImpl)DeleteSession(userUuid uuid.UUID) error {
	deleteQuery := deleteSessionsTable
	deleteQuery = strings.ReplaceAll(deleteQuery, "{user_uuid}", userUuid.String())
	_, err := DB.Exec(deleteQuery)
	if err != nil {
		log.Println("Unable to delete row", err)
		return err
	}
	return nil
}



func init() {
	Users = UserDaoImpl{}
	err := connectDatabase()
	if err != nil {
		log.Println("Unable to connect database", err)
		return
	}

	dropTable(usersTable)
	dropTable(questionsTable)
	dropTable(answersTable)
	dropTable(questionAnswersTable)
	dropTable(upvotesTable)

	creatTable(usersTable, createUsersTable)
	creatTable(questionsTable, createQuestionsTable)
	creatTable(answersTable, createAnswersTable)
	creatTable(questionAnswersTable, createQuestionAnswersTable)
	creatTable(upvotesTable, createUpvotesTable)
}
