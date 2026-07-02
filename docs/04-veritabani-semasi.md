# 04 - Veritabanı Şeması

**Kaynak (GORM geçişi sonrası):** `backend/internal/models/*.go` struct
tag'leri — şema, backend başlarken GORM `AutoMigrate` ile buradan otomatik
oluşturuluyor. `backend/migrations/001_schema.sql` artık çalıştırılmıyor,
sadece tarihsel referans; `backend/migrations/002_seed.sql` ise hâlâ elle
çalıştırılan seed verisi kaynağı (AutoMigrate veri eklemez, sadece şema
oluşturur).

## `users`

| Kolon           | Tip           | Açıklama                                   |
|-----------------|---------------|---------------------------------------------|
| id              | SERIAL PK     | Kullanıcı kimliği                          |
| username        | VARCHAR(50)   | Benzersiz kullanıcı adı                     |
| password_hash   | TEXT          | bcrypt hash (düz metin şifre asla saklanmaz) |
| role            | VARCHAR(20)   | `admin` veya `viewer` (CHECK kısıtı ile)    |
| created_at      | TIMESTAMPTZ   | Kayıt zamanı                                |

**Neden `role` bir CHECK kısıtı ile sınırlı?** Uygulama kodunda bir yazım
hatasıyla ("admni" gibi) geçersiz bir rol yazılmasını veritabanı seviyesinde
engellemek için — bu, "veritabanı kendi bütünlüğünü korur" prensibinin somut
bir örneği ve öğrenim açısından değerli bir PostgreSQL kavramı (`CHECK
constraint`).

## `audit_log`

| Kolon         | Tip          | Açıklama                                              |
|---------------|--------------|--------------------------------------------------------|
| id            | BIGSERIAL PK | Log kaydı kimliği                                      |
| user_id       | INTEGER FK   | `users.id`'ye referans (kullanıcı silinirse NULL olur) |
| username      | VARCHAR(50)  | Sorguyu çalıştıran kullanıcı adı (kopya olarak tutulur) |
| table_name    | VARCHAR(100) | Erişilen tablo (tespit edilebiliyorsa)                  |
| operation     | VARCHAR(20)  | SELECT / INSERT / UPDATE / DELETE                       |
| query_text    | TEXT         | Çalıştırılan tam SQL metni                              |
| success       | BOOLEAN      | Sorgu başarılı mı, hata mı aldı                         |
| error_message | TEXT         | Hata mesajı (varsa)                                     |
| row_count     | INTEGER      | Etkilenen/dönen satır sayısı                            |
| created_at    | TIMESTAMPTZ  | Sorgu zamanı                                            |

**Neden hem `user_id` (FK) hem de `username` (kopya metin) var?** Eğer bir
kullanıcı silinirse `user_id` NULL olur, ama geçmiş log kayıtlarında "kim
erişmişti" bilgisini kaybetmemek için `username` ayrıca metin olarak
saklanıyor. Bu, audit sistemlerinde yaygın bir pratik: **denetim kayıtları,
kaynak veri silinse bile bütünlüğünü korumalı.**

**Neden `success` ve `error_message` var?** Sadece başarılı sorguları değil,
başarısız/reddedilen erişim denemelerini de görebilmek denetim sisteminin
asıl amacı — "kim, hangi tabloya erişmeye *çalıştı* ama engellendi" bilgisi
de en az başarılı erişimler kadar önemli.

`idx_audit_log_username`, `idx_audit_log_table_name`, `idx_audit_log_created_at`
indeksleri, Audit Dashboard'daki filtreleme (kullanıcıya göre, tabloya göre,
tarihe göre) sorgularının hızlı çalışması için eklendi.

## `products` ve `orders`

SQL Runner'da pratik yapmak için eklenen basit örnek iş tabloları — gerçek
bir e-ticaret şemasını taklit ediyor (ürün → sipariş ilişkisi), böylece
`JOIN`, `WHERE`, `GROUP BY` gibi komutlar anlamlı verilerle denenebiliyor.

`orders.product_id` üzerindeki `ON DELETE CASCADE`, bir ürün silindiğinde
ona bağlı siparişlerin de otomatik silinmesini sağlıyor — foreign key
davranışlarını (`CASCADE` vs `SET NULL`) karşılaştırmalı öğrenmek için
`users`/`audit_log` ilişkisindeki `SET NULL` ile bilinçli olarak farklı
tutuldu.

## Seed verisi

- 2 kullanıcı: `admin` / `admin123` (rol: admin), `viewer` / `viewer123`
  (rol: viewer) — şifreler pgcrypto ile bcrypt hashlenmiş halde saklanıyor.
- 4 ürün, 3 sipariş — SQL Runner'da hemen sorgu denemeye başlayabilmek için.

⚠️ Bu şifreler sadece **yerel geliştirme/öğrenim** amaçlıdır, gerçek bir
ortamda asla bu şekilde sabit/basit şifreler kullanılmaz.
