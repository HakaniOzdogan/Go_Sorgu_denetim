# 05 - Adım Adım Geliştirme Süreci

Bu belge, projeyi hangi sırayla, neden ve nasıl kurduğumuzu; her adımda
yazılan her fonksiyon/kavramı atlamadan özetler. Kod detayları için ilgili
dosyaya, tasarım gerekçeleri için [03-teknoloji-secimleri.md](03-teknoloji-secimleri.md)
ve [04-veritabani-semasi.md](04-veritabani-semasi.md)'ye bakılabilir.

---

## Backend Adım 1 — Go modülü + minimal HTTP sunucusu

**Amaç:** Go modülünün ve web framework'ünün doğru kurulduğunu, veritabanına
hiç dokunmadan, en küçük parçada doğrulamak.

**Ne yapıldı:**
- `go mod init sorgu-denetim-backend` ile Go modülü başlatıldı.
- `github.com/gin-gonic/gin` bağımlılığı eklendi.
- `cmd/server/main.go` içinde tek bir `/health` endpoint'i olan bir Gin
  sunucusu yazıldı (`gin.Default()`, `router.GET(...)`, `c.JSON(...)`).

**Kavramlar:** Go modülü (`go.mod`/`go.sum`), Gin router ve `gin.Context`,
JSON response üretimi, `go build`/`go run` ile derleme-çalıştırma.

---

## Backend Adım 2 — Config okuma + gerçek PostgreSQL bağlantısı

**Amaç:** Sunucunun, `.env` dosyasından okuduğu ayarlarla gerçek veritabanına
bağlanabildiğini ve bu bağlantının canlı olduğunu doğrulamak.

**Ne yapıldı:**
- `internal/config/config.go` → `Config` struct'ı (`DatabaseURL`,
  `JWTSecret`, `ServerPort`), `Load()` fonksiyonu `.env`'i `godotenv.Load()`
  ile okur; `mustGetEnv` zorunlu değişken eksikse `log.Fatalf` ile programı
  durdurur, `getEnvOrDefault` opsiyonel değişkenler için varsayılan sağlar.
- `internal/db/db.go` → `NewPool(databaseURL string)` fonksiyonu:
  `context.WithTimeout` ile 5 saniyelik sınır koyar, `pgxpool.New(...)` ile
  bağlantı havuzunu kurar, `pool.Ping(ctx)` ile bağlantıyı gerçekten test
  eder; başarısızsa havuzu kapatıp hatayı `%w` ile sarmalayarak döner.
- `main.go` güncellendi: `config.Load()` → `db.NewPool(...)` → `defer
  pool.Close()`; `/health` artık `pool.Ping` yaparak DB durumunu da raporlar
  (`503` veya `200`).

**Kavramlar:** Ortam değişkenleri ve `.env`, `context.WithTimeout` ile zaman
aşımı, connection pool (bağlantı havuzu) kavramı, `defer` ile kaynak
temizleme, hata sarmalama (`fmt.Errorf("...: %w", err)`).

---

## Backend Adım 3 — JWT tabanlı giriş (login)

**Amaç:** Kullanıcı adı/şifre ile giriş yapılabilmesini ve başarılı girişte
kimliği taşıyan bir token üretilmesini sağlamak.

**Ne yapıldı:**
- `internal/models/user.go` → `User` struct'ı (`ID`, `Username`,
  `PasswordHash`, `Role`), veritabanı satırlarını Go koduna taşımak için.
- `internal/auth/password.go` → `CheckPassword(plain, hash string) error`:
  `bcrypt.CompareHashAndPassword` ile veritabanındaki hash'i doğrular.
- `internal/auth/jwt.go` → `Claims` struct'ı (`UserID`, `Username`, `Role` +
  gömülü `jwt.RegisteredClaims`); `GenerateToken(...)` HS256 ile imzalı bir
  JWT üretir (24 saat geçerli); `ParseToken(...)` gelen bir token'ı doğrular
  ve imzalama yönteminin HMAC olduğunu bilerek kontrol eder (algoritma
  değiştirme saldırılarına karşı).
