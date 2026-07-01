# Proje Dokümantasyonu

Bu klasör, projenin neden bu şekilde kurgulandığını adım adım açıklar. Her belge
kendi konusuna odaklanır, böylece ileride belirli bir kararın gerekçesine hızlıca
dönüp bakabilirsin.

- [01 - PostgreSQL Kurulumu ve Bağlantısı](01-postgresql-kurulum.md)
- [02 - Genel Mimari](02-mimari.md)
- [03 - Teknoloji Seçimleri ve Gerekçeleri](03-teknoloji-secimleri.md)
- [04 - Veritabanı Şeması](04-veritabani-semasi.md)

## Proje nedir?

Go (backend) + Vue 3 (frontend) ile geliştirilen, iki amaçlı bir öğrenim projesi:

1. **PostgreSQL öğrenimi** — kullanıcı arayüzden SQL komutları yazıp
   çalıştırabiliyor (kısıtlı ve güvenli bir "SQL Runner" üzerinden).
2. **Tablo erişim denetimi (audit)** — uygulama, kim hangi tabloya ne zaman
   hangi işlemi yaptı bilgisini kendi `audit_log` tablosuna kaydediyor ve bunu
   bir denetim panosunda (dashboard) gösteriyor.

## Şu ana kadar tamamlanan aşama

**Adım 1 — Veritabanı kurulumu** ✅ (bkz. [01-postgresql-kurulum.md](01-postgresql-kurulum.md))

Sıradaki adımlar `../plan.md` veya konuşma geçmişinde takip edilebilir; özetle:
Go backend iskeleti → JWT auth → audit log katmanı → SQL runner endpoint'i →
Vue frontend → SQL Runner UI → Audit Dashboard UI.
