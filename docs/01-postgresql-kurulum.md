# 01 - PostgreSQL Kurulumu ve Bağlantısı

## Ortamda ne bulduk

Bilgisayarda zaten iki ayrı PostgreSQL servisi kurulu ve çalışır durumdaydı:

| Servis              | Sürüm | Port | Veri klasörü              |
|---------------------|-------|------|----------------------------|
| postgresql-x64-18    | 18.4  | 5432 | `D:\Users\Hakan\Postgre`   |
| postgresql-x64-16    | 16    | 5433 | `C:\PostgreSQL16\data`     |

Docker kullanmadık çünkü bilgisayarda PostgreSQL zaten kurulu ve çalışıyordu;
ekstra bir container katmanı bu öğrenim projesi için gereksiz karmaşıklık
olurdu.

**Karar:** Proje için **PostgreSQL 18 (port 5432)** kullanılıyor — daha güncel
sürüm ve varsayılan port olduğu için tercih edildi.

`pg_hba.conf` dosyasında yerel bağlantılar için `scram-sha-256` (şifreli
kimlik doğrulama) tanımlı olduğunu doğruladık, yani her bağlantı kullanıcı
adı + şifre gerektiriyor (trust/güvensiz mod değil).

## Neden ayrı bir veritabanı ve ayrı bir rol oluşturduk

Uygulamanın `postgres` süper kullanıcısıyla bağlanması **kötü bir pratik**
olurdu: bir SQL Runner özelliği barındıran bir uygulamanın, sunucudaki *her*
veritabanını silebilecek/değiştirebilecek yetkilere sahip bir kullanıcıyla
çalışması güvenlik açısından çok riskli.

Bunun yerine **en az yetki prensibi (principle of least privilege)**
uygulandı:

1. Projeye özel bir veritabanı oluşturuldu: `sorgu_denetim_db`
2. Sadece bu veritabanına bağlanabilen, kısıtlı bir uygulama rolü oluşturuldu:
   `app_user`
3. `app_user`'a sadece kendi şemasındaki tablolar üzerinde yetki verildi
   (`GRANT ALL ON SCHEMA public TO app_user`) — sunucudaki diğer
   veritabanlarına dokunamaz.

Böylece SQL Runner özelliğinde bir kullanıcı ne kadar "tehlikeli" bir sorgu
denerse denesin (ki bunu ayrıca uygulama katmanında da engelleyeceğiz),
en kötü ihtimalle sadece kendi öğrenim veritabanını etkileyebilir.

## Kurulum adımları (yapılanlar)

```powershell
# 1) Proje veritabanını oluştur
psql -h 127.0.0.1 -p 5432 -U postgres -d postgres -c "CREATE DATABASE sorgu_denetim_db;"

# 2) Kısıtlı uygulama rolünü oluştur
psql -h 127.0.0.1 -p 5432 -U postgres -d postgres -c "CREATE ROLE app_user WITH LOGIN PASSWORD '...';"

# 3) Bu veritabanına bağlanma yetkisi ver
psql -h 127.0.0.1 -p 5432 -U postgres -d postgres -c "GRANT CONNECT ON DATABASE sorgu_denetim_db TO app_user;"

# 4) app_user'a şema üzerinde tablo oluşturma/kullanma yetkisi ver
psql -h 127.0.0.1 -p 5432 -U postgres -d sorgu_denetim_db -c "GRANT ALL ON SCHEMA public TO app_user;"

# 5) Şifre hash'leri için pgcrypto extension'ı etkinleştir
psql -h 127.0.0.1 -p 5432 -U postgres -d sorgu_denetim_db -c "CREATE EXTENSION IF NOT EXISTS pgcrypto;"
```

`pgcrypto` extension'ının açılma sebebi: `002_seed.sql` içinde deneme
kullanıcılarının şifrelerini `crypt(..., gen_salt('bf'))` ile **bcrypt**
formatında hashlemek. Bu format, Go tarafında kullanılacak
`golang.org/x/crypto/bcrypt` kütüphanesiyle birebir uyumlu — yani veritabanına
SQL ile eklenen bir şifre hash'i, Go kodundaki bcrypt doğrulamasıyla direkt
çalışır.

## Şema ve seed dosyaları nasıl uygulandı

**Güncelleme (GORM geçişi):** `001_schema.sql` artık elle çalıştırılmıyor.
Şema, backend başlarken `internal/models` altındaki struct tag'lerinden GORM
`AutoMigrate` ile otomatik oluşturuluyor/güncelleniyor (bkz.
`cmd/server/main.go`). Dosya sadece tarihsel referans olarak duruyor.

Seed verisi (`002_seed.sql`) AutoMigrate'in kapsamında değil — GORM sadece
şema (tablo/sütun/indeks) oluşturur, veri eklemez. Bu yüzden seed dosyası hâlâ
elle, backend ilk kez ayağa kalkıp tabloları oluşturduktan **sonra**
çalıştırılmalı:

```powershell
psql -h 127.0.0.1 -p 5432 -U app_user -d sorgu_denetim_db -f backend/migrations/002_seed.sql
```

`app_user` ile çalıştırılmasının sebebi: Go uygulaması da tablolara `app_user`
kimliğiyle bağlanıyor, o yüzden seed'in de aynı rolle çalışıp çalışmadığını
baştan doğrulamış olduk — production'da migration/seed'leri farklı (daha
yetkili) bir rolle çalıştırma ihtiyacı doğarsa bunu ileride ayırabiliriz, ama
öğrenim projesi için tek rol yeterli ve basit.

## Bağlantı bilgisi

`backend/.env` dosyasında saklanıyor:

```
DATABASE_URL=postgres://app_user:...@127.0.0.1:5432/sorgu_denetim_db?sslmode=disable
```

`.env` git'e eklenmeyecek (ileride `.gitignore`'a girecek) çünkü içinde
kimlik bilgisi var.

## Manuel bağlanma (psql / pgAdmin)

**psql:**
```powershell
psql -h 127.0.0.1 -p 5432 -U app_user -d sorgu_denetim_db
```

**pgAdmin:** Host `127.0.0.1`, Port `5432`, Database `sorgu_denetim_db`,
Username `app_user`.

Süper kullanıcı (`postgres`) bağlantısı sadece rol/veritabanı yönetimi gibi
idari işler için kullanılıyor, günlük geliştirme `app_user` ile yapılıyor.
