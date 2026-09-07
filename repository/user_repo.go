package repository

import "forum/models"

func CreateUser(email, username, passwordHash string) error {
	return nil
}

func FindUserByEmail(email string) (models.User, error) {
	return models.User{}, nil
}

func FindUserByUsername(username string) (models.User, error) {
	return models.User{}, nil
}
