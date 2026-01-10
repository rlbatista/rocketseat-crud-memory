package api

import (
	"crud-memory/data"
	"crud-memory/service"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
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

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func NewHandler(dbPool *pgxpool.Pool) http.Handler {
	svc := service.NewUserService(*data.NewUserRepository(dbPool))

	r := chi.NewMux()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Route("/api/users", func(r chi.Router) {
		r.Post("/", handleCreateUser(svc))
		r.Get("/", handleFindAll(svc))
		r.Get("/{id}", handleFindById(svc))
		r.Put("/{id}", handleUpdateUser(svc))
		r.Delete("/{id}", handleDeleteUser(svc))
	})
	return r
}

func handleCreateUser(service *service.UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
}

func handleFindAll(service *service.UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users, err := service.FindAll()
		if mustRespondWithCorrectError(err, w) {
			return
		}
		sendJson(w, Response{Data: users}, http.StatusOK)
	}
}

func handleFindById(service *service.UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := service.FindById(chi.URLParam(r, "id"))
		if mustRespondWithCorrectError(err, w) {
			return
		}
		sendJson(w, Response{Data: user}, http.StatusOK)
	}
}

func handleUpdateUser(service *service.UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userDto, err := extractUserFromRequest(w, r)
		if err != nil {
			return
		}
		defer r.Body.Close()
		updatedUser, err := service.Update(getUserWithId(chi.URLParam(r, "id"), userDto))
		if mustRespondWithCorrectError(err, w) {
			return
		}
		sendJson(w, Response{Data: updatedUser}, http.StatusOK)
	}
}

func handleDeleteUser(service *service.UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := service.Delete(chi.URLParam(r, "id"))
		if mustRespondWithCorrectError(err, w) {
			return
		}
		sendJson(w, Response{}, http.StatusNoContent)
	}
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
