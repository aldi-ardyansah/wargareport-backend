package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	Pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{Pool: pool}
}

var (
	ErrEmailExists        = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type LoginData struct {
	CredentialID int
	UserID       string
	Email        string
	Password     string
	Role         string
}

func (r *Repository) Register(ctx context.Context, name, email, password string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var credentialID int

	err = tx.QueryRow(ctx, `
		INSERT INTO credentials (email, password, role)
		VALUES ($1, $2, 'user')
		ON CONFLICT (email) DO NOTHING
		RETURNING id
	`, email, password).Scan(&credentialID)

	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			return ErrEmailExists
		}
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO users (credential_id, name)
		VALUES ($1, $2)
	`, credentialID, name)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *Repository) Login(ctx context.Context, email string) (*LoginData, error) {
	var data LoginData

	err := r.Pool.QueryRow(ctx, `
		SELECT
			c.id,
			COALESCE(u.id::TEXT, o.id::TEXT, a.id::TEXT, c.id::TEXT),
			c.email,
			c.password,
			c.role::TEXT
		FROM credentials c
		LEFT JOIN users u ON u.credential_id = c.id
		LEFT JOIN officers o ON o.credential_id = c.id
		LEFT JOIN admins a ON a.credential_id = c.id
		WHERE c.email = $1
	`, email).Scan(
		&data.CredentialID,
		&data.UserID,
		&data.Email,
		&data.Password,
		&data.Role,
	)

	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	return &data, nil
}

func (r *Repository) SaveActiveToken(
	ctx context.Context,
	token string,
	credentialID int,
	expiresAt time.Time,
) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO active_tokens (token, credential_id, expires_at)
		VALUES ($1, $2, $3)
	`, token, credentialID, expiresAt)

	return err
}

func (r *Repository) DeleteActiveToken(ctx context.Context, rawToken string) error {
	_, err := r.Pool.Exec(ctx, `
		DELETE FROM active_tokens
		WHERE token = $1
	`, rawToken)

	return err
}

// QueryRows executes a SELECT and converts each row into a JSON-friendly map.
func (r *Repository) QueryRows(ctx context.Context, query string, args ...any) ([]map[string]any, error) {
	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]map[string]any, 0)
	fields := rows.FieldDescriptions()

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, err
		}

		item := make(map[string]any, len(fields))

		for i, field := range fields {
			item[string(field.Name)] = values[i]
		}

		result = append(result, item)
	}

	return result, rows.Err()
}

func (r *Repository) Exec(ctx context.Context, query string, args ...any) error {
	_, err := r.Pool.Exec(ctx, query, args...)
	return err
}

// CreateReport creates a report and generates its tracking code.
func (r *Repository) CreateReport(
	ctx context.Context,
	userID int,
	data map[string]any,
) (string, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	// Get the next ID from the reports sequence.
	var id int

	err = tx.QueryRow(ctx, `
		SELECT nextval(
			pg_get_serial_sequence('reports', 'id')
		)
	`).Scan(&id)

	if err != nil {
		return "", err
	}

	// Generate tracking code: CMP-00000001.
	reference := fmt.Sprintf("CMP-%08d", id)

	// Insert report.
	_, err = tx.Exec(ctx, `
		INSERT INTO reports (
			id,
			user_id,
			category_id,
			reference,
			title,
			description,
			district,
			place,
			address,
			anonymous,
			notification_email,
			notification_sms,
			status,
			priority,
			sla_hours,
			due_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12, 'Submitted', $13, $14,
			CASE
				WHEN $14::int IS NULL THEN NULL
				ELSE NOW() + ($14::text || ' hours')::interval
			END
		)
	`,
		id,
		userID,
		data["category_id"],
		reference,
		data["title"],
		data["description"],
		data["district"],
		data["place"],
		data["address"],
		data["anonymous"],
		data["notification_email"],
		data["notification_sms"],
		data["priority"],
		data["sla_hours"],
	)

	if err != nil {
		return "", err
	}

	// Insert report attachments.
	if attachments, ok := data["attachments"].([]any); ok {
		for _, raw := range attachments {
			a, ok := raw.(map[string]any)
			if !ok {
				continue
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO report_attachments (
					report_id,
					file_name,
					file_type,
					file_size,
					file_data
				)
				VALUES ($1, $2, $3, $4, $5)
			`,
				id,
				a["file_name"],
				a["file_type"],
				a["file_size"],
				a["file_data"],
			)

			if err != nil {
				return "", err
			}
		}
	}

	// Insert activity history.
	_, err = tx.Exec(ctx, `
		INSERT INTO activity_history (
			report_id,
			actor_id,
			status_after,
			note
		)
		SELECT
			$1,
			credential_id,
			'Submitted',
			'Report submitted'
		FROM users
		WHERE id = $2
	`, id, userID)

	if err != nil {
		return "", err
	}

	// Insert notification.
	_, err = tx.Exec(ctx, `
		INSERT INTO notifications (
			recipient_id,
			report_id,
			type
		)
		SELECT
			credential_id,
			$1,
			'Report submitted'
		FROM users
		WHERE id = $2
	`, id, userID)

	if err != nil {
		return "", err
	}

	// Commit transaction.
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}

	return reference, nil
}
