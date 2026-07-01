-- 002_seed.sql
-- Deneme kullanıcıları ve örnek veri.
-- NOT: şifreler pgcrypto'nun crypt()/gen_salt('bf') fonksiyonu ile bcrypt olarak hashlenir;
-- bu format Go tarafındaki golang.org/x/crypto/bcrypt ile birebir uyumludur.

INSERT INTO users (username, password_hash, role) VALUES
    ('admin',  crypt('admin123',  gen_salt('bf')), 'admin'),
    ('viewer', crypt('viewer123', gen_salt('bf')), 'viewer')
ON CONFLICT (username) DO NOTHING;

INSERT INTO products (name, price, stock) VALUES
    ('Klavye', 450.00, 25),
    ('Mouse', 199.90, 50),
    ('Monitör', 3200.00, 10),
    ('Kulaklık', 650.00, 15)
ON CONFLICT DO NOTHING;

INSERT INTO orders (product_id, quantity, order_status) VALUES
    (1, 2, 'completed'),
    (2, 5, 'pending'),
    (3, 1, 'completed')
ON CONFLICT DO NOTHING;
