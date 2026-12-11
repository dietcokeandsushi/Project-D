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
  assets/fonts      ฟอนต์ Sarabun (ฝังในแอป)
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
| `APP_PORT` | ไม่ | `8080` | พอร์ตของ API |
| `APP_ENV` | ไม่ | `development` | `development` หรือ `production` |
| `API_PREFIX` | ไม่ | `/api/v1` | |
| `JWT_ISSUER` | ไม่ | `vehicle-assist` | |
| `JWT_TTL_HOURS` | ไม่ | `24` | อายุ token |
| `CORS_ORIGINS` | ใช่ | — | ต้องมีอย่างน้อย 1 ค่า เช่น `http://localhost:8091` ถ้าว่าง API จะไม่ยอม start |
| `DEFAULT_PAGE_SIZE` | ไม่ | `20` | |
| `MAX_PAGE_SIZE` | ไม่ | `100` | |
| `BCRYPT_COST` | ไม่ | `12` | |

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

- Backend: รัน `go test ./...` ในโฟลเดอร์ `backend` (เทสต์ฝั่ง repository ใช้ MongoDB จริงผ่าน `TEST_MONGODB_URI` ถ้าไม่มีจะข้าม)
- Frontend: รัน `flutter test` ในโฟลเดอร์ `frontend`
- `README`/CI: `.github/workflows/ci.yml` รันเทสต์ทั้งสองฝั่งทุก push / pull request (มี MongoDB 7 เป็น service ให้เทสต์ backend)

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
| เรียกรถสไลด์ | `POST /service-requests`, `GET /service-requests/mine`, `GET /service-requests/available`, `GET /service-requests/{id}`, `POST /service-requests/{id}/accept`, `PATCH /service-requests/{id}/status`, `POST /service-requests/{id}/cancel` |
| ข้อมูลความรู้ (admin) | `/admin/symptoms`, `/admin/causes`, `/admin/services` |

รายละเอียด request/response ทั้งหมดอยู่ใน [`API_CONTRACT.md`](API_CONTRACT.md)

## รูปแบบ error

Error ใช้ RFC 7807 (`application/problem+json; charset=utf-8`) พร้อม `correlationId`
validation ที่ไม่ผ่านจะได้ 422 และมี `errors` แยกตามฟิลด์
ทุก response มี header `X-Correlation-ID` กลับมาเพื่อใช้ตาม log

## หมายเหตุ

- หน้าเรียลไทม์ยังไม่ใช้ WebSocket ต้องกดรีเฟรชเองเพื่อดูสถานะล่าสุด
- รายการคำขอของลูกค้าเรียก `GET /service-requests/mine` และรายการงานของอู่เรียก `GET /service-requests/shop-jobs` จาก API จริงทุกครั้งที่โหลดหน้า