- `internal/handlers/auth_handler.go` → `AuthHandler` struct'ı (`pool`,
  `jwtSecret`, `auditLog` — dependency injection deseni); `Login(c
  *gin.Context)`: kullanıcıyı parametrized SQL sorgusuyla (`$1`) çeker,
  şifreyi doğrular, başarılıysa token üretip döner. Kullanıcı bulunamadı ile
  şifre yanlış durumları **kullanıcıya** aynı genel mesajla döner (user
  enumeration'ı önlemek için).

**Kavramlar:** bcrypt ile tek yönlü şifre hash'leme, JWT (header.payload.signature),
HS256 simetrik imzalama, struct embedding (`jwt.RegisteredClaims`),
parametrized query ile SQL injection koruması, dependency injection (struct +
constructor deseni), user enumeration saldırısına karşı bilinçli aynı hata
mesajı kullanımı.

---

## Backend Adım 4 — Audit log + JWT middleware

**Amaç:** (1) gelen isteklerden "kim istek atıyor" bilgisini JWT'den çözüp
çıkarmak, (2) her veritabanı erişimini kalıcı olarak kaydeden merkezi bir
katman kurmak. Test verisi olarak login denemeleri (başarılı/başarısız)
kullanıldı.

**Ne yapıldı:**
- `internal/audit/audit.go` → `Entry` struct'ı (`UserID *int`,
  `ErrorMessage *string` gibi pointer alanlarla gerçek `NULL` ifade edilir);
  `Logger.Record(ctx, entry)`: `audit_log` tablosuna `INSERT` atar, **hata
  döndürmez** (best-effort logging — audit yazımı başarısız olsa bile asıl
  işlem etkilenmemeli).
- `internal/middleware/auth.go` → `RequireAuth(jwtSecret string)
  gin.HandlerFunc`: `Authorization: Bearer <token>` header'ını okur,
  `auth.ParseToken` ile doğrular, geçerliyse `c.Set("claims", ...)` ile
  context'e yazar, geçersizse `c.AbortWithStatusJSON` ile isteği **durdurur**
  (401); `RequireRole(role string)`: context'teki claims'in rolünü kontrol
  eder, uymuyorsa 403 ile durdurur; `CurrentUser(c)`: context'ten claims'i
  okumak için yardımcı fonksiyon.
- `auth_handler.go` güncellendi: her login denemesinde (kullanıcı yok / şifre
  yanlış / başarılı) `auditLog.Record(...)` çağrılır — kullanıcıya dönen
  mesaj hep aynı olsa da, audit_log'daki `error_message` gerçek sebebi
  ayırt eder.
- `internal/handlers/audit_handler.go` → `AuditHandler.List`: `GET /audit`,
  opsiyonel `username`/`table`/`operation` filtreleriyle (`($1 = '' OR ...)`
  SQL deseni) son 100 kaydı döner; sadece `admin` rolüne açık
  (`RequireAuth` + `RequireRole("admin")` zincirlemesiyle).

**Kavramlar:** Middleware zinciri (`gin.HandlerFunc` üreten fonksiyonlar,
closure ile bağımlılık taşıma), `c.Abort...` ile isteği tamamen durdurma,
context'e veri yazma/okuma (`c.Set`/`c.Get`), pointer ile SQL `NULL` ifade
etme, best-effort logging deseni, opsiyonel filtreleme için tek SQL sorgusu
deseni, rol bazlı erişim kontrolü (401 vs 403 farkı).

---

## Backend Adım 5 — SQL Runner (öğrenim modülünün çekirdeği)

**Amaç:** Kullanıcının serbestçe SQL yazıp çalıştırabildiği, ama güvenlik
sınırları içinde kalan bir "sorgu editörü" endpoint'i kurmak.

**Ne yapıldı:**
- `internal/sqlrunner/validator.go` → `Validate(rawQuery, role string)
  (ValidatedQuery, error)`: sırasıyla (1) `ensureSingleStatement` ile `;` ile
  art arda sorgu (stacked query) ve yorum (`--`, `/*`) engeli, (2)
  `dangerousKeywords` listesiyle (`DROP`, `TRUNCATE`, `ALTER`, `GRANT`,
  `CREATE`, vb.) kelime bazlı blacklist kontrolü, (3) `detectOperation` ile
  sadece `SELECT`/`INSERT`/`UPDATE`/`DELETE` komutlarına izin, (4) `role ==
  "viewer"` ise sadece `SELECT`'e izin, (5) `detectTable` (regex ile
  `FROM`/`INTO`/`UPDATE` sonrası tablo adını çıkarır) + `allowedTables`
  whitelist'i (`products`, `orders` — `users`/`audit_log` bilerek dışlandı).
