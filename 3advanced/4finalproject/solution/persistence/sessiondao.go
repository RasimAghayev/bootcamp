package persistence

import (
	"fmt"
	"github.com/google/uuid"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"log"
	"strings"
)

const (
	createSessionsTable         = `
CREATE TABLE IF NOT EXISTS sessions(
    token VARCHAR(36) NOT NULL PRIMARY KEY,
    user_uuid VARCHAR(36) NOT NULL);`
	selectSessionsTable        = `SELECT token, user_uuid from sessions`
	upsertSessionsTable = `
INSERT INTO sessions(token, user_uuid)
VALUES('{token}', '{user_uuid}');`

	deleteSessionsTable = `DELETE FROM sessions WHERE token='{token}';`
)

var Sessions SessionDao

type SessionDao interface {
	SelectSession(token uuid.UUID) (models.Session, bool)
	UpsertSession(userUuid uuid.UUID) (models.Session, error)
	DeleteSession(token uuid.UUID) error
}

type SessionDaoImpl struct {

}

func (s SessionDaoImpl)SelectSession(token uuid.UUID) (models.Session, bool) {
	selectQuery := fmt.Sprintf("%s WHERE token='%s';", selectSessionsTable, token)
	rows, err := DB.Query(selectQuery)
	if err != nil {
		log.Println("Unable to select row", err)
		return models.Session{}, false
	}

	for rows.Next() {
		session := models.Session{}
		err := rows.Scan(&session.Token, &session.UserUuid)
		if err != nil {
			log.Println("Unable to scan row", err)
			return models.Session{}, false
		}
		return session, true
	}
	return models.Session{}, false
}

func (s SessionDaoImpl)UpsertSession(userUuid uuid.UUID) (models.Session, error) {
	session := models.Session{
		UserUuid: userUuid,
		Token: uuid.New(),
	}
	upsertQuery := upsertSessionsTable
	upsertQuery = strings.ReplaceAll(upsertQuery, "{token}", session.Token.String())
	upsertQuery = strings.ReplaceAll(upsertQuery, "{user_uuid}", session.UserUuid.String())
	_, err := DB.Exec(upsertQuery)
	if err != nil {
		log.Println("Unable to upsert row", err)
		return models.Session{}, err
	}
	return session, nil
}

func (s SessionDaoImpl)DeleteSession(token uuid.UUID) error {
	deleteQuery := deleteSessionsTable
	deleteQuery = strings.ReplaceAll(deleteQuery, "{token}", token.String())
	_, err := DB.Exec(deleteQuery)
	if err != nil {
		log.Println("Unable to delete row", err)
		return err
	}
	return nil
}