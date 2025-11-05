package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/lexandev/femProject/internal/tokens"
)

type PostgresTokenStore struct {
	db *sql.DB
}

func NewPostgresTokenStore(db *sql.DB) *PostgresTokenStore {
	return &PostgresTokenStore{
		db: db,
	}
}

type TokenStore interface {
	Insert(token *tokens.Token) error
	CreateNewToken(userID int, ttl time.Duration, scope string) (*tokens.Token, error)
	DeleteAllTokensForUser(userID int, scope string) error
}

func (t *PostgresTokenStore) CreateNewToken(userID int, ttl time.Duration, scope string) (*tokens.Token, error) {
	// Validate inputs
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}
	if ttl <= 0 {
		return nil, fmt.Errorf("invalid TTL: %v", ttl)
	}
	if scope == "" {
		return nil, fmt.Errorf("scope cannot be empty")
	}

	token, err := tokens.GenerateToken(userID, ttl, scope)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	if err := t.Insert(token); err != nil {
		return nil, fmt.Errorf("failed to insert token: %w", err)
	}

	return token, nil
}

func (t *PostgresTokenStore) Insert(token *tokens.Token) error {
	query := `
  INSERT INTO tokens (hash, user_id, expiry, scope)
  VALUES ($1, $2, $3, $4)
  `

	_, err := t.db.Exec(query, token.Hash, token.UserID, token.Expiry, token.Scope)
	return err
}

func (t *PostgresTokenStore) DeleteAllTokensForUser(userID int, scope string) error {
	query := `
  DELETE FROM tokens
  WHERE scope = $1 AND user_id = $2
  `

	_, err := t.db.Exec(query, scope, userID)
	return err
}
