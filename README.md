# Sorgu Denetim — Kısıtlı PostgreSQL SQL Runner ve Audit Log Paneli

> Kullanıcıların tarayıcıdan güvenlik kontrollerinden geçen SQL sorguları çalıştırabildiği; her girişin, her sorgunun ve her reddedilen denemenin kim tarafından, ne zaman, hangi tabloda yapıldığını `audit_log` tablosuna yazıp bir denetim panelinde gösteren Go + Vue 3 uygulaması.

![SQL Runner arayüzü](staj-defteri/screenshots/2026-07-01-4-sql-runner-arayuz.png)

---

## Hangi sorunu çözüyor?

Bir ekibe veritabanında SQL pratiği yaptırmak ya da sınırlı veri erişimi vermek istediğinizde iki risk vardır: kullanıcı yanlışlıkla (ya da bilerek) tehlikeli bir komut çalıştırabilir ve sonradan "bu satırı kim sildi?" sorusunun cevabı olmaz.

Sorgu Denetim her sorguyu çalıştırmadan önce doğrular ve sonucu ne olursa olsun kayda geçirir:

```
JWT ile giriş → Sorgu yaz / bloklarla oluştur → Validator (whitelist + blacklist + rol) → Çalıştır (5 sn timeout) → audit_log → Admin Audit Dashboard
```

## Öne çıkan özellikler

| | Özellik | Ne işe yarar? |
|---|---|---|
| 🔐 | **JWT ile giriş ve roller** | `bcrypt` ile doğrulanan şifreler, 24 saat geçerli HS256 token. `admin` ve `viewer` olmak üzere iki rol var. |
| ✅ | **Tablo whitelist'i** | SQL Runner yalnızca `products` ve `orders` tablolarına izin verir; `users` ve `audit_log` bilerek dışarıda bırakılmıştır. |
| ⛔ | **Tehlikeli komut blacklist'i** | `DROP`, `TRUNCATE`, `ALTER`, `GRANT`, `REVOKE`, `CREATE`, `COPY`, `VACUUM`, `EXECUTE`, `CALL`, `DO`, `ATTACH` kelimelerini içeren sorgular reddedilir. |
| 🧱 | **Stacked query ve yorum koruması** | Tek istekte birden fazla statement (`;`) ve SQL yorumları (`--`, `/* */`) engellenir. |
| 👁️ | **Rol bazlı işlem kısıtı** | `viewer` yalnızca `SELECT` çalıştırabilir; `admin` `SELECT / INSERT / UPDATE / DELETE` kullanabilir. |
| ⏱️ | **Kaynak sınırları** | Her sorgu 5 saniyelik context timeout ile çalışır; `SELECT` sonuçları en fazla 200 satırla sınırlanır. |
| 📝 | **Kapsamlı audit log** | Başarılı/başarısız girişler (`LOGIN`), reddedilen sorgular (`REJECTED`) ve çalışan sorgular; kullanıcı, tablo, işlem, sorgu metni, hata mesajı ve etkilenen satır sayısıyla kaydedilir. |
| 📊 | **Audit Dashboard** | Yalnızca admin'e açık; kullanıcı adı, tablo ve işlem türüne göre filtrelenebilen, en yeni 100 kaydı gösteren panel. |
| 🧩 | **Blok tabanlı query builder** | Komut → tablo → kolon → WHERE → ORDER BY → LIMIT bloklarına tıklayarak sorgu oluşturma; seçilen komuta göre yalnızca anlamlı bloklar gösterilir. |
| 📚 | **PostgreSQL komut rehberi** | SELECT, WHERE, JOIN, GROUP BY gibi komutlar için örnekli referans sayfası. |

## Mimari

```mermaid
flowchart LR
    subgraph FE["Frontend — Vue 3 + Vite"]
        P["pages/<br/>Login · SqlRunner · AuditDashboard · Reference"]
        S["stores/auth.js (Pinia)<br/>token + rol, localStorage"]
        C["api/client.js (axios)"]
        P --> C --> S
    end

    subgraph BE["Backend — Go + Gin (cmd/server)"]
        MW["middleware/auth.go<br/>RequireAuth · RequireRole"]
        AH["handlers/auth_handler.go<br/>POST /login"]
        SH["handlers/sqlrunner_handler.go<br/>POST /sql-runner"]
        DH["handlers/audit_handler.go<br/>GET /audit"]
        V["sqlrunner/validator.go<br/>whitelist · blacklist · rol"]
        AU["audit/audit.go<br/>Logger.Record"]
        MW --> SH
        MW --> DH
        SH --> V
        SH --> AU
        AH --> AU
    end

    C -- "HTTP + Bearer token" --> AH
    C --> MW
    SH -- "Raw / Exec (5 sn timeout)" --> DB[("PostgreSQL<br/>products · orders<br/>users · audit_log")]
    AU --> DB
    DH --> DB
```

## Teknoloji yığını

| Katman | Teknoloji |
|---|---|
| Backend | Go, Gin, `gin-contrib/cors` |
| Veritabanı | PostgreSQL, GORM (`gorm.io/driver/postgres`), AutoMigrate |
| Kimlik doğrulama | `golang-jwt/jwt/v5` (HS256), `golang.org/x/crypto/bcrypt` |
| Yapılandırma | `joho/godotenv` |
| Frontend | Vue 3, Vue Router 4, Pinia, Vite |
| HTTP istemcisi | axios |

## Kurulum ve çalıştırma

Gereksinimler: Go (go.mod: `go 1.26`) · PostgreSQL · Node.js · npm

### 1. Veritabanı ve uygulama kullanıcısı

