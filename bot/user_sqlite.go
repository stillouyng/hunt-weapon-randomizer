package bot

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"hunt-showdown/bot_types"
)

type UserSQLStore interface {
	Lang(ctx context.Context, userID int64) (string, bool, error)
	SetLang(ctx context.Context, userID int64, lang string) error
	Config(ctx context.Context, userID int64) (bot_types.UserGenerationConfig, error)
	SwitchConfigKnife(ctx context.Context, userID int64) error
	SwitchConfigAid(ctx context.Context, userID int64) error
	SwitchConfigQuartermaster(ctx context.Context, userID int64) error
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Lang(
	ctx context.Context,
	userID int64,
) (string, bool, error) {
	var lang string

	err := s.db.QueryRowContext(
		ctx,
		`SELECT language FROM users WHERE user_id = ?`,
		userID,
	).Scan(&lang)

	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}

	return lang, true, nil
}

func (s *Store) SetLang(
	ctx context.Context,
	userID int64,
	lang string,
) error {
	_, err := s.db.ExecContext(ctx, `
        INSERT INTO users (user_id, language)
        VALUES (?, ?)
        ON CONFLICT(user_id)
        DO UPDATE SET language = excluded.language
    `, userID, lang)

	return err
}

func (s *Store) Config(
	ctx context.Context,
	userID int64,
) (bot_types.UserGenerationConfig, error) {
	config := DefaultUserGenerationConfig()

	data, err := json.Marshal(config)
	if err != nil {
		return config, err
	}

	_, err = s.db.ExecContext(ctx, `
        INSERT INTO user_configs (user_id, config_json)
        VALUES (?, ?)
        ON CONFLICT(user_id) DO NOTHING
    `, userID, string(data))

	if err != nil {
		return config, err
	}

	var raw string
	err = s.db.QueryRowContext(
		ctx,
		`SELECT config_json FROM user_configs WHERE user_id = ?`,
		userID,
	).Scan(&raw)

	if err != nil {
		return config, err
	}

	if err = json.Unmarshal([]byte(raw), &config); err != nil {
		return config, err
	}

	return config, nil
}

func (s *Store) updateConfig(
	ctx context.Context,
	userID int64,
	update func(*bot_types.UserGenerationConfig),
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var raw string
	err = tx.QueryRowContext(
		ctx,
		`SELECT config_json FROM user_configs WHERE user_id = ?`,
		userID,
	).Scan(&raw)

	var config bot_types.UserGenerationConfig

	if errors.Is(err, sql.ErrNoRows) {
		config = DefaultUserGenerationConfig()
	} else if err != nil {
		return err
	} else if err = json.Unmarshal([]byte(raw), &config); err != nil {
		return err
	}

	update(&config)

	data, err := json.Marshal(config)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO user_configs (user_id, config_json)
        VALUES (?, ?)
        ON CONFLICT(user_id)
        DO UPDATE SET config_json = excluded.config_json
    `, userID, string(data))

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) SwitchConfigKnife(ctx context.Context, id int64) error {
	return s.updateConfig(ctx, id, func(c *bot_types.UserGenerationConfig) {
		c.Knife = !c.Knife
	})
}

func (s *Store) SwitchConfigAid(ctx context.Context, id int64) error {
	return s.updateConfig(ctx, id, func(c *bot_types.UserGenerationConfig) {
		c.FirstAid = !c.FirstAid
	})
}

func (s *Store) SwitchConfigQuartermaster(ctx context.Context, id int64) error {
	return s.updateConfig(ctx, id, func(c *bot_types.UserGenerationConfig) {
		c.Quartermaster = !c.Quartermaster
	})
}