- `internal/handlers/sqlrunner_handler.go` → `SQLRunnerHandler.Execute`:
  isteği doğrular (`sqlrunner.Validate`), reddedilirse `operation: "REJECTED"`
  olarak audit'e yazar; kabul edilirse `context.WithTimeout` (5 saniye) ile
  çalıştırır. `runSelect`: `pool.Query` + `rows.FieldDescriptions()` ile
  kolon adlarını, `rows.Values()` ile her satırın değerlerini dinamik olarak
  okuyup `[]map[string]any` JSON'una çevirir (`maxRows = 200` ile sınırlı).
  `runWrite`: `pool.Exec` + `tag.RowsAffected()` ile etkilenen satır sayısını
  döner. `logResult`: her iki yolun da sonucunu (başarı/hata, satır sayısı)
  `audit_log`'a yazar.

**Kavramlar:** Whitelist/blacklist güvenlik deseni, regex ile basit SQL
ayrıştırma (tam bir parser değil, öğrenim projesinin tehdit modeli için
yeterli), stacked query / SQL injection koruması, `context.WithTimeout` ile
sorgu zaman aşımı, dinamik (önceden bilinmeyen) kolonlarla çalışma
(`FieldDescriptions`/`Values`), sonuç satır sayısını sınırlama (DoS'a karşı
basit koruma), rol bazlı komut kısıtlama.

---

## Frontend Adım 6 — Vue 3 + Vite iskeleti

**Amaç:** Backend'e bağlanabilen, oturum durumunu yöneten ve sayfalar arası
yönlendirme yapabilen bir SPA (Single Page Application) temeli kurmak.

**Ne yapıldı:**
- `npm create vite@latest frontend -- --template vue` ile proje oluşturuldu;
  `vue-router`, `pinia`, `axios` eklendi.
  - **Not:** `vue-router` ilk kurulumda beklenmedik şekilde **v5** (çok yeni,
    kararsız bir major sürüm) geldi ve sayfa hiç render olmadı (boş ekran).
    Bilinen/stabil **v4**'e sabitlenerek sorun çözüldü — bağımlılık
    sürümlerini kontrol etmenin önemine dair somut bir ders.
- `src/api/client.js` → `apiClient` (axios instance, `baseURL` ile);
  **request interceptor**: her isteğe otomatik `Authorization: Bearer
  <token>` ekler; **response interceptor**: `401` gelirse otomatik
  `authStore.logout()` çağırır.
