# Vehicle Assist

แอปช่วยเหลือซ่อมรถยนต์และจักรยานยนต์: ค้นหาอู่, วิเคราะห์อาการเสีย, ประเมินราคา, เรียกรถสไลด์ และหน้าจอสำหรับอู่รับงาน

- Backend: Go (net/http) + MongoDB Atlas
- Frontend: Flutter (รองรับ web และ Android)
- เอกสารประกอบ: [`API_CONTRACT.md`](API_CONTRACT.md), [`PROJECT_BLUEPRINT.md`](PROJECT_BLUEPRINT.md), [`AGENTS.md`](AGENTS.md), [`log.md`](log.md)

## โครงสร้างโปรเจกต์

```text
backend/    API (Go)
  cmd/api       entrypoint ของ API
  cmd/seed      สร้างข้อมูลตัวอย่าง
  src/config    โหลด .env + .env.local และตรวจค่า
  src/domain    entity, repository interface, error
  src/usecases  กฎธุรกิจ
  src/interface HTTP handler/DTO + repository ที่ต่อ MongoDB
  src/infrastructure  MongoDB, security, router, middleware
frontend/   แอป Flutter
  lib/core          config, http client, storage
  lib/features      auth, home, diagnose, estimate, shop, request
  lib/shared        formatter และ widget ที่ใช้ร่วมกัน
  assets/fonts      ฟอนต์ IBM Plex Sans Thai และ IBM Plex Mono (ฝังในแอป)
```

## สิ่งที่ต้องมี

1. Go (เวอร์ชันตาม `backend/go.mod`)
2. Flutter 3.x (เวอร์ชัน Dart ตาม `frontend/pubspec.yaml`)
3. บัญชี MongoDB Atlas (ฟรี M0 ก็พอ)

## 1. ตั้งค่า Backend

### สร้าง MongoDB Atlas

1. สมัครที่ https://www.mongodb.com/cloud/atlas/register
2. สร้างคลัสเตอร์ฟรี M0
3. Database Access → สร้างผู้ใช้ฐานข้อมูล
4. Network Access → เพิ่ม IP ของเครื่อง (หรือ `0.0.0.0/0` สำหรับทดสอบ)
5. Connect → Drivers → คัดลอก connection string

### ตั้งค่า env

Backend อ่านค่าจาก `backend/.env` ก่อน แล้วทับด้วย `backend/.env.local`
ตัวแปรของ OS จะชนะไฟล์เสมอ

```bash
cd backend
cp .env.example .env
cp .env.example .env.local   # ใส่ค่าจริงในไฟล์นี้
```

ไฟล์ `.env.local` ถูก gitignore ไว้แล้ว ไม่ถูก push ขึ้น GitHub

ตัวแปรที่ต้องตั้ง:

| ตัวแปร | จำเป็น | ค่าเริ่มต้น | หมายเหตุ |
| --- | --- | --- | --- |
| `MONGODB_URI` | ใช่ | — | connection string ของ Atlas ถ้าว่าง API จะไม่ยอม start |
| `JWT_SECRET` | ใช่ | — | ต้องยาวอย่างน้อย 32 ตัวอักษร |
| `MONGODB_DB` | ไม่ | `vehicle_assist` | ชื่อฐานข้อมูล |
| `APP_HOST` | ไม่ | `127.0.0.1` | ใช้ `0.0.0.0` เมื่อรันใน Docker หรือเซิร์ฟเวอร์ |
| `APP_PORT` | ไม่ | `8080` | พอร์ตของ API |
| `APP_ENV` | ไม่ | `development` | `development` หรือ `production` |
| `API_PREFIX` | ไม่ | `/api/v1` | |
| `JWT_ISSUER` | ไม่ | `vehicle-assist` | |
| `JWT_TTL_HOURS` | ไม่ | `24` | อายุ token |
| `CORS_ORIGINS` | ใช่ | — | ต้องมีอย่างน้อย 1 ค่า เช่น `http://localhost:8091` ถ้าว่าง API จะไม่ยอม start |
| `DEFAULT_PAGE_SIZE` | ไม่ | `20` | |
| `MAX_PAGE_SIZE` | ไม่ | `100` | |
| `BCRYPT_COST` | ไม่ | `12` | |
| `UPLOAD_DIR` | ไม่ | `./uploads` | ที่เก็บรูปคำขอ ต้องเป็นโวลุ่มเมื่อ deploy |

