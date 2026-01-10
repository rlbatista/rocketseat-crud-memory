package data

import (
	"context"
	db "crud-memory/db/impl"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	ctx     context.Context
	queries *db.Queries
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{context.Background(), db.New(pool)}
}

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

type DBError struct {
	msg  string
	Code int
}

func (dbE DBError) Error() string {
	return dbE.msg
}

const ERR_NOT_FOUND int = 10
const ERR_VALIDATION int = 20
const ERR_USER_CREATION int = 30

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

func (u *UserRepository) Create(user User) (User, error) {
	err := validateUser(user)
	if err != nil {
		return User{}, err
	}
	newUser := db.CreateUserParams{
		FirstName: pgtype.Text{String: user.FirstName, Valid: true},
		LastName:  pgtype.Text{String: user.LastName, Valid: true},
		Biography: pgtype.Text{String: user.Biography, Valid: true},
	}
	savedUser, err := u.queries.CreateUser(u.ctx, newUser)
	if err != nil {
		return User{}, DBError{"can't create new user", ERR_USER_CREATION}
	}
	userToReturn := User{
		Id:        savedUser.ID.Bytes,
		FirstName: savedUser.FirstName.String,
		LastName:  savedUser.LastName.String,
		Biography: savedUser.Biography.String,
	}
	return userToReturn, nil
}

// func ListAll() []User {
// 	return slices.Collect(maps.Values(db.data))
// }

// func GetById(id ID) (user User, found bool) {
// 	user, found = db.data[id]
// 	return
// }

// func Update(user User) (User, error) {
// 	err := validateUser(user)
// 	if err != nil {
// 		return User{}, err
// 	}
// 	_, found := db.data[user.Id]
// 	if !found {
// 		return User{}, DBError{"not found", ERR_NOT_FOUND}
// 	}
// 	updatedUser := User{
// 		Id:        user.Id,
// 		FirstName: user.FirstName,
// 		LastName:  user.LastName,
// 		Biography: user.Biography,
// 	}
// 	db.data[user.Id] = updatedUser
// 	return user, nil
// }

// func Delete(id ID) error {
// 	_, found := db.data[id]
// 	if !found {
// 		return DBError{"not found", ERR_NOT_FOUND}
// 	}
// 	delete(db.data, id)
// 	return nil
// }
