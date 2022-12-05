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
    user_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    token VARCHAR(36) NOT NULL);`
	selectSessionsTable        = `SELECT user_uuid, token from sessions`
	upsertSessionsTable = `
INSERT INTO sessions(user_uuid, token) 
VALUES('{user_uuid}', '{token}') 
ON CONFLICT(user_uuid)
DO
UPDATE SET token='{token}';`

	deleteSessionsTable = `DELETE FROM sessions WHERE user_uuid='{user_uuid}';`
)

var Sessions SessionDao

type SessionDao interface {
	SelectSession(userUuid uuid.UUID) (models.Session, bool)
	UpsertSession(userUuid uuid.UUID) (models.Session, error)
	DeleteSession(userUuid uuid.UUID) error
}

type SessionDaoImpl struct {

}

func (s SessionDaoImpl)SelectSession(userUuid uuid.UUID) (models.Session, bool) {
	selectQuery := fmt.Sprintf("%s WHERE user_uuid='%s';", selectSessionsTable, userUuid)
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

func (s SessionDaoImpl)UpsertSession(userUuid uuid.UUID) (models.Session, error) {
	session := models.Session{
		UserUuid: userUuid,
		Token: uuid.New(),
	}
	upsertQuery := upsertSessionsTable
	upsertQuery = strings.ReplaceAll(upsertQuery, "{user_uuid}", session.UserUuid.String())
	upsertQuery = strings.ReplaceAll(upsertQuery, "{token}", session.Token.String())
	_, err := DB.Exec(upsertQuery)
	if err != nil {
		log.Println("Unable to upsert row", err)
		return models.Session{}, err
	}
	return session, nil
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