สร้าง `JWT_SECRET` แบบสุ่มได้ด้วย:

```bash
openssl rand -hex 32
```

### รัน

```bash
cd backend
go mod download
go run ./cmd/seed   # สร้างข้อมูลตัวอย่าง รันซ้ำได้ ไม่สร้างซ้ำ
go run ./cmd/api    # เปิด API ที่ http://127.0.0.1:8080
```

ตรวจสอบว่า API ต่อ MongoDB ได้:

```bash
curl http://127.0.0.1:8080/api/v1/health
```

## 2. ตั้งค่า Frontend

```bash
cd frontend
flutter pub get
flutter run -d chrome
```

ค่าเริ่มต้น แอปจะเรียก API ที่ `http://127.0.0.1:8080/api/v1`
เปลี่ยนที่อยู่ได้ด้วย `--dart-define`:

```bash
# Chrome บนเครื่องเดียวกับ API
flutter run -d chrome --dart-define=API_BASE_URL=http://127.0.0.1:8080/api/v1

# Android emulator (127.0.0.1 ของ emulator คือตัว emulator เอง)
flutter run --dart-define=API_BASE_URL=http://10.0.2.2:8080/api/v1
```

ถ้าใช้พอร์ตอื่นหรือ host อื่น อย่าลืมใส่ origin นั้นใน `CORS_ORIGINS` ของ backend ด้วย

### Build สำหรับ web

```bash
cd frontend
flutter build web --release --dart-define=API_BASE_URL=http://127.0.0.1:8080/api/v1
```

ไฟล์ที่ได้จะอยู่ที่ `frontend/build/web` เสิร์ฟด้วย static server ได้เลย

## 3. บัญชีตัวอย่าง (จาก seed)

| บทบาท | อีเมล | รหัสผ่าน |
| --- | --- | --- |
| Admin | admin@vehicleassist.local | Admin@1234 |
| เจ้าของอู่ | somchai.shop@vehicleassist.local | Shop@1234 |
| ลูกค้า | customer@vehicleassist.local | Customer@1234 |

seed ยังสร้างอู่ 13 แห่ง, อาการ 18 อย่าง, บริการ 19 อย่าง และสาเหตุ 19 อย่าง

## เทสต์และ CI

- Backend unit + repository tests: `cd backend && go test ./...` (repository tests ใช้ MongoDB จริงผ่าน `TEST_MONGODB_URI`)
- Frontend: `cd frontend && flutter test`
- **API tests** (ทดสอบผ่าน HTTP จริง ดูข้อ "ทดสอบ API" ด้านล่าง)
- CI: `.github/workflows/ci.yml` รัน 4 งานทุก push / pull request
  - `backend` — gofmt, go vet, go test (มี MongoDB 7 เป็น service)
  - `api` — seed ฐานข้อมูล, เปิด API, รัน `backend/tests/api/run.mjs`
  - `frontend` — analyze, test, build web
  - `docker` — build อิมเมจ API และตรวจ `docker-compose.yml`

## ทดสอบ API

สคริปต์อยู่ใน `backend/tests/api/` (ใช้ Node 20 ขึ้นไป ไม่ต้องติดตั้ง dependency)

```bash
# 1. เปิด MongoDB และ seed ฐานข้อมูลทดสอบ
cd backend
export MONGODB_URI=mongodb://127.0.0.1:27017 MONGODB_DB=vehicleassist_ci \
       JWT_SECRET=local-dev-secret-at-least-32-characters-long!! \
       CORS_ORIGINS=http://127.0.0.1:8091 BCRYPT_COST=4 APP_PORT=8081 UPLOAD_DIR=/tmp/api-uploads
go run ./cmd/seed

# 2. เปิด API (อีกหน้าต่าง)
go run ./cmd/api

# 3. รันชุดทดสอบ (อีกหน้าต่าง)
cd ..
API_BASE_URL=http://127.0.0.1:8081/api/v1 node backend/tests/api/run.mjs
```

