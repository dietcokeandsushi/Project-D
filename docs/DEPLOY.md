# Deploy — เอาแอปขึ้นใช้งานจริง

แอปมี 3 ส่วนที่ต้องออนไลน์:

| ส่วน | ทำอะไร | ที่เก็บข้อมูล |
| --- | --- | --- |
| MongoDB Atlas | ฐานข้อมูล | คลาวด์ของ MongoDB (ฟรี M0) |
| API (Go) | ให้บริการ `/api/v1` | คอนเทนเนอร์จาก `backend/Dockerfile` |
| เว็บ (Flutter web) | หน้าแอป | ไฟล์ static หรือคอนเทนเนอร์จาก `frontend/Dockerfile` |

ไฟล์ในเรโปที่ใช้ตอน deploy: `render.yaml` (Blueprint ของ Render), `backend/Dockerfile`, `frontend/Dockerfile`, `frontend/nginx.conf`, `docker-compose.yml`, `docker-compose.arm.yml`, `deploy.env.example` (ต้นแบบไฟล์ `.env`)

## 1. ฐานข้อมูล MongoDB Atlas

1. สมัครที่ https://www.mongodb.com/cloud/atlas/register แล้วสร้างคลัสเตอร์ฟรี M0
2. Database Access → สร้างผู้ใช้ฐานข้อมูล (จดชื่อกับรหัสผ่าน)
3. Network Access → เพิ่ม IP ของเซิร์ฟเวอร์ที่รัน API
   ตอนทดลองบน Render ให้ใส่ `0.0.0.0/0` ก่อน เพราะ IP ขาออกของ Render เปลี่ยนได้
4. Connect → Drivers → คัดลอก connection string มาใส่ใน `MONGODB_URI`

## 2. ตัวแปรสภาพแวดล้อมของ API

ตั้งค่าต่อไปนี้ที่หน้า Environment ของผู้ให้บริการ (ห้ามคอมมิตค่าจริงลงเรโป)

| ตัวแปร | ตัวอย่าง | หมายเหตุ |
| --- | --- | --- |
| `MONGODB_URI` | `mongodb+srv://user:pass@cluster0.../` | จาก Atlas |
| `MONGODB_DB` | `vehicle_assist` | ชื่อฐานข้อมูล |
| `JWT_SECRET` | สุ่มอย่างน้อย 32 ตัวอักษร | ใช้ `openssl rand -hex 32` |
| `CORS_ORIGINS` | `https://vehicle-assist-web.onrender.com` | โดเมนของเว็บ (คั่นด้วย `,` ถ้ามีหลายโดเมน) |
| `APP_HOST` | `0.0.0.0` | Dockerfile ตั้งไว้ให้แล้ว |
| `APP_PORT` | `8080` | ผู้ให้บริการส่วนใหญ่กำหนดให้เอง |
| `BCRYPT_COST` | `12` | ลดเหลือ 10 ได้ถ้าเครื่องช้า |
| `UPLOAD_DIR` | `/app/uploads` | ต้องเป็นโวลุ่ม ไม่ใช่ดิสก์ชั่วคราว |

## 3. ทางที่ใช้ตอนนี้: Render (ฟรี)

เลือก Render เพราะยังอยู่ในช่วงทดลอง ไม่ต้องดูแลเครื่อง และ deploy ใหม่ทุกครั้งที่ push

| บนแผนฟรี | ค่า |
| --- | --- |
| Web Service (API) | 512 MB RAM, 0.1 CPU, 750 ชั่วโมง/เดือน |
| ไม่มีคนใช้ 15 นาที | service หลับ ตื่นใน ~1 นาที (คนแรกที่เปิดจะช้า) |
| Static Site (เว็บ) | ฟรี ไม่กินชั่วโมง |
| ดิสก์ถาวร `/app/uploads` | **ไม่มี** (ต้องใช้แผนเสียเงิน $7/เดือนขึ้นไป) |

ผลกับแอปนี้: ข้อมูลคำขออยู่ใน Atlas จึงไม่หาย แต่ **รูปที่อัปโหลดจะหาย** ทุกครั้งที่ service หลับหรือ deploy ใหม่ เพราะเขียนลงดิสก์ชั่วคราว รับได้ในช่วงทดลอง ถ้าต้องการให้รูปอยู่ถาวรโดยไม่จ่ายเงิน ให้เปลี่ยนไปใช้ข้อ 4.1 (Oracle VM ฟรี) ทีหลัง

### 3.1 Deploy ด้วย Blueprint (แนะนำ)

