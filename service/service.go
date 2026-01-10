package service

import (
	data "crud-memory/data"
	"errors"
	"net/http"

	"github.com/google/uuid"
)

type UserDTO struct {
	ID        string `json:"id,omitempty"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

func (dto UserDTO) toDbUser(considerId bool) (data.User, error) {
	var id uuid.UUID
	if considerId {
		err := uuid.Validate(dto.ID)
		if err != nil {
			return data.User{}, errors.New("invalid id")
		}
		id, _ = uuid.Parse(dto.ID)
	}
	return data.User{
		Id:        data.ID(id),
		FirstName: dto.FirstName,
		LastName:  dto.LastName,
		Biography: dto.Biography,
	}, nil
}

func fromDbUser(dbUser data.User) UserDTO {
	return UserDTO{
		ID:        dbUser.Id.ToString(),
		FirstName: dbUser.FirstName,
		LastName:  dbUser.LastName,
		Biography: dbUser.Biography,
	}
}

type ServiceError struct {
	msg  string
	Code int
}

func (se ServiceError) Error() string {
	return se.msg
}

var srvDBMapErrCode = map[int]int{
	data.ERR_NOT_FOUND:     http.StatusNotFound,
	data.ERR_VALIDATION:    http.StatusUnprocessableEntity,
	data.ERR_USER_CREATION: http.StatusInternalServerError,
	data.ERR_GENERIC:       http.StatusInternalServerError,
}

func NewUserService(repo data.UserRepository) *UserService {
	return &UserService{repo}
}

type UserService struct {
	repo data.UserRepository
}

func (s *UserService) Create(user UserDTO) (UserDTO, error) {
	dbUser, err := user.toDbUser(false)
	if err != nil {
		return UserDTO{}, err
	}
	newUser, err := s.repo.Create(dbUser)
	if err != nil {
		return UserDTO{}, err
	}
	return fromDbUser(newUser), nil
}

func (s *UserService) FindAll() ([]UserDTO, error) {
	dbUsers, err := s.repo.ListAll()
	if err != nil {
		var dbErr data.DBError
		if errors.As(err, &dbErr) {
			return nil, ServiceError{dbErr.Error(), srvDBMapErrCode[dbErr.Code]}
		}
		return nil, ServiceError{err.Error(), http.StatusInternalServerError}
	}
	if len(dbUsers) == 0 {
		return nil, ServiceError{msg: "empty data", Code: http.StatusNoContent}
	}
	users := make([]UserDTO, 0, len(dbUsers))
	for _, dbUser := range dbUsers {
		users = append(users, fromDbUser(dbUser))
	}
	return users, nil
}

func (s *UserService) FindById(id string) (UserDTO, error) {
	if id == "" {
		return UserDTO{}, ServiceError{"id must be passed", http.StatusBadRequest}
	}
	dbUserJustId, err := UserDTO{ID: id}.toDbUser(true)
	if err != nil {
		return UserDTO{}, ServiceError{err.Error(), http.StatusBadRequest}
	}
	user, err := s.repo.GetById(dbUserJustId.Id)
	if err != nil {
		return UserDTO{}, ServiceError{err.Error(), http.StatusInternalServerError}
	}
	if user == (data.User{}) {
		return UserDTO{}, ServiceError{"not found", http.StatusNotFound}
	}
	return fromDbUser(user), nil
}

// func Update(user UserDTO) (UserDTO, error) {
// 	dbUser, err := user.toDbUser(true)
// 	if err != nil {
// 		return UserDTO{}, ServiceError{err.Error(), http.StatusBadRequest}
// 	}
// 	updatedUser, err := data.Update(dbUser)
// 	if err != nil {
// 		var dbErr data.DBError
// 		if errors.As(err, &dbErr) {
// 			return UserDTO{}, ServiceError{dbErr.Error(), srvDBMapErrCode[dbErr.Code]}
// 		}
// 		return UserDTO{}, ServiceError{err.Error(), http.StatusInternalServerError}
// 	}
// 	return fromDbUser(updatedUser), nil
// }

// func Delete(id string) error {
// 	idAsUUID, err := idStrToUUID(id)
// 	if err != nil {
// 		return err
// 	}
// 	err = data.Delete(data.ID(idAsUUID))
// 	if err != nil {
// 		var dbErr data.DBError
// 		if errors.As(err, &dbErr) {
// 			return ServiceError{dbErr.Error(), srvDBMapErrCode[dbErr.Code]}
// 		}
// 		return ServiceError{err.Error(), http.StatusInternalServerError}
// 	}
// 	return nil
// }

func idStrToUUID(id string) (uuid.UUID, error) {
	if id == "" {
		return uuid.Nil, ServiceError{"id must be passed", http.StatusBadRequest}
	}
	if err := uuid.Validate(id); err != nil {
		return uuid.Nil, ServiceError{"invalid id", http.StatusBadRequest}
	}
	idAsUUID, _ := uuid.Parse(id)
	return idAsUUID, nil
}
