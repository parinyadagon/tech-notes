# CI/CD Backend: GitHub Actions + GHCR + VPS

เอกสารนี้สรุปวิธี deploy backend โดยให้ GitHub Actions build Docker image แล้ว push ไป GitHub Container Registry (GHCR) จากนั้น VPS pull image มารันด้วย Docker Compose โดยไม่ต้อง clone source code บน VPS

## Flow

```text
push main
  -> GitHub Actions test/vet
  -> build Docker image
  -> push image to GHCR
  -> SSH to VPS
  -> docker compose pull
  -> docker compose up -d
  -> health check
```

## GitHub Secrets

ไปที่ GitHub repo:

```text
Settings -> Secrets and variables -> Actions -> New repository secret
```

ต้องมี:

```text
VPS_HOST
VPS_USER
VPS_SSH_KEY
BACKEND_DEPLOY_PATH
```

ตัวอย่าง:

```text
VPS_HOST=123.123.123.123
VPS_USER=ubuntu
BACKEND_DEPLOY_PATH=/home/ubuntu/tech-notes
```

ถ้า GHCR package เป็น private ให้เพิ่ม:

```text
GHCR_USERNAME=parinyadagon
GHCR_TOKEN=<GitHub Personal Access Token classic with read:packages>
```

ถ้าตั้ง GHCR package เป็น public ไม่ต้องใส่ `GHCR_USERNAME` และ `GHCR_TOKEN`

## สร้าง VPS_SSH_KEY

สร้าง SSH key บนเครื่อง local:

```powershell
ssh-keygen -t ed25519 -C "github-actions-tech-notes" -f "$env:USERPROFILE\.ssh\github-actions-tech-notes-nopass"
```

ตอนถาม passphrase ให้กด Enter ว่าง ๆ สองครั้ง เพื่อให้ GitHub Actions ใช้ได้โดยไม่ต้องใส่รหัส

ไฟล์ที่ได้:

```text
C:\Users\Parinya\.ssh\github-actions-tech-notes-nopass
C:\Users\Parinya\.ssh\github-actions-tech-notes-nopass.pub
```

เอา public key ไปใส่ VPS:

```powershell
Get-Content "$env:USERPROFILE\.ssh\github-actions-tech-notes-nopass.pub"
```

SSH เข้า VPS แล้วเพิ่ม public key ใน user เดียวกับ `VPS_USER`:

```bash
mkdir -p ~/.ssh
nano ~/.ssh/authorized_keys
chmod 700 ~/.ssh
chmod 600 ~/.ssh/authorized_keys
```

ทดสอบจากเครื่อง local:

```powershell
ssh -i "$env:USERPROFILE\.ssh\github-actions-tech-notes-nopass" ubuntu@123.123.123.123
```

ถ้าเข้าได้โดยไม่ถาม password/passphrase ให้เอา private key ไปใส่ GitHub Secret `VPS_SSH_KEY`:

```powershell
Get-Content "$env:USERPROFILE\.ssh\github-actions-tech-notes-nopass" -Raw
```

copy ตั้งแต่ `-----BEGIN OPENSSH PRIVATE KEY-----` ถึง `-----END OPENSSH PRIVATE KEY-----`

## GHCR_TOKEN คืออะไร

`GHCR_TOKEN` คือ GitHub Personal Access Token ที่ให้ VPS ใช้ `docker login ghcr.io` เพื่อ pull private image

สร้างได้ที่:

```text
GitHub -> Settings -> Developer settings -> Personal access tokens -> Tokens (classic)
```

เลือก scope:

```text
read:packages
```

ใช้เฉพาะตอน package เป็น private เท่านั้น

## เตรียม VPS Deploy Path

ถ้าต้องการให้อยู่ใน home:

```bash
mkdir -p ~/tech-notes/deploy
cd ~/tech-notes
pwd
```

เอาค่าจาก `pwd` ไปใส่ secret `BACKEND_DEPLOY_PATH`

ตัวอย่าง:

```text
BACKEND_DEPLOY_PATH=/home/ubuntu/tech-notes
```

บน VPS ต้องมีไฟล์:

```text
/home/ubuntu/tech-notes/deploy/docker-compose.backend.yml
/home/ubuntu/tech-notes/deploy/.env
```

ไม่ต้องมี source code ทั้ง repo

ถ้า Postgres ใช้ compose แยกใน repo นี้ ให้สร้าง shared network ครั้งเดียว:

```bash
docker network create tech-notes-net
```

แล้วใช้ค่า backend DB แบบนี้:

```env
DB_HOST=postgres
DB_PORT=5432
DB_SSLMODE=disable
```

## deploy/.env บน VPS

ตัวอย่าง:

```env
BACKEND_BIND=127.0.0.1:8080
BACKEND_IMAGE=ghcr.io/parinyadagon/tech-notes-backend:latest

CORS_ORIGIN=https://tech-notes.parinx.dev

DB_NAME=tech_notes
DB_USER=blog_user
DB_PASSWORD=replace-with-strong-db-password
DB_HOST=postgres
DB_PORT=5432
DB_SSLMODE=disable

ARTICLE_VIEW_SALT=replace-with-long-random-secret

ARTICLE_GENERATOR_ENABLED=false
NATS_URL=nats://replace-with-nats-host:4222
NATS_STREAM=ARTICLE
NATS_USER=blogx
NATS_PASSWORD=replace-with-strong-nats-password
```

GitHub Actions จะอัปเดต `BACKEND_IMAGE` เป็น tag ของ commit ล่าสุดให้เองตอน deploy

## ทดสอบบน VPS

หลัง workflow deploy สำเร็จ:

```bash
docker ps
curl http://127.0.0.1:8080/api/health
```

ถ้ามี reverse proxy แล้วให้เช็ก public domain:

```bash
curl https://api.tech-notes.parinx.dev/api/health
```

## Frontend CI

`frontend-ci.yml` มีไว้เช็กฝั่ง Next.js ก่อน merge/deploy:

```bash
npm ci
npm run lint
npm run test:run
npm run build
```

ถ้าใช้ Vercel อยู่แล้ว Vercel จะ build frontend อีกชั้นหนึ่ง แต่ frontend CI ช่วยจับ error ก่อน merge เข้า `main`

## หมายเหตุ

- อย่า commit `.env` จริงขึ้น GitHub
- ถ้าใช้ GHCR private ต้องตั้ง `GHCR_USERNAME` และ `GHCR_TOKEN`
- ถ้าใช้ GHCR public ไม่ต้องใช้ token บน VPS
- Migration ของ backend รันเองตอน container start เพราะแอปเรียก `RunMigrations(...)`
