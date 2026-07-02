# 02 - Genel Mimari

## Neden ayrı backend/frontend (monorepo)?

Go ve Vue tamamen farklı ekosistemler (farklı bağımlılık yöneticileri, farklı
build araçları). Bunları tek bir klasörde karıştırmak yerine, aynı repo
içinde iki bağımsız proje olarak ayırdık:

```
Go_Sorgu_denetim_proje1/
├── backend/     → Go modülü (API sunucusu)
├── frontend/    → Vue 3 + Vite uygulaması
└── docs/        → bu dokümantasyon
```

Bu ayrım şunu sağlıyor: `backend` kendi `go.mod`'una, `frontend` kendi
`package.json`'una sahip olacak; ikisi birbirinden bağımsız olarak
geliştirilip çalıştırılabilecek (iki ayrı terminalde `go run` ve
`npm run dev`).

## Backend iç yapısı (planlanan — Adım 2'de kurulacak)

```
backend/
├── cmd/server/main.go       → uygulamanın giriş noktası
├── internal/
│   ├── config/               → .env okuma, konfigürasyon struct'ı
│   ├── db/                    → GORM (*gorm.DB) bağlantısı kurulumu
│   ├── auth/                  → JWT üretme/doğrulama, bcrypt şifre kontrolü
│   ├── middleware/             → JWT doğrulama + audit log yazma katmanı
│   ├── handlers/               → HTTP endpoint'leri (login, sql-runner, audit)
│   └── models/                 → User, AuditLog gibi GORM modelleri — şema
│                                  buradaki struct tag'lerinden AutoMigrate
│                                  ile türetiliyor (bkz. 04)
├── migrations/                 → 001_schema.sql artık sadece tarihsel referans;
│                                  002_seed.sql hâlâ elle çalıştırılan seed verisi
└── .env
```

**Neden `internal/`?** Go'da `internal` klasörü, Go derleyicisi tarafından
"bu paketler sadece bu modül içinden import edilebilir" şeklinde
zorunlu kılınır. Böylece backend'in iç detayları (örneğin `db` paketi)
yanlışlıkla dışarıdan bağımlı bir pakete dönüşmez — bu bir Go standart
pratiğidir, öğrenmesi faydalı.

**Neden `cmd/server/`?** Go projelerinde birden fazla çalıştırılabilir program
olabileceği ihtimaline karşı (örn. ileride bir CLI aracı da eklenebilir)
yaygın kullanılan bir düzen; her çalıştırılabilir kendi `cmd/<isim>/main.go`
dosyasına sahip olur.

## Frontend iç yapısı (planlanan — Adım 6'da kurulacak)

```
frontend/
├── src/
│   ├── pages/      → LoginPage, SqlRunnerPage, AuditDashboardPage, ReferencePage
│   ├── stores/     → Pinia store (auth durumu, giriş yapan kullanıcı)
│   ├── router/     → sayfa yönlendirme (vue-router)
│   └── api/        → backend'e istek atan axios wrapper'ı
└── package.json
```

## İstek akışı (uçtan uca)

1. Kullanıcı Vue arayüzünden giriş yapar → backend JWT üretir.
2. Vue, her istekte JWT'yi `Authorization` header'ında gönderir.
3. Backend'deki middleware JWT'yi doğrular, kullanıcıyı ve rolünü çözer.
4. SQL Runner isteği geldiğinde: rol kontrolü (viewer=sadece SELECT,
   admin=hepsi) → yasaklı komut/tablo kontrolü → sorgu `app_user` ile
   çalıştırılır → sonuç hem kullanıcıya döner hem `audit_log` tablosuna
   yazılır (başarılı da olsa başarısız da olsa).
5. Audit Dashboard isteği geldiğinde: backend `audit_log` tablosunu
   filtreleyerek Vue'ya JSON olarak döner, Vue bunu tablo halinde gösterir.

Bu akışın kalbi: **her veritabanı erişimi audit_log'a düşer.** Bu yüzden
audit loglama, tek tek her handler'da tekrar tekrar yazılmak yerine ortak bir
katmanda (bkz. `internal/middleware`) merkezi olarak yapılacak — tek bir yerde
tanımlanıp her sorguya otomatik uygulanacak.