`render.yaml` ในเรโปสร้างทั้ง API และเว็บให้ในครั้งเดียว

1. push เรโปขึ้น GitHub (branch `main`)
2. Render Dashboard → **New → Blueprint** → เลือกเรโปนี้ → **Apply**
3. Render จะถามค่าที่ไม่ได้เก็บใน git:
   - `MONGODB_URI` = connection string จาก Atlas
   - `CORS_ORIGINS` = ที่อยู่เว็บ ใส่ `https://vehicle-assist-web.onrender.com` (ถ้าชื่อ service ไม่ซ้ำ รอจนเห็น URL จริงในหน้าเว็บก่อนแล้วค่อยกรอก)
   - `JWT_SECRET` Render สุ่มให้เอง
4. รอ deploy จนขึ้นทั้งสอง service
5. ถ้า Render ต่อท้ายชื่อ service (เช่น `vehicle-assist-api-1a2b.onrender.com`) ให้แก้ `API_BASE_URL` ใน `buildCommand` ของ static site ใน `render.yaml` เป็น URL จริง แล้ว push ใหม่ (หรือ Manual Deploy → Clear build cache)
6. ครั้งแรกเท่านั้น: สร้างบัญชีตัวอย่างกับข้อมูลอู่
   - ใน Render: เปิด service API → **Shell** → `./seed`
   - หรือจากเครื่องตัวเอง: `cd backend && MONGODB_URI="mongodb+srv://..." MONGODB_DB=vehicle_assist go run ./cmd/seed`
7. เปิดเว็บ ตรวจว่าเข้าสู่ระบบได้ (บัญชีตามข้อ 5)

### 3.2 Deploy ด้วยมือ (ถ้าไม่ใช้ Blueprint)

**API**

1. New → Web Service → เลือกเรโป GitHub นี้
2. Language: Docker → Dockerfile path: `backend/Dockerfile`, Docker context: `backend`
3. ใส่ Environment ตามตารางข้อ 2 (ตั้ง `CORS_ORIGINS` ให้ตรงกับโดเมนเว็บ)
4. Health check path: `/api/v1/health`
5. Deploy แล้วรอจนได้ URL เช่น `https://vehicle-assist-api.onrender.com`

**เว็บ**

1. New → Static Site → เลือกเรโปเดียวกัน
2. Build command:
   ```
   curl -fsSL https://storage.googleapis.com/flutter_infra_release/releases/stable/linux/flutter_linux_3.50.3-stable.tar.xz | tar -xJ && export PATH=$PWD/flutter/bin:$PATH && cd frontend && flutter build web --release --dart-define=API_BASE_URL=https://vehicle-assist-api.onrender.com/api/v1
   ```
   เวอร์ชัน Flutter ต้องตรงกับ `pubspec.yaml` (`>=3.47.0`, Dart `^3.14.3`)
3. Publish directory: `frontend/build/web`
4. Redirects/Rewrites → Add: Source `/*`, Destination `/index.html`, Action `Rewrite` (ให้ SPA เปิดหน้าเดิมได้เมื่อ refresh)
5. เปิดเว็บแล้วตรวจว่าเข้าสู่ระบบได้

หมายเหตุ Render
- ยังไม่ได้ทดสอบคำสั่ง build เว็บนี้บน Render จริง ถ้าล้มเหลวให้ดู log: มักมาจากดาวน์โหลด Flutter ไม่ครบ ให้กด Manual Deploy → Clear build cache
- แก้ `API_BASE_URL` แล้วต้อง deploy เว็บใหม่ เพราะค่าถูกฝังตอน build
- ไม่ต้องใส่ดิสก์ถาวรบนแผนฟรี ถ้าอัปเกรดเป็น Starter $7/เดือน ค่อย Add Disk ที่ `/app/uploads`

## 4. ทางเลือกอื่น (ใช้เมื่อเลิกทดลอง)

### 4.1 Oracle Cloud Always Free (ARM) — รูปอยู่ถาวร ไม่หลับ

Oracle ให้ VM ฟรีถาวร 2 OCPU / 12 GB (shape `VM.Standard.A1.Flex`, ARM) — พอสำหรับ API + เว็บ แต่ **เป็น ARM** จึง build เว็บบนเซิร์ฟเวอร์ไม่ได้ (Flutter ไม่มี SDK สำหรับ Linux ARM) ใช้ `docker-compose.arm.yml` ที่เสิร์ฟไฟล์เว็บที่ build จากเครื่องตัวเองแทน

