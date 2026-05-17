# Insider Case — Premier League Simülasyonu

Insider Development Intern Hiring Day case study'si için **Go + Gin + PostgreSQL** ile yazılmış bir lig simülasyon servisi.

- 6 takımlı **çift devreli round-robin** (10 hafta × 3 maç = 30 maç)
- Takımlar Premier League "Big Six": **Manchester City, Arsenal, Liverpool, Chelsea, Tottenham Hotspur, Manchester United**
- Premier League puanlama (G=3, B=1, M=0) ve sıralama kuralları (Pts → GD → GF → Name)
- Takım gücüne dayalı **Poisson** skor üretimi (ev avantajı dahil)
- **Monte Carlo** (10.000 iter) ile şampiyonluk yüzde tahmini
- Hafta hafta oynat (`Next Week`) veya tüm ligi tek seferde simüle et (`Play All`)
- Maç sonuçları **PUT** ile düzenlenebilir; lig tablosu ve tahminler otomatik yenilenir
- Interface-based design + struct composition (zorunlu gereksinim) — domain katmanı her şeyi `ports.go` üzerinden enjekte alır

## Cloud Deploy

Bu repo Render Blueprint ([`render.yaml`](render.yaml)) ile hazırdır. Tek tıkla deploy talimatları için [DEPLOYMENT.md](DEPLOYMENT.md).

## Hızlı Başlangıç (Docker Compose)

```bash
docker compose up --build
```

- API: <http://localhost:8080>
- Healthcheck: `GET /health`
- PostgreSQL: `localhost:5432` (user: `insider`, db: `insider`)

İlk açılışta `internal/db/migrations/001_init.up.sql` otomatik uygulanır ve Big Six takımları seed'lenir.

## Local Çalıştırma (Docker'sız)

1. PostgreSQL 13+ kur, bir DB aç (`insider` kullanıcısı / `insider` şifresi / `insider` veritabanı).
2. (İsteğe bağlı) Migration'ı manuel uygula — API zaten startup'ta otomatik uyguluyor:
   ```bash
   psql "postgres://insider:insider@localhost:5432/insider?sslmode=disable" -f internal/db/migrations/001_init.up.sql
   ```
3. Çalıştır:
   ```bash
   cp .env.example .env
   go run ./cmd/server
   ```

## Mimari

```
cmd/server/main.go                  ← DI wiring, graceful shutdown
└── internal/
    ├── domain/                     ← entity'ler + interface kontratları
    │   └── ports.go                ← TeamRepository, MatchRepository,
    │                                  LeagueRepository, MatchSimulator,
    │                                  Predictor, StandingsCalculator,
    │                                  FixtureGenerator
    ├── repository/postgres/        ← pgx-tabanlı concrete implementations
    ├── service/
    │   ├── fixture.go              ← circle-method round-robin
    │   ├── simulator.go            ← Knuth Poisson + strength-based XG
    │   ├── standings.go            ← Premier League sıralama
    │   ├── league.go               ← play-next / play-all / edit / reset
    │   └── predictor.go            ← Monte Carlo (10k iterasyon)
    ├── handler/                    ← Gin HTTP handler'lar + router
    ├── db/postgres.go              ← pgxpool wrapper
    └── config/config.go            ← env okuma
```

Servis katmanı struct composition kullanır; örneğin `LeagueService` repository ve simulator interface'lerini constructor üzerinden alır. Bu yapı sayesinde test'lerde mock'lanabilir veya farklı bir DB ile değiştirilebilir.

## Endpoint'ler

| Method | Path | Açıklama |
|--------|------|----------|
| `GET`  | `/health` | Sağlık kontrolü |
| `GET`  | `/api/teams` | Takımları listele |
| `POST` | `/api/leagues` | Yeni lig oluştur (body opsiyonel — boşsa Big Six default) |
| `GET`  | `/api/leagues/:id` | Lig meta (durum, hafta) |
| `GET`  | `/api/leagues/:id/standings` | Lig tablosu |
| `GET`  | `/api/leagues/:id/matches?week=N` | Maçlar (opsiyonel hafta filtresi) |
| `POST` | `/api/leagues/:id/play-next` | Sonraki haftayı simüle et |
| `POST` | `/api/leagues/:id/play-all` | Kalan tüm haftaları simüle et, haftalara göre grupla |
| `GET`  | `/api/leagues/:id/predictions` | Monte Carlo şampiyonluk yüzdeleri |
| `POST` | `/api/leagues/:id/reset` | Ligi sıfırla |
| `PUT`  | `/api/matches/:id` | Maç skorunu düzenle |

