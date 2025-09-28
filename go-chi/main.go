package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
)

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func sendJSON(w http.ResponseWriter, resp Response, status int) {
	data, err := json.Marshal(resp)
	if err != nil {
		slog.Error("error ao fazer marshal de json", "error", err)
		sendJSON(
			w,
			Response{Error: "ocorreu um erro inesperado"},
			http.StatusInternalServerError,
		)
		return
	}
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("error ao enviar a resposta", "error", err)
		return
	}
}

type User struct {
	Username string   `json:"username"`
	ID       int64    `json:"id,string"`
	Role     string   `json:"role"`
	Password Password `json:"-"`
}

type Password string

func (p Password) String() string {
	return "[REDACTED]"
}

func (p Password) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}

// func (u User) LogValue() slog.Value {
// 	return slog.GroupValue(
// 		slog.Int64("id", u.ID),
// 		slog.String("role", u.Role),
// 		slog.String("username", u.Username),
// 	)
// }

const LevelFoo = slog.Level(-50)

func main() {
	z, _ := zap.NewProduction()
	zs := slog.New(zapslog.NewHandler(z.Core()))
	zs.Info("uma mensagem de teste")

	p := Password("123456")
	u := User{Password: p}
	slog.Info("password", "p", p)
	slog.Info("user", "u", u)

	opts := &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == "level" {
				level := a.Value.String()
				if level == "DEBUG-46" {
					a.Value = slog.StringValue("FOO")
				}
			}
			return a
		},
	}
	l := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	// s := http.Server{
	// 	ErrorLog: slog.NewLogLogger(
	// 		slog.NewJSONHandler(os.Stderr, nil),
	// 		slog.LevelError,
	// 	),
	// }
	slog.SetDefault(l)
	slog.Info("Serviço sendo iniciado", "version", "1.0.0")
	// slog.Info(
	// 	"tivemos um http request",
	// 	"method", http.MethodDelete,
	// 	"time_taken", time.Second,
	// 	"user_agent", "chrome",
	// 	slog.Int("status", http.StatusOK),
	// )
	l = l.With(
		slog.Group(
			"app_info",
			slog.String("version", "1.0.0"),
		),
	)
	l.Info("this is a test", "user", u)
	l.LogAttrs(
		context.Background(),
		LevelFoo,
		"qualquer mensagem",
	)
	l.LogAttrs(
		context.Background(),
		slog.LevelInfo,
		"tivemos um http request",
		slog.Group(
			"http_data",
			slog.String("method", http.MethodDelete),
			slog.Int("status", http.StatusOK),
		),
		slog.Duration("time_taken", time.Second),
		slog.String("user_agent", "chrome"),
	)
	slog.Debug("foo")
	// slog.Warn("teste")
	// slog.Error("teste error")

	r := chi.NewMux()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	db := map[int64]User{
		1: {
			Username: "admin",
			ID:       1,
			Role:     "admin",
			Password: "admin",
		},
	}

	r.Group(func(r chi.Router) {
		r.Use(jsonMiddleware)
		r.Get("/users/{id:[0-9]+}", handleGetUsers(db))
		r.Post("/users", handlePostUsers(db))
	})

	if err := http.ListenAndServe(":8080", r); err != nil {
		panic(err)
	}
}

func jsonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

func handleGetUsers(db map[int64]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, _ := strconv.ParseInt(idStr, 10, 64)

		user, ok := db[id]
		if !ok {
			sendJSON(
				w,
				Response{Error: "usuário não encontrado"},
				http.StatusNotFound,
			)
			return
		}

		sendJSON(
			w,
			Response{Data: user},
			http.StatusOK,
		)
	}
}

func handlePostUsers(db map[int64]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		defer r.Body.Close()

		data, err := io.ReadAll(r.Body)
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				sendJSON(
					w,
					Response{Error: "payload muito grande"},
					http.StatusRequestEntityTooLarge,
				)
				return
			}
			slog.Error("error ao ler o body", "error", err)
			sendJSON(
				w,
				Response{Error: "ocorreu um erro inesperado"},
				http.StatusInternalServerError,
			)
			return
		}

		var user User
		if err := json.Unmarshal(data, &user); err != nil {
			sendJSON(
				w,
				Response{Error: "request inválido"},
				http.StatusUnprocessableEntity,
			)
			return
		}

		db[user.ID] = user
		w.WriteHeader(http.StatusCreated)
	}
}