```bash
psql -U postgres -c "CREATE DATABASE sorgu_denetim_db;"
psql -U postgres -c "CREATE ROLE app_user WITH LOGIN PASSWORD '<guclu-bir-sifre>';"
psql -U postgres -c "GRANT CONNECT ON DATABASE sorgu_denetim_db TO app_user;"
psql -U postgres -d sorgu_denetim_db -c "GRANT ALL ON SCHEMA public TO app_user;"
psql -U postgres -d sorgu_denetim_db -c "CREATE EXTENSION IF NOT EXISTS pgcrypto;"   # seed'deki crypt() için
```

Ayrıntılı açıklama: [`docs/01-postgresql-kurulum.md`](docs/01-postgresql-kurulum.md)

### 2. Backend

`backend/.env` dosyasını oluşturun:

```env
DATABASE_URL=postgres://app_user:<sifre>@127.0.0.1:5432/sorgu_denetim_db?sslmode=disable
JWT_SECRET=<uzun-ve-rastgele-bir-deger>
SERVER_PORT=8080
```

`DATABASE_URL` ve `JWT_SECRET` zorunludur; eksikse sunucu başlamaz.

```bash
cd backend
go run ./cmd/server
```

İlk çalıştırmada tablolar GORM `AutoMigrate` ile `internal/models` altındaki struct'lardan oluşturulur. Ardından deneme kullanıcılarını ve örnek verileri yükleyin:

```bash
psql -U app_user -d sorgu_denetim_db -f migrations/002_seed.sql
```

Seed dosyası `admin` (admin rolü) ve `viewer` (viewer rolü) kullanıcılarını oluşturur; deneme şifreleri dosyanın içindedir, paylaşılan bir ortamda değiştirin.

Sağlık kontrolü (veritabanına ping atar):

```bash
curl http://localhost:8080/health
# {"status":"ok","database":"connected"}
```

### 3. Frontend

```bash
cd frontend
npm install
npm run dev               # http://localhost:5173
```

API adresi `frontend/.env` içindeki `VITE_API_BASE_URL` değişkeninden okunur (varsayılan `http://localhost:8080`). Backend CORS ayarı `http://localhost:5173` origin'ine izin verir.

## API uç noktaları

| Metot | Yol | Yetki | Açıklama |
|---|---|---|---|
| `GET` | `/health` | — | Uygulama + veritabanı durumu |
| `POST` | `/login` | — | `{username, password}` → JWT; her deneme audit'e yazılır |
| `POST` | `/sql-runner` | Giriş | `{query}` → `SELECT` için `{columns, rows, row_count}`, yazma işlemleri için `{row_count}`; reddedilen sorguda `403` |
| `GET` | `/audit` | `admin` | Son 100 audit kaydı; filtreler: `username`, `table`, `operation` |

Örnek reddedilen istek:

```bash
curl -X POST http://localhost:8080/sql-runner \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"query":"SELECT * FROM users"}'
# 403 {"error":"'users' tablosuna SQL Runner üzerinden erişim izni yok"}
```

## Proje yapısı

```
Go_Sorgu_denetim/
├── backend/
│   ├── cmd/server/main.go        # config, GORM bağlantısı, AutoMigrate, Gin rotaları
│   ├── internal/
│   │   ├── config/               # .env okuma (zorunlu değişken kontrolü)
│   │   ├── db/                   # GORM bağlantısı
│   │   ├── auth/                 # JWT + bcrypt
│   │   ├── middleware/           # RequireAuth, RequireRole
│   │   ├── handlers/             # auth, sqlrunner, audit
│   │   ├── sqlrunner/validator.go# sorgu doğrulama kuralları
│   │   ├── audit/audit.go        # audit_log yazıcı
│   │   └── models/               # User, Product, Order, AuditLog
│   └── migrations/               # 001 (referans şema), 002 (seed)
├── frontend/
│   └── src/{pages,stores,router,api}
├── docs/                         # kurulum, mimari, teknoloji seçimleri, şema, geliştirme süreci
└── staj-defteri/                 # günlük staj notları ve ekran görüntüleri
```

## Tasarım kararları

- **Önce doğrula, her durumda kaydet:** Validator'ı geçemeyen sorgu çalıştırılmaz ama `REJECTED` olarak audit'e yazılır; böylece denenen saldırılar da görünür olur.
- **Audit yazımı ana akışı bozmaz:** `Logger.Record` hata döndürmez; audit kaydı başarısız olursa yalnızca sunucu loguna düşer, kullanıcının isteği etkilenmez.
- **ORM'in sınırını bilmek:** Uygulamanın geri kalanı GORM modelleriyle çalışırken serbest SQL için sabit bir model olmadığından SQL Runner'da GORM'un `Raw` / `Exec` metodları kullanılıyor ve kolonlar dinamik olarak okunuyor.
- **Ayrı veritabanı kullanıcısı:** Uygulama `postgres` süper kullanıcısıyla değil, yalnızca kendi veritabanında yetkili `app_user` ile bağlanır.
- **Bilinen sınır:** Validator regex tabanlıdır ve tablo adını sorgudaki ilk `FROM` / `INTO` / `UPDATE` ifadesinden çıkarır; tam bir SQL parser değildir. Kod içindeki notta da belirtildiği gibi öğrenim amaçlı tehdit modeli için tasarlanmıştır; JOIN veya alt sorgu ile ikinci bir tabloya erişim bu kontrolle yakalanmaz.

Kararların ayrıntılı gerekçeleri [`docs/`](docs/README.md) klasöründedir.

---

Bu proje, Arjeta'daki Go stajı (Temmuz 2026) kapsamında geliştirilmiştir.