### Örnek Akış

```bash
# 1) Takımları gör
curl -s http://localhost:8080/api/teams | jq

# 2) Lig oluştur (Big Six default'u)
curl -s -X POST http://localhost:8080/api/leagues \
     -H 'Content-Type: application/json' \
     -d '{"name":"Insider PL 2026"}' | jq

# 3) Bir hafta oyna (4 kez tekrar etmek 4. haftaya ulaştırır)
curl -s -X POST http://localhost:8080/api/leagues/1/play-next | jq

# 4) 4. haftadan sonra şampiyonluk tahmini
curl -s http://localhost:8080/api/leagues/1/predictions | jq

# 5) Kalan tüm haftaları otomatik oyna
curl -s -X POST http://localhost:8080/api/leagues/1/play-all | jq

# 6) Bir maç sonucunu düzenle
curl -s -X PUT http://localhost:8080/api/matches/12 \
     -H 'Content-Type: application/json' \
     -d '{"homeGoals": 5, "awayGoals": 0}' | jq

# 7) Tabloyu tekrar oku — edit yansır
curl -s http://localhost:8080/api/leagues/1/standings | jq
```

### Custom Lig (farklı takımlarla)

```bash
curl -X POST http://localhost:8080/api/leagues \
     -H 'Content-Type: application/json' \
     -d '{"name":"Top 4 Only","teamIds":[1,2,3,4]}'
```

## Postman Collection

`docs/postman_collection.json` — Postman'e import edip `{{baseUrl}}` değişkenini `http://localhost:8080` yap.

## Simülasyon Algoritması

Her takımın `strength` (1-100) değeri vardır. Bir maç için beklenen gol (XG):

```
homeXG = baseGoals × (homeStrength / awayStrength) × homeAdvantage
awayXG = baseGoals × (awayStrength / homeStrength)
```

Sabitler: `baseGoals = 1.4`, `homeAdvantage = 1.15`. Her iki taraf için skor, **Knuth's Poisson sampler** ile XG etrafında çekilir; bu hem rastgelelik hem de güç dağılımıyla tutarlı sonuçlar verir.

## Monte Carlo Predictor

`/predictions` endpoint'i:

1. Mevcut oynanmış maçları olduğu gibi kabul eder.
2. 10.000 kez:
   - Oynanmamış tüm maçları simüle eder
   - Final tabloyu Premier League kurallarıyla sıralar
   - 1. sıradaki takım için sayaç artırır
3. Yüzde = `count / 10000 × 100`.

PDF "4. haftadan sonra göster" diyor — backend her aşamada hesaplar; UI çağrısı kısıtlanabilir.

## SQL Şeması

`internal/db/migrations/001_init.up.sql` dosyasında üç tablo:

- `teams (id, name UNIQUE, strength CHECK 1-100)`
- `leagues (id, name, current_week, total_weeks, status CHECK)`
- `matches (id, league_id FK, week, home_team_id FK, away_team_id FK, home_goals, away_goals, played, UNIQUE(league_id, week, home_team_id, away_team_id))`

Faydalı sorgular `docs/QUERIES.md` içinde.

## Testler

```bash
go test ./...
```

`internal/service` paketinde fixture generator ve standings calculator için unit testler var.

## Limitler / Notlar

- Çift sayıda takım gerekir (round-robin için BYE eklemiyoruz).
- "Big Six" güçleri tahmini son sezonların form'unu yansıtır; DB üzerinden değiştirilebilir.
- Predictor her çağrıda 10k iter koşar; küçük takım sayısıyla saniyenin altında çalışır.

## Lisans

Eğitim/portföy amaçlı.
