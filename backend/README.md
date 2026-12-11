# Vehicle Assist — Backend (Go + MongoDB)

API สำหรับแอปค้นหาและให้บริการช่วยเหลือด้านการซ่อมบำรุงรถยนต์และรถจักรยานยนต์

เฟส 1 (ตอนนี้): โครงระบบ, สมัคร/เข้าสู่ระบบ, สิทธิ์ 3 บทบาท, จัดการรถ, จัดการอู่ซ่อม, seed data

## ต้องมีก่อนรัน

1. Go 1.21 ขึ้นไป — ตรวจด้วย `go version` ถ้ายังไม่มี ดาวน์โหลดที่ https://go.dev/dl/
2. MongoDB Atlas ฟรี:
   - สมัคร https://www.mongodb.com/cloud/atlas/register
   - สร้างฟรีคลัสเตอร์ (M0) → Database Access: สร้างผู้ใช้ → Network Access: เพิ่ม IP ของเครื่อง
   - Connect → Drivers → คัดลอก connection string
   - วางใน `backend/.env.local` ที่ตัวแปร `MONGODB_URI`

## รัน

```bash
cd backend
go mod download
go run ./cmd/seed   # สร้างบัญชีตัวอย่างและอู่ตัวอย่าง (รันซ้ำได้ ไม่สร้างซ้ำ)
go run ./cmd/api    # เปิด API ที่ http://127.0.0.1:8080
```

ถ้า `go` ยังไม่ถูกเรียกได้ ให้เพิ่มโฟลเดอร์ `bin` ของ Go ลง PATH ก่อน
เช่น Windows (Git Bash): `export PATH="$HOME/sdk/go/bin:$PATH"`
หรือ macOS/Linux: `export PATH="/usr/local/go/bin:$PATH"`

ตรวจสอบ: `GET http://127.0.0.1:8080/api/v1/health`

## บัญชีตัวอย่าง (จาก seed)

| บทบาท | อีเมล | รหัสผ่าน |
| --- | --- | --- |
| Admin | admin@vehicleassist.local | Admin@1234 |
| Shop owner | somchai.shop@vehicleassist.local | Shop@1234 |
| Customer | customer@vehicleassist.local | Customer@1234 |

## Endpoints

| Method | Path | สิทธิ์ | หมายเหตุ |
| --- | --- | --- | --- |
| GET | `/api/v1/health` | public | ตรวจ API + MongoDB |
| POST | `/api/v1/auth/register` | public | role: `customer` หรือ `shopOwner` |
| POST | `/api/v1/auth/login` | public | คืน `accessToken` |
| GET | `/api/v1/auth/me` | login | ข้อมูลบัญชีปัจจุบัน |
| GET | `/api/v1/vehicles` | login | รถของผู้ใช้ (pagination) |
| POST | `/api/v1/vehicles` | login | เพิ่มรถ |
| GET/PUT/DELETE | `/api/v1/vehicles/{id}` | login (เจ้าของ/admin) | ดู/แก้/ลบรถ |
| GET | `/api/v1/shops` | public | ค้นร้าน: `q`, `province`, `isOpen`, `queueStatus`, `page`, `pageSize` |
| GET | `/api/v1/shops/{id}` | public | ข้อมูลร้าน |
| POST | `/api/v1/shops` | shopOwner, admin | สร้างร้าน |
| PUT | `/api/v1/shops/{id}` | เจ้าของร้าน, admin | แก้ข้อมูลร้าน, สถานะเปิด/ปิด, คิว |

## รูปแบบข้อมูล

- ฟิลด์ JSON เป็น `camelCase`
- รายการมี pagination: `{ "items": [], "totalCount": 0, "page": 1, "pageSize": 20 }`
- Error เป็น RFC 7807 พร้อม `correlationId` และ `errors` รายฟิลด์ (422 เมื่อ validation ไม่ผ่าน)
- ทุก request ส่งกลับ `X-Correlation-ID`

## โครงสร้าง

```text
cmd/api          entrypoint ของ API
cmd/seed         สร้างข้อมูลตัวอย่าง
src/config       โหลด .env + .env.local และตรวจค่า (fail fast)
src/domain       entity, role, repository interface, error
src/usecases     กฎธุรกิจ (auth, vehicle, shop)
src/interface    HTTP handler/DTO และ repository ที่ต่อ MongoDB
src/infrastructure  MongoDB, security (JWT, bcrypt), router, middleware
```
