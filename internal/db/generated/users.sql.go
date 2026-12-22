package generated

import (
	"context"
)

type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	PasswordHash string `json:"password_hash"`
}

type CreateUserRow struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

const getUserByID = `-- name: GetUserByID :one
SELECT id, username, email, password_hash FROM users WHERE id = $1
`

func (q *Queries) GetUserByID(ctx context.Context, id int64) (User, error) {
	row := q.db.QueryRowContext(ctx, getUserByID, id)
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash)
	return u, err
}

const createUser = `-- name: CreateUser :one
INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3)
RETURNING id, username, email
`

func (q *Queries) CreateUser(ctx context.Context, username, email, passwordHash string) (CreateUserRow, error) {
	row := q.db.QueryRowContext(ctx, createUser, username, email, passwordHash)
	var result CreateUserRow
	err := row.Scan(&result.ID, &result.Username, &result.Email)
	return result, err
}

const createNotification = `-- name: CreateNotification :exec
INSERT INTO notifications (username, message) VALUES ($1, $2)
`

func (q *Queries) CreateNotification(ctx context.Context, username, message string) error {
	_, err := q.db.ExecContext(ctx, createNotification, username, message)
	return err
}