- `src/stores/auth.js` → Pinia store (`state`: `token`/`username`/`role`,
  `loadFromStorage()` ile `localStorage`'dan geri yüklenir; `getters`:
  `isAuthenticated`, `isAdmin`; `actions`: `login()` (düz `axios` ile —
  interceptor'la döngüsel bağımlılığı önlemek için), `logout()`,
  `persist()`). `localStorage` kullanımı, sayfa yenilenince (F5) oturumun
  kaybolmaması için.
- `src/router/index.js` → `createRouter`/`createWebHistory`; route'larda
  `meta: { requiresAuth, requiresAdmin }`; `router.beforeEach` (navigation
  guard) ile: giriş yapılmamışsa korumalı sayfalara erişim engellenir,
  admin olmayan `/audit`'e giremez, zaten girişliyken `/login`'e gitmek
  otomatik `/sql-runner`'a yönlendirilir.
- `src/main.js` → `app.use(createPinia())`, `app.use(router)`.
- `src/App.vue` → `v-if="authStore.isAuthenticated"` ile koşullu navbar,
  `<RouterLink>`/`<RouterView>`.
- `src/pages/LoginPage.vue` → `<script setup>` (Composition API), `ref` ile
  reaktif form alanları, `v-model` ile iki yönlü bağlama, `@submit.prevent`
  ile sayfa yenilenmesini engelleme, `async/await` ile login isteği,
  `err.response?.data?.error ?? '...'` ile güvenli hata okuma.
- **Backend tarafında CORS eklendi** (`github.com/gin-contrib/cors`):
  Vite dev sunucusu (`:5173`) farklı bir origin olduğu için, backend'in
  (`:8080`) bu origin'den gelen isteklere izin vermesi gerekti
  (`AllowOrigins`, `AllowMethods`, `AllowHeaders`, `AllowCredentials`).

**Kavramlar:** SPA (Single Page Application), axios interceptor, Pinia
(state/getters/actions), `localStorage` ile kalıcı oturum, vue-router
navigation guard ve `meta`, Composition API (`<script setup>`, `ref`,
`v-model`), CORS (Cross-Origin Resource Sharing), bağımlılık sürüm riski.

---

## Frontend Adım 7 — SQL Runner UI (iki aşamada geliştirildi)

**Amaç:** Kullanıcının SQL yazıp çalıştırabildiği, sonucu tablo halinde
gördüğü arayüz. İkinci aşamada, kullanıcı isteğiyle basit metin ekleme
yerine gerçek bir **query builder** mantığına dönüştürüldü.

**1. Aşama — temel editör:**
- `<textarea v-model="query">` + "Çalıştır" butonu; `apiClient.post('/sql-runner', ...)`
  ile backend'e gönderilir; `SELECT` sonuçları için dinamik `<table>`
  (kolonlar önceden bilinmediğinden `v-for="col in columns"` ile), diğer
  komutlar için "X satır etkilendi" mesajı; hata backend'den geldiği gibi
  kırmızı gösterilir.

**2. Aşama — blok tabanlı query builder (kullanıcı talebiyle):**
- `selection` (bir `reactive()` nesnesi) → `command`, `table`, `columns`
  (çoklu), `template`, `where`, `orderBy`, `limit` alanlarını tutar. Her
  grup **kendi durumunu bağımsız** tutar; aynı gruptan yeni bir seçim
  **eskisinin yerine geçer** (replace, append değil); `columns` hariç tüm
  gruplar **tekli seçim**, `columns` **çoklu seçim (toggle)**.
- `visibleGroups` (bir `computed`) → hangi blok gruplarının o an anlamlı
  olduğunu **seçili komuta göre dinamik** hesaplar (örn. `INSERT INTO`
  seçiliyken `WHERE`/`Sıralama`/`Limit` grupları hiç gösterilmez).
- `itemsFor(groupKey)` → bazı grupların **içeriği de** bağlama göre değişir:
  `columns` grubu, seçili `table`'a göre doğru kolon isimlerini listeler
  (tablo seçilmeden "Önce bir tablo seç" uyarısı gösterilir); `template`
  grubu, `command`'a göre `VALUES` (INSERT) ya da `SET` (UPDATE) şablonunu
  gösterir.
- `selectItem(groupKey, value)` → tıklanan bloğu ilgili `selection` alanına
  yazar/kaldırır; **komut değiştiğinde**, yeni komutla ilgisiz eski
  seçimleri (örn. SELECT'e özel `orderBy`/`limit`) otomatik temizler;
  **tablo değiştiğinde** eski tabloya ait kolon seçimlerini temizler.
- `builtQuery` (bir `computed`) → `selection`'dan, **her zaman doğru SQL
  sözdizim sırasıyla** (`SELECT ... FROM ... WHERE ... ORDER BY ... LIMIT
  ...`) bir sorgu metni üretir.
- `watch(builtQuery, ...)` → `builtQuery` her değiştiğinde (bir bloğa her
  tıklandığında) sonucu `query` (textarea'nın bağlı olduğu ref) içine yazar;
  kullanıcı isterse kutuya elle de yazabilir.
- Aktif bloklar `.active` class'ıyla (mor arka plan) görsel olarak
  vurgulanır (`:class="{ active: isActive(...) }"`).

**Ayrıca (kullanıcı geri bildirimiyle):** `style.css`'de Vite şablonundan
kalan `color-scheme: light dark` satırı kaldırıldı ve form elemanlarına
(`button`/`input`/`textarea`) açık, okunaklı renkler **açıkça** verildi —
işletim sistemi karanlık modda olsa bile arayüzün öngörülebilir/okunaklı
kalması için (tarayıcının varsayılan koyu form stilini miras almasın diye).

**Kavramlar:** `reactive()` ile çok alanlı state, `computed` ile türetilmiş/
dinamik veri, `watch` ile bir reaktif değeri başka birine senkronize etme,
tekli/çoklu seçim (toggle) desenleri, durum makinesi benzeri "bağlama göre
görünürlük" mantığı, `color-scheme` CSS özelliğinin native form kontrollerini
nasıl etkilediği.

---

## Frontend Adım 8 — Audit Dashboard UI

**Amaç:** Adım 4/5'te biriken `audit_log` kayıtlarını, filtrelenebilir bir
tabloda görüntülemek (sadece `admin` rolüne açık, router guard'ıyla zaten
korunuyordu).

**Ne yapıldı:**
- `filters` (ref) → `username`/`table`/`operation`; `fetchLogs()` →
  `apiClient.get('/audit', { params: filters.value })` (axios, objeyi
  otomatik query string'e çevirir); `onMounted(fetchLogs)` → sayfa
  açılır açılmaz otomatik ilk yükleme.
- `<select v-model="filters.operation">` → dropdown'da da `v-model` aynı
  şekilde çalışır.
- `formatDate(value)` → `new Date(value).toLocaleString('tr-TR')` ile ISO
  tarihi okunur Türkçe formata çevirir.
- `:class="{ failed: !log.success }"` → başarısız satırları DOM'dan
  kaldırmadan (`v-if` değil), sadece görsel olarak (kırmızımsı arka plan)
  ayırt eder.
- Hata mesajı olan kayıtlarda, sorgunun altında `error_message` ayrıca
  gösterilir.

**Kavramlar:** `onMounted` lifecycle hook, axios `params` ile query string
üretimi, `<select>` üzerinde `v-model`, tarih biçimlendirme
(`toLocaleString`), satır bazlı koşullu CSS class (`:class` obje sözdizimi).

---

## Frontend Adım 9 — PostgreSQL komut rehberi + genel gözden geçirme

**Amaç:** Öğrenim materyalini (temel SQL komutları, `products`/`orders`
üzerinden örneklerle) statik bir sayfada toplamak; ardından tüm projeyi
(backend + frontend) baştan sona bir kez daha derleyip doğrulamak.

**Ne yapıldı:**
- `src/pages/ReferencePage.vue` → hiçbir backend çağrısı yapmayan, sabit bir
  `sections` dizisinden (`title`/`description`/`examples`) `v-for` ile
  render edilen bir referans sayfası (SELECT, WHERE, ORDER BY, LIMIT,
  INSERT, UPDATE, DELETE, JOIN, GROUP BY).
- Router'a `/reference` eklendi (`requiresAuth: true`), navbar'a "Komut
  Rehberi" linki eklendi.
- Son doğrulama: backend `go vet ./...` + `go build ./...`, frontend `npm
  run build` — hepsi hatasız geçti; her iki dev sunucusu da (`:8080`,
  `:5173`) canlı olarak test edildi.

**Kavramlar:** Statik/veri-güdümlü render (`v-for` ile sabit bir diziden
UI üretmek), projenin uçtan uca derlenebilirliğinin doğrulanması.

---

## Genel özet — parçaların birbirine bağlanışı

```
[Vue: LoginPage] --POST /login--> [Go: AuthHandler.Login]
      |                                  |
      | JWT alır, Pinia store'a yazar    | audit_log'a LOGIN kaydı yazar
      v                                  v
[Vue: apiClient interceptor'ı            [PostgreSQL: users, audit_log]
 her isteğe JWT ekler]
      |
      v
[Vue: SqlRunnerPage] --POST /sql-runner--> [Go: RequireAuth -> SQLRunnerHandler]
      |                                          |
      | blok tabanlı query builder ile           | sqlrunner.Validate (whitelist/
      | SQL metni oluşturur                      | blacklist/rol kontrolü)
      v                                          v
[sonuç tablosu]                          [PostgreSQL: products, orders]
                                                 |
                                                 v
                                          [audit_log'a SELECT/INSERT/... kaydı]
                                                 |
                                                 v
[Vue: AuditDashboardPage] <--GET /audit-- [Go: RequireAuth + RequireRole(admin)
                                            -> AuditHandler.List]
```
