package data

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

type DBError struct {
	msg  string
	Code int
}

func (dbE DBError) Error() string {
	return dbE.msg
}

const ERR_NOT_FOUND int = 10
const ERR_VALIDATION int = 20

func validateUser(user User) error {
	var errorResult error
	if user.FirstName == "" {
		errorResult = errors.Join(errorResult, DBError{"first name required", ERR_VALIDATION})
	} else if len(user.FirstName) < 2 || len(user.FirstName) > 20 {
		errorResult = errors.Join(errorResult, DBError{"first name must has betweem 2 and 20 chars", ERR_VALIDATION})
	}
	if user.LastName == "" {
		errorResult = errors.Join(errorResult, DBError{"last name required", ERR_VALIDATION})
	} else if len(user.LastName) < 2 || len(user.LastName) > 20 {
		errorResult = errors.Join(errorResult, DBError{"last name must has betweem 2 and 20 chars", ERR_VALIDATION})
	}
	if user.Biography == "" {
		errorResult = errors.Join(errorResult, DBError{"biography required", ERR_VALIDATION})
	} else if len(user.Biography) < 20 || len(user.Biography) > 450 {
		errorResult = errors.Join(errorResult, DBError{"biography must has betweem 2 and 20 chars", ERR_VALIDATION})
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

func Update(user User) (User, error) {
	err := validateUser(user)
	if err != nil {
		return User{}, err
	}
	_, found := db.data[user.Id]
	if !found {
		return User{}, DBError{"not found", ERR_NOT_FOUND}
	}
	updatedUser := User{
		Id:        user.Id,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Biography: user.Biography,
	}
	db.data[user.Id] = updatedUser
	return user, nil
}

func Delete(id ID) error {
	_, found := db.data[id]
	if !found {
		return DBError{"not found", ERR_NOT_FOUND}
	}
	delete(db.data, id)
	return nil
}
