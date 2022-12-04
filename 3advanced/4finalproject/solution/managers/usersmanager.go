package managers

import (
	"errors"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/persistence"
	"log"
)

func SignUp(user models.User) (models.User, error) {
	_, exists := persistence.Users.SelectUserByUsername(user.Username)
	if exists {
		return models.User{}, errors.New("unable to sign up already existed user")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil  {
		log.Println("Unable to hash password", err)
		return models.User{}, err
	}
	user.UserUuid = uuid.New()
	user.Password = string(passwordHash)
	err = persistence.Users.UpsertUser(user)
	if err != nil {
		log.Println("Unable to upsert user", err)
		return models.User{}, err
	}
	return user, nil
}

func SignIn(user models.User) (models.User, models.Session, error) {
	selectedUser, exists := persistence.Users.SelectUserByUsername(user.Username)
	if !exists {
		return models.User{}, models.Session{}, errors.New("unable to select user")
	}
	err := bcrypt.CompareHashAndPassword([]byte(selectedUser.Password), []byte(user.Password))
	if err != nil {
		return models.User{}, models.Session{}, err
	}

	selectedSession, err := persistence.Sessions.UpsertSession(selectedUser.UserUuid)
	if err != nil {
		return models.User{}, models.Session{}, errors.New("unable to upsert session")
	}
	return selectedUser, selectedSession, nil
}

func SignOut(user models.User) error {
	err := persistence.Sessions.DeleteSession(user.UserUuid)
	if err != nil {
		return err
	}
	return nil
}