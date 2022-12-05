package persistence

import (
	"fmt"
	"github.com/google/uuid"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"log"
	"strings"
)

const (
	usersTable = "users"
	createUsersTable           = `
CREATE TABLE IF NOT EXISTS users(
    user_uuid VARCHAR(36) NOT NULL PRIMARY KEY, 
    username VARCHAR(32) NOT NULL UNIQUE, 
    password_hash VARCHAR(255) NOT NULL);`
	selectUsersTable           = `SELECT user_uuid, username, password_hash from users`
	upsertUsersTable = `
INSERT INTO users(user_uuid, username, password_hash) 
VALUES('{user_uuid}', '{username}', '{password_hash}') 
ON CONFLICT(user_uuid)
DO
UPDATE SET username='{username}', password_hash='{password_hash}';`
	deleteUsersTable = `DELETE FROM users WHERE user_uuid='{user_uuid}';`
)

var Users UserDao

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