ข้อดีกว่า Render ฟรี: เครื่องไม่หลับ มีดิสก์ถาวร (`docker-compose` มีโวลุ่ม `uploads` ให้) และคุมพอร์ตเองได้ แลกกับการดูแลเครื่องเองและต้องใช้บัตรสมัคร

1. สมัคร https://www.oracle.com/cloud/free/ แล้วสร้าง Instance: Ubuntu 22.04 (aarch64), shape `VM.Standard.A1.Flex` 2 OCPU / 12 GB, ดาวน์โหลด SSH key
2. Networking → VCN → Security List → Add Ingress Rule: TCP `8088` (และ `8080` ถ้าจะเรียก API จากภายนอก) จาก `0.0.0.0/0`
3. Atlas → Network Access: เพิ่ม IP สาธารณะของ VM
4. รันสคริปต์คำสั่งเดียวจากเครื่องตัวเอง (ที่รากเรโป)

```bash
./scripts/deploy-oracle.sh --host <IP-ของ-VM> --key ~/.ssh/<key>.key \
  --atlas 'mongodb+srv://user:pass@cluster0.xxxxx.mongodb.net/'
```

บน Windows ให้เรียกผ่าน `bash scripts/deploy-oracle.sh ...` (Git Bash)

สคริปต์ทำครบตามลำดับ:

| ขั้น | สิ่งที่เกิด |
| --- | --- |
| 1 | build เว็บด้วย `API_BASE_URL=http://<IP>:8080/api/v1` |
| 2 | ติดตั้ง Docker + git บน VM (เฉพาะครั้งแรก) |
| 3 | clone หรืออัปเดตเรโปที่ `~/vehicle-assist` |
| 4 | อัปโหลด `frontend/build/web` ขึ้น VM |
| 5 | เขียน `.env` พร้อม `JWT_SECRET` สุ่มให้ (ไม่ทับของเดิม) |
| 6 | `docker compose -f docker-compose.arm.yml up -d --build` |
| 7 | รอ `/api/v1/health` แล้วรัน seed |
| 8 | เรียก health กับหน้าเว็บจากเครื่องคุณ |

5. ออปชันที่ใช้บ่อย

| อยากทำ | เพิ่ม |
| --- | --- |
| ใช้โดเมน API จริง | `--api-base-url https://api.example.com/api/v1` |
| ไม่ต้องรัน seed | `--skip-seed` |
| ใช้เว็บที่ build ไว้แล้ว | `--skip-build` |
| เปลี่ยนค่าใน `.env` (เช่น Atlas ใหม่) | `--rewrite-env` |
| เปลี่ยนพอร์ต | `--api-port 8080 --web-port 8088` |
| เปลี่ยนผู้ใช้ SSH / โฟลเดอร์ | `--user ubuntu --dir vehicle-assist` |

ดูทั้งหมด: `./scripts/deploy-oracle.sh --help`

6. เปิด `http://<IP>:8088` แล้วเข้าสู่ระบบ (บัญชีตัวอย่างตามข้อ 5)

หมายเหตุ Oracle
- `CORS_ORIGINS` ต้องเป็นที่อยู่เว็บที่เปิดจริง ส่วน `API_BASE_URL` คือที่อยู่ API ที่เบราว์เซอร์เรียก (สคริปต์ตั้งให้ทั้งคู่)
- เครื่องที่รันสคริปต์ต้องมี Flutter 3.50.3 (ตั้ง `FLUTTER_BIN` เองได้) ถ้าไม่พบสคริปต์จะหยุดและบอก
- สคริปต์รันซ้ำได้: seed เขียนทับข้อมูลตัวอย่างได้ และ `.env` เดิมไม่ถูกทับถ้าไม่ใส่ `--rewrite-env`
- ถ้า health จากนอกเครื่องไม่ขึ้น `200` ให้เปิด TCP `8080`/`8088` ใน Security List ของ VCN ก่อน (สคริปต์เตือนแต่ไม่ล้ม)
- ยังไม่ได้รันสคริปต์นี้กับ VM จริง

### 4.2 VPS เสียเงิน (DigitalOcean, Hetzner) ด้วย `docker-compose.yml`

