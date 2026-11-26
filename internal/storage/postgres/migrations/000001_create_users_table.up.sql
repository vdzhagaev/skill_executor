CREATE TABLE IF NOT EXISTS users(
  id UUID PRIMARY KEY,
  telegram_id BIGINT UNIQUE,
  email TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  CONSTRAINT chk_user_identity 
    CHECK (num_nonnulls(telegram_id, email) >= 1),

  CONSTRAINT chk_user_email
    CHECK (email IS NULL OR length(email) > 0),
  
  CONSTRAINT chk_user_telegram_id
    CHECK (telegram_id IS NULL OR telegram_id > 0)
);

CREATE UNIQUE INDEX idx_users_email_lower
  ON users (lower(email));
