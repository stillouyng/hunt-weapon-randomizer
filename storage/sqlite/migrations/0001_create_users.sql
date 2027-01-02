-- +goose Up

CREATE TABLE users (
    user_id INTEGER PRIMARY KEY,
    language TEXT NOT NULL DEFAULT 'en'
);

CREATE TABLE user_configs (
    user_id INTEGER PRIMARY KEY,
    config_json TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(user_id)
);

-- +goose Down

DROP TABLE users;
DROP TABLE user_configs;