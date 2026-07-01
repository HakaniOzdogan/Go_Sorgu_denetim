# Proje Dokümantasyonu

Bu klasör, projenin neden bu şekilde kurgulandığını adım adım açıklar. Her belge
kendi konusuna odaklanır, böylece ileride belirli bir kararın gerekçesine hızlıca
dönüp bakabilirsin.

- [01 - PostgreSQL Kurulumu ve Bağlantısı](01-postgresql-kurulum.md)
- [02 - Genel Mimari](02-mimari.md)
- [03 - Teknoloji Seçimleri ve Gerekçeleri](03-teknoloji-secimleri.md)
- [04 - Veritabanı Şeması](04-veritabani-semasi.md)
- [05 - Adım Adım Geliştirme Süreci](05-gelistirme-sureci.md)

## Proje nedir?

Go (backend) + Vue 3 (frontend) ile geliştirilen, iki amaçlı bir öğrenim projesi:

1. **PostgreSQL öğrenimi** — kullanıcı arayüzden SQL komutları yazıp
   çalıştırabiliyor (kısıtlı ve güvenli bir "SQL Runner" üzerinden).
2. **Tablo erişim denetimi (audit)** — uygulama, kim hangi tabloya ne zaman
   hangi işlemi yaptı bilgisini kendi `audit_log` tablosuna kaydediyor ve bunu
   bir denetim panosunda (dashboard) gösteriyor.

## Durum

Planlanan 9 adımın hepsi tamamlandı (bkz. [05-gelistirme-sureci.md](05-gelistirme-sureci.md)
için her adımın amacı, tasarımı ve kullanılan her fonksiyon/kavramın dökümü):

1. ✅ Veritabanı kurulumu (PostgreSQL, `app_user`, şema, seed)
2. ✅ Go backend iskeleti + config + DB bağlantısı
3. ✅ JWT tabanlı giriş (login)
4. ✅ Audit log + JWT middleware
5. ✅ SQL Runner endpoint'i (whitelist/blacklist güvenlik kontrolleri)
6. ✅ Vue frontend iskeleti (router, Pinia, login sayfası, CORS)
7. ✅ SQL Runner UI (blok tabanlı query builder)
8. ✅ Audit Dashboard UI (filtrelenebilir log listesi)
9. ✅ PostgreSQL komut rehberi sayfası + genel gözden geçirme