ชุดที่มี: `01-quotes` (ใบเสนอราคา + อัปโหลดรูป), `02-reviews` (รีวิว + คะแนนร้าน), `03-history` (ประวัติ + แจ้งเตือน), `04-request-form` (ฟอร์มส่งรถ + รหัสบริการ)

## Deploy

ขั้นตอน deploy จริง (MongoDB Atlas, Render Blueprint [`render.yaml`](render.yaml), Oracle/VPS, ตัวแปรที่ต้องตั้ง, ตรวจหลังขึ้น) อยู่ใน [`docs/DEPLOY.md`](docs/DEPLOY.md)

ขึ้นระบบบนเซิร์ฟเวอร์เดียวด้วย `docker-compose.yml` (ฐานข้อมูลอยู่บน Atlas):

```bash
cp deploy.env.example .env   # ใส่ MONGODB_URI, JWT_SECRET, CORS_ORIGINS, API_BASE_URL
docker compose up -d --build
docker compose exec api /app/seed   # ครั้งแรกเท่านั้น
# เว็บ http://localhost:8088 · API http://localhost:8080/api/v1/health
```

## ภาพรวม API

ทุก endpoint อยู่ใต้ `/api/v1` และตอบกลับเป็น JSON แบบ camelCase

| กลุ่ม | Path หลัก |
| --- | --- |
| สุขภาพระบบ | `GET /health` |
| สมัคร/เข้าสู่ระบบ | `POST /auth/register`, `POST /auth/login`, `GET /auth/me` |
| รถของผู้ใช้ | `GET/POST /vehicles`, `GET/PUT/DELETE /vehicles/{id}` |
| อู่ซ่อม | `GET /shops` (ค้นหา/กรอง/แบ่งหน้า), `GET /shops/{id}`, `POST /shops`, `PUT/DELETE /shops/{id}` |
| วิเคราะห์อาการ | `GET /symptoms`, `POST /troubleshoot` |
| ประเมินราคา | `GET /services`, `POST /price-estimate` |
| เรียกรถสไลด์ | `POST /service-requests`, `GET /service-requests/mine`, `GET /service-requests/available`, `GET /service-requests/{id}`, `POST /service-requests/{id}/accept`, `PUT /service-requests/{id}/status`, `POST /service-requests/{id}/cancel`, `GET /service-requests/events` (WebSocket) |
| ใบเสนอราคา | `/service-requests/{id}/quotes`, `.../quotes/{quoteId}/approve`, `.../reject` |
| รีวิวและประวัติ | `POST/GET /service-requests/{id}/review`, `GET /shops/{id}/reviews`, `GET /repair-history`, `GET /maintenance-reminders` |
| ข้อมูลความรู้ (admin) | `/admin/symptoms`, `/admin/causes`, `/admin/services` |

รายละเอียด request/response ทั้งหมดอยู่ใน [`API_CONTRACT.md`](API_CONTRACT.md)

## รูปแบบ error

Error ใช้ RFC 7807 (`application/problem+json; charset=utf-8`) พร้อม `correlationId`
validation ที่ไม่ผ่านจะได้ 422 และมี `errors` แยกตามฟิลด์
ทุก response มี header `X-Correlation-ID` กลับมาเพื่อใช้ตาม log

## หมายเหตุ

- หน้าเรียลไทม์ใช้ WebSocket (`/service-requests/events`) และกดรีเฟรชเองได้
- รายการคำขอของลูกค้าเรียก `GET /service-requests/mine` และรายการงานของอู่เรียก `GET /service-requests/shop-jobs` จาก API จริงทุกครั้งที่โหลดหน้า
