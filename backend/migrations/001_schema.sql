-- 001_schema.sql
-- Uygulamanın temel şeması: kullanıcılar, denetim (audit) logu ve pratik yapılacak örnek tablolar.
--
-- NOT (GORM geçişi sonrası): Bu dosya artık uygulama tarafından çalıştırılmıyor.
-- Şema, backend/internal/models altındaki struct tag'lerinden GORM AutoMigrate
-- ile (bkz. cmd/server/main.go) otomatik türetiliyor. Bu dosya sadece orijinal
-- tasarımın tarihsel/referans kaydı olarak tutuluyor; kaynak artık Go modelleri.

CREATE TABLE IF NOT EXISTS users (
    id            SERIAL PRIMARY KEY,
    username      VARCHAR(50) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role          VARCHAR(20) NOT NULL DEFAULT 'viewer' CHECK (role IN ('admin', 'viewer')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS audit_log (
    id            BIGSERIAL PRIMARY KEY,
    user_id       INTEGER REFERENCES users(id) ON DELETE SET NULL,
    username      VARCHAR(50) NOT NULL,
    table_name    VARCHAR(100),
    operation     VARCHAR(20) NOT NULL,
    query_text    TEXT NOT NULL,
    success       BOOLEAN NOT NULL,
    error_message TEXT,
    row_count     INTEGER,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_audit_log_username ON audit_log(username);
CREATE INDEX IF NOT EXISTS idx_audit_log_table_name ON audit_log(table_name);
CREATE INDEX IF NOT EXISTS idx_audit_log_created_at ON audit_log(created_at);

-- SQL Runner ile pratik yapılacak örnek iş tabloları.
CREATE TABLE IF NOT EXISTS products (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    price      NUMERIC(10, 2) NOT NULL,
    stock      INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS orders (
    id           SERIAL PRIMARY KEY,
    product_id   INTEGER REFERENCES products(id) ON DELETE CASCADE,
    quantity     INTEGER NOT NULL,
    order_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
