package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/mail"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	"github.com/example/sqli-lab-go/internal/db/generated"
	"github.com/example/sqli-lab-go/internal/session"
)

type Handler struct {
	db         *sql.DB
	q          *generated.Queries
	sessions   *session.Manager
	templates  *template.Template
	vulnerable bool
}

type PageData struct {
	SessionUser   bool
	Username      string
	Email         string
	Error         string
	Notifications []string
}

func New(db *sql.DB, q *generated.Queries, sessions *session.Manager, vulnerable bool) (*Handler, error) {
	t, err := template.ParseGlob("templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Handler{db: db, q: q, sessions: sessions, templates: t, vulnerable: vulnerable}, nil
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.index)
	r.Get("/register", h.registerPage)
	r.Post("/register", h.register)
	r.Get("/profile", h.profile)
	r.Get("/logout", h.logout)
	return r
}

func (h *Handler) render(w http.ResponseWriter, name string, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s: %v", name, err)
	}
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.sessions.UserID(r); ok {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/register", http.StatusSeeOther)
}

func (h *Handler) registerPage(w http.ResponseWriter, r *http.Request) {
	h.render(w, "register.html", PageData{})
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректная форма", http.StatusBadRequest)
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	if username == "" || email == "" || password == "" {
		h.render(w, "register.html", PageData{Error: "Заполните все поля."})
		return
	}
	if _, err := mail.ParseAddress(email); err != nil {
		h.render(w, "register.html", PageData{Error: "Укажите корректный email."})
		return
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Не удалось обработать пароль", http.StatusInternalServerError)
		return
	}
	user, err := h.q.CreateUser(r.Context(), username, email, string(passwordHash))
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			h.render(w, "register.html", PageData{Error: "Такой логин или email уже зарегистрирован."})
			return
		}
		log.Printf("create user: %v", err)
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}
	if err := h.q.CreateNotification(r.Context(), username, "Добро пожаловать! Ваш аккаунт успешно создан."); err != nil {
		log.Printf("create notification: %v", err)
		http.Error(w, "Не удалось создать уведомление", http.StatusInternalServerError)
		return
	}
	h.sessions.Set(w, user.ID)
	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func (h *Handler) profile(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.sessions.UserID(r)
	if !ok {
		h.sessions.Clear(w)
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}
	user, err := h.q.GetUserByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.sessions.Clear(w)
			http.Redirect(w, r, "/register", http.StatusSeeOther)
			return
		}
		log.Printf("get user: %v", err)
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}

	var notifications []string
	if h.vulnerable {
		query := fmt.Sprintf("SELECT message AS item FROM notifications WHERE username = '%s'", user.Username)
		rows, queryErr := h.db.QueryContext(r.Context(), query)
		if queryErr != nil {
			log.Printf("vulnerable notifications query: %v", queryErr)
			http.Error(w, "Ошибка запроса уведомлений", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var item string
			if err := rows.Scan(&item); err != nil {
				http.Error(w, "Ошибка чтения уведомлений", http.StatusInternalServerError)
				return
			}
			notifications = append(notifications, item)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Ошибка чтения уведомлений", http.StatusInternalServerError)
			return
		}
	} else {
		notifications, err = h.q.GetNotifications(r.Context(), user.Username)
		if err != nil {
			log.Printf("get notifications: %v", err)
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			return
		}
	}
	if notifications == nil {
		notifications = []string{}
	}
	h.render(w, "profile.html", PageData{SessionUser: true, Username: user.Username, Email: user.Email, Notifications: notifications})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	h.sessions.Clear(w)
	http.Redirect(w, r, "/register", http.StatusSeeOther)
}
