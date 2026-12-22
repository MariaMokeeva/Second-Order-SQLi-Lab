package generated

import (
	"context"
)

const getNotifications = `-- name: GetNotifications :many
SELECT message
FROM notifications
WHERE username = $1
ORDER BY id DESC
`

func (q *Queries) GetNotifications(ctx context.Context, username string) ([]string, error) {
	rows, err := q.db.QueryContext(ctx, getNotifications, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]string, 0)
	for rows.Next() {
		var message string
		if err := rows.Scan(&message); err != nil {
			return nil, err
		}
		items = append(items, message)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
