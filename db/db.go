package db

import (
	"errors"
	"maps"
	"slices"

	"github.com/google/uuid"
)

var db DB = DB{make(map[ID]User)}

type ID uuid.UUID

func (id ID) ToString() string {
	return uuid.UUID(id).String()
}

type User struct {
	Id        ID
	FirstName string
	LastName  string
	Biography string
}

type DB struct {
	data map[ID]User
}

func validateUser(user User) error {
	var errorResult error
	if user.FirstName == "" {
		errorResult = errors.Join(errorResult, errors.New("first name required"))
	} else if len(user.FirstName) < 2 || len(user.FirstName) > 20 {
		errorResult = errors.Join(errorResult, errors.New("first name must has betweem 2 and 20 chars"))
	}
	if user.LastName == "" {
		errorResult = errors.Join(errorResult, errors.New("last name required"))
	} else if len(user.LastName) < 2 || len(user.LastName) > 20 {
		errorResult = errors.Join(errorResult, errors.New("last name must has betweem 2 and 20 chars"))
	}
	if user.Biography == "" {
		errorResult = errors.Join(errorResult, errors.New("biography required"))
	} else if len(user.Biography) < 20 || len(user.Biography) > 450 {
		errorResult = errors.Join(errorResult, errors.New("biography must has betweem 2 and 20 chars"))
	}
	return errorResult
}

func Create(user User) (User, error) {
	err := validateUser(user)
	if err != nil {
		return User{}, err
	}
	newId := ID(uuid.New())
	newUser := User{
		Id:        newId,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Biography: user.Biography,
	}
	db.data[newId] = newUser
	return newUser, nil
}

func ListAll() []User {
	return slices.Collect(maps.Values(db.data))
}

func GetById(id ID) (user User, found bool) {
	user, found = db.data[id]
	return
}
