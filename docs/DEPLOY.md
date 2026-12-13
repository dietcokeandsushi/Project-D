# Deploy — เอาแอปขึ้นใช้งานจริง

แอปมี 3 ส่วนที่ต้องออนไลน์:

| ส่วน | ทำอะไร | ที่เก็บข้อมูล |
| --- | --- | --- |
| MongoDB Atlas | ฐานข้อมูล | คลาวด์ของ MongoDB (ฟรี M0) |
| API (Go) | ให้บริการ `/api/v1` | คอนเทนเนอร์จาก `backend/Dockerfile` |
| เว็บ (Flutter web) | หน้าแอป | ไฟล์ static หรือคอนเทนเนอร์จาก `frontend/Dockerfile` |

ไฟล์ในเรโปที่ใช้ตอน deploy: `backend/Dockerfile`, `frontend/Dockerfile`, `frontend/nginx.conf`, `docker-compose.yml`

## 1. ฐานข้อมูล MongoDB Atlas

1. สมัครที่ https://www.mongodb.com/cloud/atlas/register แล้วสร้างคลัสเตอร์ฟรี M0
2. Database Access → สร้างผู้ใช้ฐานข้อมูล (จดชื่อกับรหัสผ่าน)
3. Network Access → เพิ่ม IP ของเซิร์ฟเวอร์ที่รัน API (หรือ `0.0.0.0/0` สำหรับเดโม)
4. Connect → Drivers → คัดลอก connection string มาใส่ใน `MONGODB_URI`

## 2. ตัวแปรสภาพแวดล้อมของ API

ตั้งค่าต่อไปนี้ที่หน้า Environment ของผู้ให้บริการ (ห้ามคอมมิตค่าจริงลงเรโป)

| ตัวแปร | ตัวอย่าง | หมายเหตุ |
| --- | --- | --- |
| `MONGODB_URI` | `mongodb+srv://user:pass@cluster0.../` | จาก Atlas |
| `MONGODB_DB` | `vehicle_assist` | ชื่อฐานข้อมูล |
| `JWT_SECRET` | สุ่มอย่างน้อย 32 ตัวอักษร | ใช้ `openssl rand -hex 32` |
| `CORS_ORIGINS` | `https://your-web.onrender.com` | โดเมนของเว็บ (คั่นด้วย `,` ถ้ามีหลายโดเมน) |
| `APP_HOST` | `0.0.0.0` | Dockerfile ตั้งไว้ให้แล้ว |
| `APP_PORT` | `8080` | ผู้ให้บริการส่วนใหญ่กำหนดให้เอง |
| `BCRYPT_COST` | `12` | ลดเหลือ 10 ได้ถ้าเครื่องช้า |
| `UPLOAD_DIR` | `/app/uploads` | ต้องเป็นโวลุ่ม ไม่ใช่ดิสก์ชั่วคราว |

## 3. ทางเลือกที่แนะนำ: Render (ฟรีสำหรับเดโม)

**API**

1. New → Web Service → เลือกเรโป GitHub นี้
2. Language: Docker → Dockerfile path: `backend/Dockerfile`
3. ใส่ Environment ตามตารางข้อ 2 และเพิ่ม `CORS_ORIGINS` เป็นโดเมนเว็บที่จะได้ในข้อถัดไป
4. Add Disk → mount path `/app/uploads` (ขนาด 1 GB พอสำหรับเดโม) เพื่อให้รูปคำขอไม่หายเมื่อรีสตาร์ต
5. Deploy แล้วรอจนได้ URL เช่น `https://vehicle-assist-api.onrender.com`

**เว็บ**

1. New → Static Site → เลือกเรโปเดียวกัน
2. Build command:
   ```
   cd frontend && flutter build web --release --dart-define=API_BASE_URL=https://vehicle-assist-api.onrender.com/api/v1
   ```
   (ถ้า Render ไม่มี Flutter ให้ใช้ Docker แทน โดยตั้ง Dockerfile path เป็น `frontend/Dockerfile` และ Build arg `API_BASE_URL` ค่าเดียวกัน)
3. Publish directory: `frontend/build/web`
4. เปิดเว็บแล้วตรวจว่าเข้าสู่ระบบได้

**ครั้งแรกหลัง deploy** ให้รัน seed หนึ่งครั้งเพื่อสร้างบัญชีตัวอย่างกับข้อมูลอู่:

```bash
# บนเครื่องตัวเอง ชี้ไปที่ฐานข้อมูลจริง
cd backend
MONGODB_URI="mongodb+srv://..." MONGODB_DB=vehicle_assist go run ./cmd/seed
```

หรือใช้ Shell ของ Render: `./seed` (อยู่ในอิมเมจ API แล้ว)

## 4. ทางเลือกอื่น

**Railway / Fly.io**: สร้าง service จาก Dockerfile `backend/Dockerfile` และเพิ่ม Environment ตามตาราง แล้ว mount volume ที่ `/app/uploads`
Fly.io ต้องตั้ง `fly.toml` เพิ่ม `internal_port = 8080` และเปิด `force_https`

**VPS (DigitalOcean, Hetzner)**: ใช้ `docker-compose.yml` ที่เตรียมไว้

```bash
cp backend/.env.example .env   # แก้ MONGODB_URI, JWT_SECRET, CORS_ORIGINS, API_BASE_URL
# ใน .env ให้ตั้ง API_BASE_URL เป็นโดเมนจริงของ API เช่น https://api.example.com/api/v1
docker compose up -d --build
docker compose exec api /app/seed
```

แล้ววาง nginx หรือ Caddy หน้าเว็บ พอร์ต 8088 เพื่อทำ HTTPS

## 5. ตรวจหลัง deploy

1. `GET https://<api>/api/v1/health` คืน `200` และ `database: ok`
2. เปิดเว็บ → เข้าสู่ระบบด้วย `customer@vehicleassist.local / Customer@1234`
3. สร้างคำขอ + อัปโหลดรูป แล้วเปิดรูปอีกครั้ง (ตรวจว่าโวลุ่ม `/app/uploads` ทำงาน)
4. เปิดสองหน้าต่าง (ลูกค้า + เจ้าของอู่) เพื่อตรวจว่า WebSocket อัปเดตสถานะได้ (ต้องเป็น `wss://` เมื่อเว็บเป็น HTTPS)
5. เปลี่ยนรหัสผ่านตัวอย่างทันทีถ้าเว็บเป็นสาธารณะ หรือลบข้อมูลตัวอย่างออก

## 6. ทดสอบ Docker ในเครื่องก่อน

```bash
docker compose up --build
# เว็บ: http://localhost:8088
# API: http://localhost:8080/api/v1/health
docker compose exec api /app/seed
```

## หมายเหตุ

- รูปคำขอเก็บบนดิสก์ (`UPLOAD_DIR`) ไม่ได้อยู่ในฐานข้อมูล ถ้าเปลี่ยนผู้ให้บริการต้องย้ายโฟลเดอร์ด้วย
- `CORS_ORIGINS` ต้องตรงกับโดเมนเว็บจริง รวม `https://` และไม่มี `/` ปิดท้าย ไม่งั้นเบราว์เซอร์จะบล็อก
- WebSocket ใช้โดเมนเดียวกับ API ฝั่งแอปจะแปลง `https` → `wss` ให้เอง
