# Deployment — Render.com

Bu repo [`render.yaml`](render.yaml) Blueprint'i ile hazır. Render aynı dosyayı okur, Web Service (Docker) + Managed PostgreSQL'i birlikte ayağa kaldırır.

## 1. GitHub'a Push Et

Bu repo zaten `git init` ile başlatılmış. Yeni bir GitHub reposuna push et:

1. <https://github.com/new> → repo adı: `insider-league` (private/public fark etmez).
   - "Initialize this repository with..." işaretleme — boş bırak.
2. Lokalden push et:

   ```bash
   cd C:\Users\UMUT\Desktop\insider
   git branch -M main
   git remote add origin https://github.com/<KULLANICI_ADIN>/insider-league.git
   git push -u origin main
   ```

   Authentication: GitHub kullanıcı adın + Personal Access Token (Settings → Developer settings → Tokens → Generate new token (classic), scope: `repo`).

## 2. Render'da Blueprint Oluştur

1. <https://dashboard.render.com> → giriş yap (GitHub ile auth en pratik).
2. Sağ üstte **New +** → **Blueprint**.
3. **Connect a repository** → `insider-league` reposunu seç.
4. Render `render.yaml`'ı algılar; iki kaynağı listeler:
   - `insider-league-api` (Web Service, Docker, Free plan)
   - `insider-db` (PostgreSQL, Free plan)
5. **Apply** / **Create New Resources** ile onayla.

Build ilk seferinde ~3-5 dakika sürer (Docker image build + PostgreSQL provision).

## 3. Deploy Sonrası

- Web Service detayında **URL** görünür: `https://insider-league-api-xxxx.onrender.com`
- API startup'ta migration'ı otomatik çalıştırır → `teams` tablosu Big Six ile seed'lenmiş gelir.
- Test:
  ```bash
  curl https://insider-league-api-xxxx.onrender.com/health
  curl https://insider-league-api-xxxx.onrender.com/api/teams
  ```

Postman collection'ında `{{baseUrl}}` değişkenini Render URL'i ile değiştirip tüm akışı oraya karşı koşabilirsin.

## Render Free Tier Notları

- **Web Service**: 15 dk idle sonrası uyur. İlk istek 20-60 sn alabilir (cold start).
- **PostgreSQL Free**: 90 günden sonra silinir; production değil — case demo için yeterli.
- Limit yetmezse Starter ($7/ay) tier'a yükseltilebilir.

## Alternatif: Render CLI ile Manuel

GitHub kullanmadan da deploy edilebilir, ama Blueprint formu GitHub repo'su istiyor. CLI yolu için [Render docs](https://render.com/docs/cli) bak; pratikte UI çok daha hızlı.

## Sorun Giderme

- **Build başarısız "go: requires go >= 1.25"** → Dockerfile zaten `golang:1.25-alpine` ve `GOTOOLCHAIN=auto` set. Render Docker build'i bunu okur.
- **DB bağlantı hatası** → Render `DATABASE_URL`'i otomatik enjekte eder; manuel override gerekmez. Eğer hata gelirse Service → Environment sekmesinden var olduğunu doğrula.
- **Migration çalışmadı** → API loglarına bak (`Logs` sekmesi). `run migrations: ...` mesajı varsa hatayı detaylar.
