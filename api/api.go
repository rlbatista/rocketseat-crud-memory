package api

import (
	"crud-memory/service"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

type ID uuid.UUID

func (i ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(uuid.UUID(i).String())
}

type User struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

type UserWithID struct {
	Id   ID   `json:"id"`
	User User `json:"user"`
}

type DB struct {
	data map[ID]User
}

var db DB = DB{make(map[ID]User)}

func NewHandler() http.Handler {
	r := chi.NewMux()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Get("/ping", handlePing)
	r.Route("/api/users", func(r chi.Router) {
		r.Post("/", handleCreateUser(db))
		r.Get("/", handleFindAll(db))
		r.Get("/{id}", handleFindById(db))
		r.Put("/{id}", handleUpdateUser(db))
		r.Delete("/{id}", handleDeleteUser(db))
	})

	r.Route("/api/v2/users", func(r chi.Router) {
		r.Post("/", handleCreateUserV2)
		r.Get("/", handleFindAllV2)
		r.Get("/{id}", handleFindByIdV2)
		r.Put("/{id}", handleUpdateUserV2)
		r.Delete("/{id}", handleDeleteUserV2)
	})
	return r
}

func handleCreateUserV2(w http.ResponseWriter, r *http.Request) {
	userDto, err := extractUserFromRequest(w, r)
	if err != nil {
		return
	}
	newUser, err := service.Create(userDto)
	if err != nil {
		sendJson(w, Response{Error: err.Error()}, http.StatusUnprocessableEntity)
		return
	}
	sendJson(w, Response{Data: newUser}, http.StatusCreated)
}

func handleFindAllV2(w http.ResponseWriter, r *http.Request) {
	users, err := service.FindAll()
	if mustRespondWithCorrectError(err, w) {
		return
	}
	sendJson(w, Response{Data: users}, http.StatusOK)
}

func handleFindByIdV2(w http.ResponseWriter, r *http.Request) {
	user, err := service.FindById(chi.URLParam(r, "id"))
	if mustRespondWithCorrectError(err, w) {
		return
	}
	sendJson(w, Response{Data: user}, http.StatusOK)
}

func handleUpdateUserV2(w http.ResponseWriter, r *http.Request) {
	userDto, err := extractUserFromRequest(w, r)
	if err != nil {
		return
	}
	defer r.Body.Close()
	updatedUser, err := service.Update(getUserWithId(chi.URLParam(r, "id"), userDto))
	if mustRespondWithCorrectError(err, w) {
		return
	}
	sendJson(w, Response{Data: updatedUser}, http.StatusCreated)
}

func handleDeleteUserV2(w http.ResponseWriter, r *http.Request) {
	err := service.Delete(chi.URLParam(r, "id"))
	if mustRespondWithCorrectError(err, w) {
		return
	}
	sendJson(w, Response{}, http.StatusNoContent)
}

func extractUserFromRequest(w http.ResponseWriter, r *http.Request) (service.UserDTO, error) {
	var body service.UserDTO
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		sendJson(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
		return service.UserDTO{}, err
	}
	defer r.Body.Close()
	return body, nil
}

func mustRespondWithCorrectError(err error, w http.ResponseWriter) bool {
	if err == nil {
		return false
	}
	var srvErr service.ServiceError
	if errors.As(err, &srvErr) {
		sendJson(w, Response{Error: srvErr.Error()}, srvErr.Code)
		return true
	}
	sendJson(w, Response{Error: err.Error()}, http.StatusInternalServerError)
	return true
}

func getUserWithId(id string, user service.UserDTO) service.UserDTO {
	return service.UserDTO{
		ID:        id,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Biography: user.Biography,
	}
}

func handleCreateUser(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body User
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendJson(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}
		errsOnUser := validateUser(body)
		if errsOnUser != nil {
			sendJson(w, Response{Error: errsOnUser.Error()}, http.StatusUnprocessableEntity)
			return
		}
		newId := ID(uuid.New())
		newUser := UserWithID{newId, body}
		db.data[newId] = newUser.User
		sendJson(w, Response{Data: newUser}, http.StatusCreated)
	}
}

func handleFindAll(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result := make([]UserWithID, len(db.data))
		currentUser := 0
		for k, v := range db.data {
			result[currentUser] = UserWithID{k, v}
			currentUser++
		}
		var statusCode int = http.StatusOK
		resp := Response{Data: result}
		if len(result) == 0 {
			statusCode = http.StatusNoContent
			resp = Response{}
		}
		sendJson(w, resp, statusCode)
	}
}

func handleFindById(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := idStrToUUID(idStr, w, r)
		if err != nil {
			return
		}
		user, ok := db.data[ID(id)]
		if !ok {
			sendJson(w, Response{Error: "not found"}, http.StatusNotFound)
			return
		}
		sendJson(w, Response{Data: UserWithID{ID(id), user}}, http.StatusOK)
	}
}

func handleUpdateUser(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := idStrToUUID(idStr, w, r)
		if err != nil {
			return
		}
		_, ok := db.data[ID(id)]
		if !ok {
			sendJson(w, Response{Error: "not found"}, http.StatusNotFound)
			return
		}
		var body User
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendJson(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}
		errsOnUser := validateUser(body)
		if errsOnUser != nil {
			sendJson(w, Response{Error: errsOnUser.Error()}, http.StatusUnprocessableEntity)
			return
		}
		db.data[ID(id)] = body
		sendJson(w, Response{Data: UserWithID{ID(id), body}}, http.StatusOK)
	}
}

func handleDeleteUser(db DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := idStrToUUID(idStr, w, r)
		if err != nil {
			return
		}
		_, ok := db.data[ID(id)]
		if !ok {
			sendJson(w, Response{Error: "not found"}, http.StatusNotFound)
			return
		}
		delete(db.data, ID(id))
		_, ok = db.data[ID(id)]
		if ok {
			sendJson(w, Response{Error: "something wrong on delete user"}, http.StatusInternalServerError)
			return
		}
		sendJson(w, Response{}, http.StatusNoContent)
	}
}

func idStrToUUID(id string, w http.ResponseWriter, r *http.Request) (uuid.UUID, error) {
	if id == "" {
		sendJson(w, Response{Error: "id must be passed"}, http.StatusBadRequest)
		return uuid.Nil, errors.New("id")
	}
	if err := uuid.Validate(id); err != nil {
		sendJson(w, Response{Error: "invalid id"}, http.StatusBadRequest)
		return uuid.Nil, errors.New("id")
	}
	idAsUUID, _ := uuid.Parse(id)
	return idAsUUID, nil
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

func handlePing(w http.ResponseWriter, r *http.Request) {
	sendJson(w, Response{Data: map[string]string{"status": "ok"}}, http.StatusOK)
}

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func sendJson(w http.ResponseWriter, res Response, status int) {
	w.Header().Set("Content-Type", "application/json")
	data, err := json.Marshal(res)
	if err != nil {
		slog.Error("failed to marshal json data", "error", err)
		sendJson(w, Response{Error: "something went wrong"}, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	if status == http.StatusNoContent {
		return
	}
	if _, err := w.Write(data); err != nil {
		slog.Error("failed to write response do client", "error", err)
		return
	}
}
