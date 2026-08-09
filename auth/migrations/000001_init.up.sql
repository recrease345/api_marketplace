-- расширение для криптографии
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ТАБЛИЦА users

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(20) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,

    -- ВАЛИДАЦИЯ ПАРОЛЯ
    password_hash VARCHAR(255) NOT NULL CHECK(length(password_hash)>=60),

    -- ВАЛИДАЦИЯ email
    CONSTRAINT email_format_check CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()

);

-- ИНДЕКСЫ
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_username ON users(username);

-- ТАБЛИЦА refresh_tokens

CREATE TABLE refresh_tokens (
    -- sha-256 хэш токена, 64 символа в hex
    token_hash VARCHAR(64) NOT NULL UNIQUE,

    -- user_id из таблицы users с каскадным удалением
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    -- id семьи токенов для защиты от reuse attack
    family_id UUID NOT NULL,

    -- user-agent браузера у клиента
    fingerprint TEXT NOT NULL,

    -- Когда токен истекает
    expires_at TIMESTAMPTZ NOT NULL,

    -- Отозван ли токен
    is_revoked BOOLEAN NOT NULL DEFAULT FALSE,

    -- Время создания

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индекс для быстрого логаута

CREATE INDEX idx_refresh_tokens_user ON refresh_tokens (user_id, is_revoked);

-- Индекс для воркера(удаляет протухшие токены раз в час)

CREATE INDEX idx_refresh_tokens_expires ON refresh_tokens (expires_at);

