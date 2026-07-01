# 03 - Teknoloji Seçimleri ve Gerekçeleri

## Backend: Go + Gin + pgx

**Neden Go?** Proje adının kendisi ("Go_Sorgu_denetim_proje1") zaten Go
öğrenimini hedefliyor. Go, statik tipli, basit söz dizimine sahip ve
concurrency (goroutine) desteğiyle web servisleri yazmak için öğrenmesi
kolay bir dil.

**Neden Gin (web framework)?**
- Go'nun standart `net/http` paketine göre daha az boilerplate ile route,
  middleware ve JSON response yönetimi sağlıyor.
- Türkçe ve İngilizce kaynaklarda en yaygın öğretilen Go web framework'ü —
  öğrenim materyali bulmak kolay.
- Middleware zinciri (auth kontrolü, audit loglama gibi) Gin'de doğal ve
  anlaşılır bir şekilde kuruluyor.

*Alternatif değerlendirildi:* Sade `net/http` (daha fazla Go temeli öğretir
ama daha fazla tekrar eden kod) ve Fiber (Express.js'e benzer). Gin, ikisi
arasında iyi bir denge olduğu için seçildi.

**Neden pgx (PostgreSQL sürücüsü)?**
- Go'nun standart `database/sql` arayüzüyle de çalışabilen ama PostgreSQL'e
  özgü tipleri (array, jsonb, numeric vb.) ve performansı daha iyi destekleyen
  modern bir sürücü.
- `pgxpool` ile bağlantı havuzu (connection pool) yönetimi hazır geliyor —
  her istek için yeni bağlantı açmak yerine havuzdan bağlantı ödünç almak,
  gerçek dünya pratiğine daha yakın bir öğrenim sağlıyor.

## Frontend: Vue 3 + Vite

**Neden Vue 3?** Kullanıcının kendi isteği; ayrıca Vue'nun component tabanlı
yapısı (Login, SqlRunner, AuditDashboard gibi ayrı component'ler) bu projenin
doğal parçalanışına uyuyor.

**Neden Vite (build aracı)?** Vue ekosisteminin güncel standardı; hızlı
geliştirme sunucusu (anında yenileme) ile öğrenirken deneme-yanılma
döngüsünü kısaltıyor.

**Neden Pinia (state yönetimi)?** Giriş yapmış kullanıcının bilgisini
(username, role, JWT token) uygulamanın farklı sayfaları arasında paylaşmak
gerekiyor. Pinia, Vue 3'ün resmi state yönetim kütüphanesi ve Vuex'e göre
daha az boilerplate ile aynı işi görüyor.

## Kimlik doğrulama: JWT (JSON Web Token)

**Neden session/cookie yerine JWT?**
- Backend (Go) ve frontend (Vue) ayrı sunucularda/portlarda çalışacağı için
  (API + SPA mimarisi), JWT gibi stateless (durumsuz) bir doğrulama yöntemi
  CORS ve oturum yönetimini basitleştiriyor.
- Backend'in kullanıcı oturumunu bellekte veya ayrı bir session tablosunda
  tutmasına gerek kalmıyor — token'ın içindeki bilgi (user id, role) her
  istekte çözülüyor.

**Neden şifreler bcrypt ile hashleniyor?** Şifreleri düz metin veya geri
döndürülebilir şekilde (encrypt) saklamak temel bir güvenlik hatasıdır.
bcrypt tek yönlü bir hash fonksiyonu olduğu için veritabanı sızsa bile
şifreler doğrudan okunamaz. `pgcrypto`'nun `crypt()`/`gen_salt('bf')`
fonksiyonu ile üretilen hash, Go'daki `bcrypt.CompareHashAndPassword` ile
birebir uyumlu (bkz. [01-postgresql-kurulum.md](01-postgresql-kurulum.md)).

## Uygulama seviyesinde audit log (native pgAudit yerine)

Üç seçenek değerlendirildi:
1. **Uygulama seviyesinde audit log** (seçilen) — Go backend her sorguyu
   kendi `audit_log` tablosuna yazar.
2. PostgreSQL native `pgAudit` extension'ı — veritabanı seviyesinde loglama.
3. GRANT/REVOKE tabanlı RBAC + log.

**Neden 1. seçenek?** `pgAudit` kurulumu superuser yetkisi ve ekstra
konfigürasyon gerektiriyor, ayrıca logları dosya sisteminden okuyup Vue'ya
göstermek için ekstra bir parse/entegrasyon katmanı gerekir. Uygulama
seviyesinde loglama ise:
- Doğrudan bir PostgreSQL tablosu olduğu için Vue'dan SQL ile sorgulanması
  çok kolay (filtreleme, sayfalama, sıralama — hepsi `SELECT` ile).
- Hangi bilginin loglanacağını (kullanıcı adı, rol, sorgu metni, satır
  sayısı) tamamen biz kontrol ediyoruz.
- Öğrenim amacı için "audit sistemi nasıl tasarlanır" sorusuna daha somut
  bir cevap veriyor — kendi şemamızı, kendi middleware'imizi yazıyoruz.

RBAC (rol bazlı yetkilendirme) tamamen atlanmadı: `users.role` alanı
üzerinden **uygulama katmanında** basit bir yetki kontrolü yapılacak (viewer
sadece SELECT çalıştırabilir, admin hepsini yapabilir) — böylece hem audit
hem de RBAC kavramları öğrenilmiş oluyor, ama PostgreSQL'in kendi native
GRANT sistemine girmeden.

## Veritabanı: mevcut yerel PostgreSQL kurulumu (Docker değil)

Bilgisayarda zaten çalışan bir PostgreSQL 18 servisi olduğu için Docker
container'ı eklemek gereksiz bir katman olurdu. Bkz.
[01-postgresql-kurulum.md](01-postgresql-kurulum.md).