```bash
# 1) บนเซิร์ฟเวอร์ Ubuntu: ติดตั้ง Docker และ git
export PATH=$PATH:/usr/local/bin
sudo apt update && sudo apt install -y docker.io docker-compose-v2 git

# 2) ดึงโค้ด
git clone https://github.com/dietcokeandsushi/Project-D.git vehicle-assist
cd vehicle-assist

# 3) ตั้งค่า (ไฟล์ .env ไม่ถูกคอมมิต)
cp deploy.env.example .env
nano .env        # ใส่ MONGODB_URI, JWT_SECRET, CORS_ORIGINS, API_BASE_URL
openssl rand -hex 32   # ใช้ค่านี้เป็น JWT_SECRET ถ้ายังไม่มี

# 4) ขึ้นระบบ
docker compose up -d --build

# 5) ครั้งแรกเท่านั้น: สร้างบัญชีตัวอย่างกับข้อมูลอู่
docker compose exec api /app/seed

# 6) ตรวจว่า API ต่อฐานข้อมูลได้
curl -s http://localhost:8080/api/v1/health
```

หมายเหตุ VPS
- `API_PORT` และ `WEB_PORT` ใน `.env` เปลี่ยนพอร์ตบนเซิร์ฟเวอร์ได้ (ค่าเริ่มต้น 8080 และ 8088)
- ถ้าใช้ Docker รุ่นเก่า ให้เปลี่ยน `docker compose` เป็น `docker-compose`
- วาง nginx หรือ Caddy หน้าเว็บและ API เพื่อทำ HTTPS: proxy `https://example.com` → `127.0.0.1:8088` และ `https://api.example.com` → `127.0.0.1:8080`
- แก้ `.env` แล้วต้องสั่ง `docker compose up -d --build` ใหม่ เพราะ `API_BASE_URL` ถูกฝังตอน build เว็บ
- ดู log: `docker compose logs -f api`

**Railway / Fly.io**: สร้าง service จาก Dockerfile `backend/Dockerfile` และเพิ่ม Environment ตามตาราง แล้ว mount volume ที่ `/app/uploads`
Fly.io ต้องตั้ง `fly.toml` เพิ่ม `internal_port = 8080` และเปิด `force_https`

## 5. ตรวจหลัง deploy

1. `GET https://<api>/api/v1/health` คืน `200` และ `database: up`
2. เปิดเว็บ → เข้าสู่ระบบด้วย `customer@vehicleassist.local / Customer@1234`
3. สร้างคำขอ + อัปโหลดรูป แล้วเปิดรูปอีกครั้ง (บน Render รูปจะหายหลัง service หลับ — เป็นข้อจำกัดที่รู้ไว้)
4. เปิดสองหน้าต่าง (ลูกค้า + เจ้าของอู่) เพื่อตรวจว่า WebSocket อัปเดตสถานะได้ (ต้องเป็น `wss://` เมื่อเว็บเป็น HTTPS)
5. เปลี่ยนรหัสผ่านตัวอย่างทันทีถ้าเว็บเป็นสาธารณะ หรือลบข้อมูลตัวอย่างออก

## 6. ทดสอบชุด compose ก่อนขึ้นเซิร์ฟเวอร์จริง

ถ้าเครื่อง dev มี Docker ให้ใช้ฐานข้อมูลทดสอบบน Atlas (เช่น `vehicle_assist_test`) ไม่ต้องใช้ข้อมูลจริง

```bash
cp deploy.env.example .env    # ชี้ MONGODB_URI ไปที่ฐานข้อมูลทดสอบ
MONGODB_DB=vehicle_assist_test
docker compose up --build
# เว็บ: http://localhost:8088
# API: http://localhost:8080/api/v1/health
docker compose exec api /app/seed
```

ถ้าเครื่อง dev ไม่มี Docker ให้ทดสอบ API ด้วย `go run ./cmd/api` ตามปกติ แล้วให้ CI งาน `docker` เป็นตัวยืนยันว่าอิมเมจทั้งสอง build ผ่าน

## หมายเหตุ

- รูปคำขอเก็บบนดิสก์ (`UPLOAD_DIR`) ไม่ได้อยู่ในฐานข้อมูล ถ้าเปลี่ยนผู้ให้บริการต้องย้ายโฟลเดอร์ด้วย
- `CORS_ORIGINS` ต้องตรงกับโดเมนเว็บจริง รวม `https://` และไม่มี `/` ปิดท้าย ไม่งั้นเบราว์เซอร์จะบล็อก
- WebSocket ใช้โดเมนเดียวกับ API ฝั่งแอปจะแปลง `https` → `wss` ให้เอง
- `render.yaml` เก็บเฉพาะค่าที่ไม่ลับ (`sync: false` = Render ถามตอน Apply, `generateValue: true` = Render สุ่มให้) จึงปลอดภัยที่จะอยู่ใน git
