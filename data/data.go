package data

import (
	"context"
	db "crud-memory/db/impl"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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

func userFromDbUser(dbUser db.User) User {
	return User{
		Id:        dbUser.ID.Bytes,
		FirstName: dbUser.FirstName.String,
		LastName:  dbUser.LastName.String,
		Biography: dbUser.Biography.String,
	}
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
const ERR_GENERIC = 40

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
	return userFromDbUser(savedUser), nil
}

func (u *UserRepository) ListAll() ([]User, error) {
	dbUsers, err := u.queries.ListUsers(u.ctx)
	if err != nil {
		return nil, DBError{"can't list users", ERR_GENERIC}
	}
	users := make([]User, 0, len(dbUsers))
	for _, user := range dbUsers {
		users = append(users, userFromDbUser(user))
	}
	return users, nil
}

func (u *UserRepository) GetById(id ID) (User, error) {
	dbUser, err := u.queries.GetUserById(u.ctx, pgtype.UUID{Bytes: [16]byte(id), Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, nil
		}
		return User{}, DBError{"can't get user", ERR_GENERIC}
	}
	return userFromDbUser(dbUser), nil
}

func (u *UserRepository) Update(user User) (User, error) {
	err := validateUser(user)
	if err != nil {
		return User{}, err
	}
	dbUser, err := u.GetById(user.Id)
	if err != nil {
		return User{}, err
	}
	if dbUser == (User{}) {
		return User{}, DBError{"not found", ERR_NOT_FOUND}
	}
	updatedUser, err := u.queries.UpdateUser(u.ctx, db.UpdateUserParams{
		ID:        pgtype.UUID{Bytes: [16]byte(dbUser.Id), Valid: true},
		FirstName: pgtype.Text{String: user.FirstName, Valid: true},
		LastName:  pgtype.Text{String: user.LastName, Valid: true},
		Biography: pgtype.Text{String: user.Biography, Valid: true},
	})
	if err != nil {
		return User{}, DBError{"can't update user", ERR_GENERIC}
	}
	return userFromDbUser(updatedUser), nil
}

func (u *UserRepository) Delete(id ID) error {
	dbUser, err := u.GetById(id)
	if err != nil {
		return err
	}
	if dbUser == (User{}) {
		return DBError{"not found", ERR_NOT_FOUND}
	}
	err = u.queries.DeleteUser(u.ctx, pgtype.UUID{Bytes: [16]byte(id), Valid: true})
	if err != nil {
		return DBError{"can't delete user", ERR_GENERIC}
	}
	return nil
}
