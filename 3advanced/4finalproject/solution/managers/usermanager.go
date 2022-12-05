package managers

import (
	"errors"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/models"
	"golangdojo.com/golangdojo/bootcamp/3advanced/4finalproject/solution/persistence"
	"log"
)

func SignUp(request models.SignUpRequest) (models.SignUpResponse, error) {
	_, exists := persistence.Users.SelectUserByUsername(request.Username)
	if exists {
		return models.SignUpResponse{}, errors.New("unable to sign up already existed user")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil  {
		log.Println("Unable to hash password", err)
		return models.SignUpResponse{}, err
	}
	user := models.User{
		UserUuid: uuid.New(),
		Username: request.Username,
		Password: string(passwordHash),
	}
	err = persistence.Users.UpsertUser(user)
	if err != nil {
		log.Println("Unable to upsert user", err)
		return models.SignUpResponse{}, err
	}

	session, err := persistence.Sessions.UpsertSession(user.UserUuid)
	if err != nil {
		return models.SignUpResponse{}, err
	}

	response := models.SignUpResponse{
		UserUuid: session.UserUuid,
		SessionToken: session.Token,
	}
	return response, nil
}

func SignIn(request models.SignInRequest) (models.SignInResponse, error) {
	selectedUser, exists := persistence.Users.SelectUserByUsername(request.Username)
	if !exists {
		return models.SignInResponse{}, errors.New("unable to select user")
	}
	err := bcrypt.CompareHashAndPassword([]byte(selectedUser.Password), []byte(request.Password))
	if err != nil {
		return models.SignInResponse{}, err
	}

	selectedSession, err := persistence.Sessions.UpsertSession(selectedUser.UserUuid)
	if err != nil {
		return models.SignInResponse{}, errors.New("unable to upsert session")
	}

	response := models.SignInResponse{
		UserUuid: selectedSession.UserUuid,
		SessionToken: selectedSession.Token,
	}
	return response, nil
}

func SignOut(request models.SignOutRequest) error {
	err := persistence.Sessions.DeleteSession(request.SessionToken)
	if err != nil {
		return err
	}
	return nil
}

func IsAuthenticated(token uuid.UUID) (models.User, bool) {
	session, exists := persistence.Sessions.SelectSession(token)
	if !exists {
		return models.User{}, false
	}
	user, exists := persistence.Users.SelectUserByUserUuid(session.UserUuid)
	if !exists {
		return models.User{}, false
	}
	return user, true
}