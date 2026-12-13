# Implementation Log

## 2026-12-11 — Backend เฟส 1

ทำ:
- โครง Go backend 4 ชั้น (`backend/src/domain`, `usecases`, `interface`, `infrastructure`)
- config อ่าน `.env` + `.env.local` และตรวจค่าตอน start (fail fast)
- auth: register/login/me, bcrypt, JWT HS256, สิทธิ์ customer/shopOwner/admin
- vehicles CRUD + ownership check
- shops: ค้นหา/ดู/สร้าง/แก้ + filter ชื่อ, จังหวัด, เปิด-ปิด, คิว
- RFC 7807 error + correlationId, pagination มาตรฐาน, CORS, structured log
- seed data 3 บัญชี + 2 อู่ (รันซ้ำได้)

ตรวจ:
- `go vet ./...` ผ่าน, `go build ./...` ผ่าน, `gofmt` เรียบร้อย
- ยิง API จริงกับ MongoDB ทดสอบชั่วคราว: 21/21 กรณีผ่าน (auth, สิทธิ์, validation, CRUD, ค้นหา, health)

หมายเหตุ:
- เครื่องผู้ใช้ยังไม่มี MongoDB Atlas: ใส่ `MONGODB_URI` ใน `backend/.env.local` ก่อนรัน
- Go ติดตั้งที่ `C:\Users\liz\sdk\go` (ต้อง export PATH ก่อนใช้)

## 2026-12-11 — Backend เฟส 2

ทำ:
- collection ใหม่: `symptoms` (อาการ), `causes` (สาเหตุที่เป็นไปได้ + บริการที่แก้), `services` (ราคากลาง)
- `GET /symptoms`, `GET /symptoms/{id}` (กรอง vehicleType, category, q); อาการที่ปิดใช้งานซ่อนจากผู้ใช้ทั่วไป แต่ admin เห็นด้วย token
- `POST /troubleshoot` — เลือกอาการ 1–5 อย่าง + ประเภทรถ → สาเหตุ + ช่วงราคา + อู่แนะนำ (กรองจังหวัดได้)
- `GET /services`, `GET /services/{id}`, `POST /price-estimate` (รวมราคาต่ำสุด–สูงสุด)
- admin: `POST/PUT /admin/symptoms`, `/admin/services`, `/admin/causes`
- seed: 9 บริการ, 6 อาการ, 7 สาเหตุ (รันซ้ำได้)

ตรวจ:
- `gofmt`, `go vet ./...`, `go build ./...` ผ่าน
- ยิง API จริงกับ Atlas: 24/24 กรณีผ่าน (มีกรณีจังหวัดที่ต้องใช้ \\u escape เพราะสคริปต์ทดสอบส่งภาษาไทยเพี้ยน ไม่ใช่บักของ API)
- ลบข้อมูลทดสอบ (`ENG_TEST`, `SVC_TEST`) ออกจากฐานแล้ว

## 2026-12-11 — แก้ bug UpdateCause + เริ่ม Flutter

ทำ:
- เพิ่ม `FindByID` ใน `domain.CauseRepository` และ MongoDB repository
- `UpdateCause` ค้นสาเหตุด้วย id ตรง ๆ (เดิมค้นผ่านอาการ ทำให้เปลี่ยนอาการแล้วได้ 404)
- ติดตั้ง Flutter 3.50.3 ที่ `C:\Users\liz\sdk\flutter`, สร้างโปรเจกต์ `frontend/` (web, android, ios)
- หน้า Login: ตรวจอีเมล/รหัสผ่าน, แสดง error จาก RFC 7807, ปุ่ม disabled ตอนกำลังส่ง
- หน้า Home: ทักทายตามชื่อผู้ใช้, ค้นหาอู่, รายการอาการ (จาก `/symptoms`), รายการอู่ (จาก `/shops`), loading/empty/error/data
- Token เก็บใน `flutter_secure_storage` และตรวจ `expiresAt` ก่อนใช้
- CORS เพิ่ม `http://localhost:8091` และ `http://127.0.0.1:8091` สำหรับ web preview

ตรวจ:
- `flutter analyze` มีแต่ info (material import deprecated, style) ไม่มี error
- `flutter build web --release` ผ่าน
- เปิด preview ที่ `http://127.0.0.1:8091`: หน้า Login แสดงถูก, ล็อกอินด้วย customer@vehicleassist.local สำเร็จ, หน้า Home แสดงอาการ 6 รายการและอู่ 2 แห่งจาก API จริง
- ทดสอบ `PUT /admin/causes/{id}` ที่เปลี่ยนอาการ: ได้ 200 (เดิม 404) — ลบข้อมูลทดสอบแล้ว (เหลือ 7 สาเหตุ)

หมายเหตุ: preview รันด้วย static server ชั่วคราว (`/tmp/serve.js` port 8091) + API port 8080

## 2026-12-11 — Flutter หน้าวิเคราะห์อาการ

ทำ:
- `frontend/lib/features/diagnose/data/diagnose_repository.dart`: model อาการ/สาเหตุ/บริการ + `DiagnoseRepository` เรียก `GET /symptoms?vehicleType=` และ `POST /troubleshoot` จริง
- `frontend/lib/features/diagnose/presentation/diagnose_page.dart`: เลือกประเภทรถ (รถยนต์/จักรยานยนต์), เลือกอาการ 1–5 อย่าง (เกิน 5 แจ้งเตือน), ปุ่มวิเคราะห์ disabled จนกว่าจะเลือก,
  ผลลัพธ์แสดงอาการที่เลือก, สาเหตุ + ระดับความรุนแรง (สีตามระดับ) + ช่วงราคาต่อสาเหตุ, อู่แนะนำ (ที่อยู่/คิว/รีวิว/เบอร์โทร), disclaimer จาก API
- หน้า Home: แตะการ์ดอาการ → เปิดหน้าวิเคราะห์พร้อมเลือกอาการนั้น, เพิ่มปุ่ม "เปิดหน้าวิเคราะห์อาการ"
- `main.dart` สร้าง `DiagnoseRepository` และส่งต่อให้ `HomePage`

ตรวจ:
- `flutter analyze` มีแต่ info 7 รายการ (material import deprecated, prefer_initializing_formals) ไม่มี error
- `flutter build web --release` ผ่าน
- ทดสอบใน preview 8091: เปิดหน้าจาก Home → `GET /symptoms?vehicleType=car&pageSize=50` 200, เลือก 2 อาการ → `POST /troubleshoot` 200,
  แสดง 3 สาเหตุพร้อมระดับความรุนแรงและช่วงราคา, อู่ 2 แห่งพร้อมเบอร์โทร, disclaimer ท้ายหน้า

## 2026-12-11 — Flutter หน้าราคากลาง

ทำ:
- `frontend/lib/shared/formatters.dart`: ย้าย `formatBaht` มาไว้ที่ใช้ร่วมกัน
- `frontend/lib/features/estimate/data/estimate_repository.dart`: model บริการ/ผลประมาณ + เรียก `GET /services?vehicleType=` และ `POST /price-estimate` จริง
- `frontend/lib/features/estimate/presentation/price_estimate_page.dart`: เลือกประเภทรถ, ติ๊กบริการได้หลายรายการ (สูงสุด 15), ปุ่มคำนวณ disabled จนกว่าจะเลือก,
  แสดงราคารวมต่ำสุด–สูงสุด, รายการราคาต่อบรรทัด, disclaimer จาก API; หลังคำนวณเลื่อนขึ้นบนให้เห็นผล
- หน้า Home: เพิ่มปุ่ม "ดูราคากลางงานซ่อม", `main.dart` ส่ง `EstimateRepository`

ตรวจ:
- `flutter analyze` มีแต่ info 8 รายการ ไม่มี error; `flutter build web --release` ผ่าน
- ทดสอบใน preview 8091: `GET /services?vehicleType=car&pageSize=50` 200, ติ๊ก 2 รายการ → `POST /price-estimate` 200,
  แสดงราคารวม 2,600–7,000 บาท, รายการย่อย 2 บรรทัด, disclaimer และราคารวมในแถบล่าง

## 2026-12-11 — Flutter หน้ารายละเอียดอู่

ทำ:
- `frontend/lib/features/shop/data/shop_repository.dart`: `ShopDetail` + เรียก `GET /shops/{id}` จริง
- `frontend/lib/features/shop/presentation/shop_detail_page.dart`: ชื่อร้าน, ป้ายยืนยันตัวตน, พื้นที่, เปิด/ปิด, สถานะคิว, คะแนนรีวิว, คำอธิบาย,
  บริการที่รับ (chips), ที่อยู่ + เบอร์โทร, ปุ่ม "โทรหาร้าน" (tel:), loading/error/empty, pull-to-refresh
- หน้า Home: แตะการ์ดอู่หรือปุ่มโทร → เปิดหน้ารายละเอียด (เดิมขึ้น snackbar "จะเปิดใช้ในขั้นถัดไป")
- เพิ่ม dependency `url_launcher` สำหรับปุ่มโทร; ถ้าเครื่องโทรไม่ได้จะคัดลอกเบอร์และแจ้งเตือน
- `main.dart` ส่ง `ShopRepository` ให้ `HomePage`

ตรวจ:
- `flutter analyze` มีแต่ info 9 รายการ ไม่มี error/warning; `flutter build web --release` ผ่าน
- ทดสอบใน preview 8091: แตะการ์ด "ร้านปั๊มยางล้อทอง" → `GET /shops/6b1b96caf74c8e839e24d9d2` 200,
  หน้าแสดงข้อมูลร้าน 4 บริการ ที่อยู่ เบอร์โทร และปุ่มโทร
- ยังไม่ได้กดทดสอบปุ่มโทรจริง (จะเปิดแอปโทรของเครื่อง)

## 2026-12-11 — Flutter หน้าสมัครสมาชิก

ทำ:
- `AuthRepository.register(...)`: เรียก `POST /auth/register` แล้วต่อด้วย `POST /auth/login` ให้ทันที
- `frontend/lib/features/auth/presentation/register_page.dart`: เลือก role ได้ 2 แบบ (`customer`, `shopOwner`), กรอกชื่อ-นามสกุล, อีเมล, เบอร์ (ไม่บังคับ),
  รหัสผ่าน + ยืนยันรหัสผ่าน, ตรวจค่าก่อนส่ง, แสดง error รายฟิลด์จาก RFC 7807 (`422`) และ error อื่น (เช่น อีเมลซ้ำ)
- หน้า Login: เพิ่มลิงก์ "ยังไม่มีบัญชี? สมัครสมาชิก"; สมัครสำเร็จแล้วได้ session กลับมาและเข้าสู่ Home ทันที

ตรวจ:
- `flutter analyze` มีแต่ info 10 รายการ ไม่มี error/warning; `flutter build web --release` ผ่าน
- ทดสอบใน preview 8091: สมัครบัญชี `reg.test.2026@vehicleassist.local` (role shopOwner) → `POST /auth/register` 201,
  `POST /auth/login` 200, Home แสดง "สวัสดี, ทดสอบ สมัครใหม่" และ role "เจ้าของอู่ซ่อม"
- ลบบัญชีทดสอบออกจากฐานแล้ว (เหลือผู้ใช้เดิม 3 บัญชี seed)

## 2026-12-11 — ตรวจ error หน้าสมัครสมาชิก

ทำ (แก้ที่พบ):
- error ค้างอยู่หลังผู้ใช้แก้ช่องแล้ว → เพิ่ม `onChanged` ล้าง error ของช่องนั้น (และล้าง error รวม); แก้รหัสผ่านล้าง error ช่องยืนยันด้วย
- อีเมลซ้ำ (409) เดิมขึ้นทั้งแถบแดงบนสุดและใต้ช่องอีเมล → ถ้า error มีฟิลด์ที่รู้จัก (`fullName`, `email`, `phone`, `password`) ให้แสดงใต้ช่องเท่านั้น ไม่ขึ้นแถบ
- ข้อความ error ถูกตัดบรรทัดเดียว → เพิ่ม `errorMaxLines: 2` ทุกช่อง

ตรวจใน preview 8091:
- อีเมลซ้ำ + รหัสผ่านถูกต้อง → `POST /auth/register` 409, ช่องอีเมลเป็นสีแดงและมีข้อความใต้ช่อง ไม่มีแถบบน, ช่องอื่นไม่ขึ้น error
- รหัสผ่านสั้น (`123`) → error "รหัสผ่านต้องมีอย่างน้อย 8 ตัวอักษร" ใต้ช่องรหัสผ่านเท่านั้น, ช่องยืนยันไม่ขึ้น error
- รหัสยืนยันไม่ตรง → error ใต้ช่องยืนยันเท่านั้น; พิมพ์แก้แล้ว error หายทันที
- `flutter analyze` มีแต่ info 10 รายการ, `flutter build web --release` ผ่าน

หมายเหตุ: ใน preview ที่แท็บถูกพัก (paused) ตัวอักษรไทยบางข้อความขึ้นเป็นกล่อง/จุด แม้ข้อความอื่นในหน้าเดียวกันจะปกติ — น่าจะเป็นตอนโหลดฟอนต์ fallback ไม่ใช่การผูก error ผิดช่อง ควรเปิดในเบราว์เซอร์จริงอีกครั้ง

## 2026-12-11 — ฝังฟอนต์ไทยในแอป

ทำ:
- เพิ่ม `frontend/assets/fonts/NotoSansThai-{Regular,SemiBold,Bold}.ttf` (จาก Google Fonts) และประกาศใน `pubspec.yaml` เป็น family `Noto Sans Thai` (400/600/700)
- ธีมใช้ family นี้อยู่แล้ว จึงไม่ต้องแก้โค้ดหน้าไหน; แอปไม่ต้องโหลดฟอนต์ไทยจากภายนอกอีก

ตรวจ:
- `flutter build web --release` ผ่าน; ไฟล์ฟอนต์อยู่ใน `build/web/assets/assets/fonts`
- ตรวจ glyph coverage ด้วยโปรแกรมชั่วคราว (golang.org/x/image/font/sfnt): ข้อความไทยทุกตัวอย่างที่เคยขึ้นกล่อง มี glyph ครบทั้ง 3 น้ำหนัก
- ใน preview 1x ที่แท็บถูกพัก ยังเห็นกล่อง/จุดในบางข้อความเหมือนเดิม แต่เมื่อซูมหน้าเป็น 1.5x ข้อความเดียวกันแสดงถูกทั้งหมด
  → สรุปว่าเป็นอาการของการจับภาพตอนแท็บถูกพัก (ไม่ repaint) ไม่ใช่ฟอนต์ขาดหรือโค้ดผิด; ต้องยืนยันในเบราว์เซอร์จริงอีกครั้ง

## 2026-12-11 — หาสาเหตุตัวอักษรไทยเป็นกล่อง (แก้จริง)

สาเหตุมี 2 อย่าง:
1. ข้อความไทยที่เขียนในโค้ด (เช่น subtitle หน้า Login) ขึ้นกล่อง/จุด เพราะไฟล์ฟอนต์ Noto Sans Thai ที่ดึงจาก Google Fonts วาดไม่ครบที่ขนาด 1x
   → เปลี่ยนไปใช้ฟอนต์ **Sarabun** (ฝังในแอป 400/600/700) และโหลดฟอนต์ให้เสร็จก่อน `runApp`
2. ข้อความไทยที่มาจาก API (เช่น "อีเมลนี้ถูกใช้งานแล้ว") ขึ้นเป็นตัวเพี้ยน เพราะ response ฝั่ง error ส่ง `Content-Type: application/problem+json` **ไม่มี `charset`**
   ทำให้แพ็กเกจ `http` ของ Dart ถอดรหัสเป็น latin1 → ข้อความเสีย
   → backend: ส่ง `application/problem+json; charset=utf-8` (ทั้ง `respond.go` และ middleware)
   → frontend: `ApiClient` อ่าน `response.bodyBytes` แล้ว `utf8.decode` เองเสมอ

ตรวจใน preview 8091 ที่ขนาด 100%:
- หน้า Login/Home/สมัครสมาชิก ข้อความไทยแสดงถูกทุกบรรทัด
- สมัครด้วยอีเมลซ้ำ → `409` และขึ้น "อีเมลนี้ถูกใช้งานแล้ว" ใต้ช่องอีเมลเป็นภาษาไทยถูกต้อง
- `flutter analyze` มีแต่ info 10 รายการ, `flutter build web --release` ผ่าน, `go build ./...` ผ่าน

## 2026-12-11 — ไล่ตรวจทุกหน้าทีละหน้า (ขนาด 100%)

เปิดที่ preview 8091 (viewport 430x932) โดยล็อกอินเป็น customer แล้วไล่ทุกหน้า:

| หน้า | ข้อมูลจาก API | ข้อความไทย |
| --- | --- | --- |
| Home | `GET /symptoms?pageSize=8`, `GET /shops?pageSize=10` → 200 | ถูกทั้งหมด |
| วิเคราะห์อาการ (เลือก 2 อาการ) | `GET /symptoms?vehicleType=car&pageSize=50`, `POST /troubleshoot` → 200 | ถูกทั้งหมด รวม chip ความรุนแรงและราคา |
| ราคากลาง (เลือก 3 บริการ) | `GET /services?vehicleType=car&pageSize=50`, `POST /price-estimate` → 200 | ถูกทั้งหมด รวมกล่องสรุป 2,900–7,800 บาท |
| รายละเอียดอู่ | `GET /shops/{id}` → 200 | ถูกทั้งหมด รวมที่อยู่ เบอร์โทร และปุ่มโทร |

สรุป: ไม่พบข้อความไทยเป็นกล่องหรือจุดในทุกหน้า (ก่อนหน้านี้หน้า Login และสมัครสมาชิกก็ตรวจแล้ว)

บันทึกกฎ charset ลง `API_CONTRACT.md` ข้อ 6 แล้ว: ทุก response ต้องมี `charset=utf-8` และฝั่งแอปต้องอ่าน `response.bodyBytes` แล้ว `utf8.decode` เอง (ปรับตัวอย่างโค้ด Dart ในข้อ 7 ให้ตรงด้วย)

## 2026-12-11 — ปุ่มสลับรถยนต์/จักรยานยนต์ให้ตรงธีม

`SegmentedButton` ใช้สี `secondaryContainer` ของ Material 3 ซึ่งค่ามาตรฐานเป็นสีเขียว จึงเห็นปุ่มที่เลือกเป็นสีเขียว

แก้ที่ `app_theme.dart` เพิ่ม `secondary`, `onSecondary`, `secondaryContainer` (= `accentSoft` 0xFFDCEAFF), `onSecondaryContainer` ใน `ColorScheme`
ผล: ปุ่มที่เลือกเป็นพื้นฟ้าอ่อน ตัวอักษรและเครื่องหมายถูกสีน้ำเงิน ตรงกับสีหลักของแอป ทั้งหน้าวิเคราะห์อาการและหน้าราคากลาง (build ผ่าน, analyze มีแต่ info 10 รายการ)

## 2026-12-11 — ข้อมูลตัวอย่างชุดใหญ่ (seed)

เพิ่มข้อมูลใน `backend/cmd/seed/` แล้วรันกับ Atlas สำเร็จ:

| ข้อมูล | ก่อน | หลัง |
| --- | --- | --- |
| อู่ | 2 | **13** (กระจาย 13 จังหวัด) |
| อาการ | 6 | **18** |
| บริการ | 9 | **19** |
| สาเหตุ | 7 | **19** |

- จังหวัดที่มีอู่: กรุงเทพมหานคร, เชียงใหม่, เชียงราย, พิษณุโลก, นครราชสีมา, ขอนแก่น, ชลบุรี, ระยอง, นครปฐม, สุราษฎร์ธานี, ภูเก็ต, สงขลา, อุบลราชธานี
- หมวดบริการ/อาการที่ครอบคลุม: เครื่องยนต์, ระบบไฟ, เบรก, ยางและล้อ, ระบบระบายความร้อน, ช่วงล่าง, ระบบแอร์, ระบบส่งกำลัง, แบตเตอรี่, ตัวถังและสี, ตรวจสภาพรถ, บริการฉุกเฉิน
- ชื่อบริการในอู่ตั้งให้ตรงกับชื่อใน `services` เพราะการแนะนำอู่ของ `/troubleshoot` ใช้การเทียบชื่อบริการ
- เพิ่มคะแนนรีวิว (rating) ให้อู่ทุกแห่งเพื่อให้การ์ดดูสมจริง
- เพิ่ม label หมวดใหม่ใน 3 repository ฝั่งแอป (`home`, `diagnose`, `estimate`) เพื่อไม่ให้ขึ้น "อื่น ๆ"

ตรวจกับ Atlas ผ่าน API จริง: `/shops` totalCount 13, `/symptoms` 18, `/services` 19
ตรวจใน preview: หน้า Home แสดงอู่หลายจังหวัดพร้อมรีวิว, วิเคราะห์อาการ "แอร์ไม่เย็น" ได้สาเหตุและอู่ที่รับงานตรง, หน้าราคากลางแสดงบริการใหม่พร้อมหมวดถูกต้อง

## 2026-12-11 — ตัวกรองอู่ + โหลดเพิ่มในหน้า Home

ทำ:
- backend: เพิ่ม `GET /api/v1/shops/provinces` (คืนจังหวัดที่มีอู่ เรียงตามตัวอักษร) ผ่าน `ShopRepository.DistinctProvinces` → usecase → handler → router
- frontend `HomeRepository`: `fetchShops()` รับ `province`, `isOpen`, `queueStatus`, `page`, `pageSize` และคืน `ShopPage` (items + totalCount); เพิ่ม `fetchProvinces()`
- frontend Home: แถวตัวกรอง 3 ตัว (จังหวัด / สถานะคิว / เปิด-ปิด) แบบเมนู เลือกแล้วส่งค่าไป API จริง, แสดง "แสดง X จาก Y แห่ง" และปุ่ม "โหลดเพิ่ม" (ทีละ 10)
- บันทึก endpoint ใหม่ใน `API_CONTRACT.md`

ตรวจใน preview 8091 ขนาด 100%:
- เลือกจังหวัดขอนแก่น → `GET /shops?page=1&pageSize=10&province=ขอนแก่น` 200, เหลือ 1 แห่ง, ข้อความ "แสดง 1 จาก 1 แห่ง"
- เลือกคิวแน่น → `queueStatus=busy` 200, ปุ่มกรองเป็นสีน้ำเงิน
- เลือกเปิดอยู่เท่านั้น → `isOpen=true` 200
- กดโหลดเพิ่ม → `GET /shops?page=2&pageSize=10` 200, รายการเพิ่มเป็น 13 จาก 13 และปุ่มหายไป
- `go build ./...` ผ่าน, `gofmt` ไม่เหลือไฟล์ด้อยรูปแบบ, `flutter analyze` มีแต่ info 10 รายการ, `flutter build web --release` ผ่าน

หมายเหตุ: FilterChip ของ Material กดด้วย synthetic pointer event ใน preview ไม่ทำงาน จึงเปลี่ยนปุ่ม "เปิดอยู่เท่านั้น" เป็นเมนูแบบเดียวกับอีกสองตัวกรอง (ทำงานได้และหน้าตาสม่ำเสมอกัน)

## 2026-12-11 — แยกการโหลดของหน้า Home + กันผลลัพธ์ทับกัน + ปุ่มล้างตัวกรอง

ทำ:
- แยก `_load()` (โปรไฟล์ + อาการ + จังหวัด + หน้าแรกของอู่) ออกจาก `_loadShops()` (โหลดเฉพาะอู่ตามตัวกรอง)
- เปลี่ยนตัวกรองหรือค้นหา เรียก `_loadShops()` เท่านั้น; pull-to-refresh และปุ่มลองใหม่ยังเรียก `_load()`
- กันผลลัพธ์ทับกัน: `_shopRequestId` เพิ่มทุกครั้งที่เริ่มคำขออู่ ผลที่กลับมาซ้ำกับ id เก่าจะถูกทิ้ง ทั้ง in `_loadShops()` และ `_loadMore()`
- `_loadShops()` รีเซ็ต `_isLoadingMore` ด้วย เพื่อไม่ให้ปุ่มโหลดเพิ่มค้าง disabled
- เพิ่มปุ่ม "ล้างตัวกรองทั้งหมด" ใต้แถวตัวกรอง แสดงเฉพาะเมื่อมีตัวกรอง, ล้างคำค้น/จังหวัด/คิว/เปิด-ปิด แล้วโหลดอู่ใหม่

แก้บักที่เจอระหว่างทดสอบ:
- เดิมวางปุ่มล้างตัวกรองไว้ใน Row เดียวกับหัวข้อ "อู่ซ่อมใกล้คุณ" ทำให้ไปทับปุ่ม "ดูราคากลางงานซ่อม" (กดแล้วเปิดหน้าราคากลางแทน) → ย้ายมาอยู่ใต้แถวตัวกรอง

ตรวจใน preview:
- เลือกคิวแน่น → มีแค่ `GET /shops?...queueStatus=busy` ไม่มีการเรียก `/symptoms` หรือ `/auth/me` ซ้ำ
- กด "ล้างตัวกรองทั้งหมด" → `GET /shops?page=1&pageSize=10` แบบไม่มีตัวกรอง, ปุ่มหายไป, รายการกลับมาครบ
- `flutter analyze` มีแต่ info 10 รายการ, `flutter build web --release` ผ่าน

## 2026-12-11 — Backend เฟส 3 (เรียกรถสไลด์ / ช่างนอกสถานที่) — REST

ทำ:
- collection ใหม่ `service_requests`: customer, vehicle (ไม่บังคับ), vehicleType, contactPhone, province, addressLine, location (GeoJSON + hasLocation), issueDescription, symptomIds, serviceCodes, status, shopId, cancelReason, history[], createdAt, updatedAt
- index: `customer_id+created_at`, `shop_id+created_at`, `status+created_at` (สร้างใน `EnsureIndexes`)
- สถานะ: `pending` → `accepted` → `onTheWay` → `arrived` → `completed` และ `cancelled`; ทุกการเปลี่ยนสถานะเพิ่ม history (status, note, actorId, at)
- endpoint: `POST /service-requests`, `GET /mine`, `GET /available`, `GET /{id}`, `POST /{id}/accept`, `PUT /{id}/status`, `POST /{id}/cancel`
- สิทธิ์: ลูกค้าเห็น/ยกเลิกเฉพาะของตัวเอง, อู่เห็นเฉพาะงานที่ตัวเองรับ (หรือที่ยังว่างสำหรับ `/available`), admin ทำได้ทุกอย่าง
- อู่ปล่อยงานได้ด้วยการตั้งสถานะกลับเป็น `pending` (ล้าง shopId เพื่อให้อู่ใหม่รับได้)
- เพิ่ม `decodeJSONOptional` สำหรับ endpoint ที่ body ว่างได้ (accept, cancel)

ทดสอบกับ Atlas จริง (สคริปต์ชั่วคราว ลบแล้ว): **31/32 ผ่าน**
- ผ่าน: 401 ตอนไม่มี token, 422 validation (`errors.issueDescription`), 201 สร้างคำขอ (ข้อความไทยกลับมาถูก), mine 1 รายการ, shop mine 0, 403 ตอนลูกค้าเรียก available/accept/status, accept สำเร็จ + ตั้ง shopId, accept ซ้ำ 422, accept id ไม่มีจริง 404, onTheWay → arrived → completed 200, เปลี่ยนสถานะหลังจบ 422, ยกเลิกงานที่จบแล้ว 422, ปล่อยงานกลับ pending + ล้าง shopId, ยกเลิกโดยลูกค้า 200, ยกเลิกซ้ำ 422, กรอง mine?status=cancelled, กรอง status มั่ว 422, vehicleId ที่ไม่มีจริง 422
- กรณีที่ไม่ผ่านเป็นการเขียนเงื่อนไขตรวจผิดเอง (นับ `"status":` รวมของ top-level เป็น 6 แทน 5) — ตรวจ response จริงแล้ว history มี 5 รายการตามที่ควร
- ลบคำขอทดสอบออกจาก Atlas แล้ว (remaining=0)

เอกสาร: เพิ่มข้อ 4.7 ใน `API_CONTRACT.md`, อัปเดตสถานะเฟส 3 + traceability REQ-R1..R7 ใน `PROJECT_BLUEPRINT.md`

## 2026-12-11 — ให้ /service-requests/mine และ /available ใช้ PagedResult เต็มรูปแบบ

ทำ:
- `ServiceRequestUsecase.Mine()` และ `Available()` รับ `page`, `pageSize` แล้วส่งต่อให้ repository (เดิม fixed 1, 50)
- handler ใช้ `pagination()` ตัวกลางเหมือน endpoint อื่น: `page` ต่ำกว่า 1 → 1, `pageSize` เกินค่าสูงสุดถูกตัด, ค่าเริ่มต้น 20
- response คืน `page` และ `pageSize` จริงที่ใช้ ไม่ใช่ `len(items)`

ทดสอบกับ Atlas จริง (สคริปต์ชั่วคราว ลบแล้ว): **20/20 ผ่าน**
- `/mine` ไม่ส่ง page → page 1, pageSize 20, totalCount 3
- `page=1&pageSize=2` → 2 รายการ, `page=2` → 1 รายการ, `page=3` → 0 รายการ (totalCount ยัง 3)
- `page=0&pageSize=0` → ปรับเป็น 1, pageSize 20
- `pageSize=999` → ถูกตัดเหลือ 100
- `/mine?status=pending&pageSize=2` → 2 รายการ, totalCount 3
- `/available` เป็น shopOwner: `pageSize=2` → 2 รายการ หน้าแรก, หน้า 2 → 1 รายการ, totalCount 3
- `/available?province=เชียงใหม่` → totalCount 0; ไม่มี token → 401
- ลบคำขอทดสอบออกจาก Atlas แล้ว (remaining=0)

เอกสาร: เพิ่มตาราง query `page`/`pageSize`/`status`/`province` ของสอง endpoint ใน `API_CONTRACT.md`

## 2026-12-11 — Flutter: เรียกรถสไลด์ + คำขอของฉัน + timeline

ทำ:
- `frontend/lib/features/request/data/service_request_repository.dart`: model คำขอ + history, `create`, `fetchMine`, `fetchOne`, `cancel`, แปลงสถานะเป็นภาษาไทย
- `request_form_page.dart`: ฟอร์มเลือกประเภทรถ (รถยนต์/จักรยานยนต์), อาการ, สถานที่, จังหวัด, เบอร์ติดต่อ (ไม่บังคับ); error จาก API แสดงใต้ช่องจริง; ส่งสำเร็จแล้วเปิดหน้าสถานะต่อทันที
- `my_requests_page.dart`: รายการคำขอของฉัน (`GET /service-requests/mine?pageSize=20`), pull-to-refresh, ปุ่มสร้างคำขอ, empty state
- `request_detail_page.dart`: การ์ดสถานะปัจจุบัน (สีตามสถานะ), timeline จาก `history`, ข้อมูลคำขอ, ปุ่มยกเลิกพร้อมกล่องยืนยัน, ปุ่มรีเฟรช/ pull-to-refresh
- Home: ปุ่ม "เรียกรถสไลด์ / ช่างนอกสถานที่" และ "คำขอของฉัน"; `main.dart` สร้าง `ServiceRequestRepository` ส่งต่อ
- `shared/formatters.dart`: เพิ่ม `formatDateTime` (วว/ดด/ปปปป ชม:นาที)

ตรวจใน preview 8091 (100%):
- ฟอร์มแสดงถูก ทั้ง segmented รถยนต์/จักรยานยนต์ และช่องกรอก
- กดส่งโดยไม่กรอก → `POST /service-requests` 422 และขึ้นข้อความใต้ช่องอาการ/สถานที่/จังหวัด ตามฟิลด์
- สร้างคำขอด้วย API จริง (แล้วให้ร้านรับงาน + เปลี่ยนเป็น onTheWay) → `/mine` แสดงการ์ด "ช่างกำลังเดินทาง" → เปิดรายละเอียดเห็น timeline 3 ขั้นพร้อมเวลาและ note
- ลบคำขอทดสอบออกจาก Atlas แล้ว (remaining=0)
- `flutter analyze` มีแต่ info 14 รายการ, `flutter build web --release` ผ่าน

ข้อจำกัดของ preview: การพิมพ์ในช่องหลายบรรทัด (textarea) และการกดปุ่มแบบ OutlinedButton/TextButton ด้วย event สังเคราะห์ไม่ทำงาน จึงยังไม่ได้กดยืนยันยกเลิกในหน้าแอป (API ยกเลิกทดสอบแล้วในรอบก่อน)

## 2026-12-11 — รีวิวโค้ดหน้าเรียกรถสไลด์ (ลดซ้ำซ้อน)

ทำ:
- เพิ่ม `features/request/presentation/request_status.dart`: รวม `requestStatusText` และ `requestStatusColor` ไว้ที่เดียว
- ลบสำเนาที่ซ้ำ: `serviceRequestStatusText` + getter `statusText` ใน model และ `_statusColor` ที่อยู่ใน 2 หน้า
- `my_requests_page.dart`: รวม `_openForm`/`_openDetail` เป็น `_open(Widget)` ตัวเดียว (push แล้วโหลดใหม่)
- ตัดฟิลด์ที่ไม่มีใครใช้ใน model: `serviceCodes`, `shopId` (API ยังส่งมา แต่แอปไม่ใช้)
- แก้ lint `unnecessary_underscores`

ตรวจ: `flutter analyze` 14 รายการ (info ล้วน), `flutter build web --release` ผ่าน, preview เห็นรายการคำขอและ timeline หลังรีแฟกเตอร์ถูกต้อง, ลบคำขอทดสอบออกจาก Atlas แล้ว

## 2026-12-11 — Flutter: หน้าสำหรับอู่ (รับงาน + เปลี่ยนสถานะ)

ทำ:
- `service_request_repository.dart`: เพิ่ม `fetchAvailable`, `accept`, `changeStatus` (PUT /status) และรวมตัวแปลง list เป็น `_items()`
- `shop_requests_page.dart` (ใหม่): การ์ด "รอรับงาน" จาก `GET /service-requests/available` + ปุ่ม "รับงาน" (`POST /{id}/accept`, body `{}` ให้ API หา shop เอง) → ย้ายไปหมวด "งานที่อู่รับแล้ว"
- แตะการ์ดงานเพื่อเปิด bottom sheet เลือกสถานะถัดไป (accepted → onTheWay/arrived/completed/pending, onTheWay → arrived/pending, arrived → completed) พร้อม note ภาษาไทย; ปล่อยงานคืนระบบจะล้างออกจากรายการและโหลด available ใหม่
- Home: ปุ่ม "งานสำหรับอู่ / รับงาน" แสดงเฉพาะ role `shopOwner`

ตรวจใน preview 8091 (login เป็น somchai.shop):
- login สำเร็จ (พิมพ์อีเมล/รหัสผ่านได้เฉพาะช่องแรกที่โฟกัส — ต้องโฟกัสรหัสผ่านก่อนแล้วจึงอีเมล)
- หน้า Home แสดงปุ่มใหม่ + บทบาท "เจ้าของอู่ซ่อม"
- หน้า "งานสำหรับอู่" โหลด `GET /available?pageSize=20` 200 แสดงคำขอ pending
- กด "รับงาน" → `POST /{id}/accept` 200 → การ์ดย้ายไป "งานที่อู่รับแล้ว (1)" สถานะ "อู่รับงานแล้ว", available เหลือ 0
- แตะการ์ด → bottom sheet 4 ตัวเลือก → เลือก "ออกเดินทาง" → `PUT /{id}/status` 200 สถานะเปลี่ยนเป็น "ช่างกำลังเดินทาง"
- ลบคำขอทดสอบออกจาก Atlas แล้ว (remaining=0)
- `flutter analyze` 15 รายการ (info ล้วน), `flutter build web --release` ผ่าน

แก้บั๊กที่เจอ: ปุ่ม "รับงาน" ไม่แสดงใน release build เพราะ `Row` + `Spacer()` ใน Column — เปลี่ยนเป็น `Align(alignment: centerRight)` และแสดง spinner ผ่านข้อความปุ่มแทน

ต่อไป: WebSocket แจ้งสถานะเรียลไทม์

## 2026-12-11 — ขึ้น GitHub

ทำ:
- เพิ่ม `README.md` ที่ root: โครงสร้างโปรเจกต์, วิธีตั้งค่า MongoDB Atlas, ตัวแปร env ทั้งหมดของ backend (พร้อมค่าที่จำเป็นและค่าเริ่มต้น), วิธีรัน seed/API/Flutter, build web, บัญชีตัวอย่าง, ภาพรวม API
- เพิ่ม `.gitignore` ที่ root: กัน `.env`, `.env.local`, `frontend/build`, `.dart_tool`, `.idea`, `preview-*.png`, `.freebuff`
- `git init` + 2 commit บน branch `main` (147 ไฟล์) แล้ว push ขึ้น https://github.com/dietcokeandsushi/Project-D

ตรวจ: `git ls-remote` เห็น `refs/heads/main` ตรงกับ commit local, `git status` สะอาด, ไม่มีไฟล์ `.env`/`.env.local` ถูก track

## 2026-12-11 — แก้ race รับงานให้ atomic + endpoint งานของอู่

ทำ:
- backend: `ServiceRequestRepository.Accept` ใช้ `FindOneAndUpdate` ตัวเดียว filter `{_id, status: pending}` ตั้ง status=`accepted`, `shop_id`, `updated_at` และ `$push` history; ถ้าเงื่อนไขไม่ตรง ค้น `_id` อีกครั้งเพื่อแยก 404 (ไม่พบคำขอ) ออกจาก 422 "งานนี้มีอู่รับไปแล้ว" (ฟิลด์ `status`)
- เพิ่ม `domain.ErrAlreadyTaken`, usecase map เป็น validation 422; เช็ค `FindByID` ก่อนเรียก repository เพื่อ fail fast กับ id ที่ผิดรูปแบบ
- endpoint ใหม่ `GET /service-requests/shop-jobs` (shop resolve จาก `users.shop_id` ของผู้ใช้เอง; admin ที่ไม่มี shop ของตัวเองได้ลิสต์ว่าง; กรอง `status` ได้แบบ `/mine`)
- frontend: `fetchShopJobs()` ใน `service_request_repository.dart`; หน้า `shop_requests_page` โหลด available + shop-jobs คู่ขนาน (`Future.wait`) และ reload ทั้งคู่หลัง accept/เปลี่ยนสถานะแทนการแก้ลิสต์ใน memory

ตรวจ:
- ทดสอบ race จริงกับ Atlas ด้วยโปรแกรมชั่วคราว (ลบออกแล้ว): สร้างคำขอ → อู่ 2 แห่ง accept พร้อมกันได้ 200/422 เพียงผู้ชนะเดียว; loser retry ได้ 422 "งานนี้มีอู่รับไปแล้ว"; winner `shop-jobs` totalCount=1 เจองาน, loser totalCount=0; customer เรียก `shop-jobs` ได้ 403; ลบข้อมูลทดสอบออกจาก Atlas แล้ว
- `gofmt`, `go vet ./...`, `go build ./...` ผ่าน; `flutter analyze` เหลือแต่ info เดิม; `flutter build web --release` ผ่าน
- `gofmt`, `go vet ./...`, `go build ./...` ผ่าน; `flutter analyze` เหลือแต่ info เดิม; `flutter build web --release` ผ่าน
- อัปเดต `API_CONTRACT.md` (endpoint `shop-jobs` + กฎ accept แบบ atomic) และ `README.md`

## 2026-12-11 — เทสต์อัตโนมัติถาวร + CI บน GitHub (ข้อ 2)

ทำ:
- backend unit test (`service_request_usecase_test.go`): accept ชนะครั้งเดียวแล้วได้ 422 "งานนี้มีอู่รับไปแล้ว" (ฟิลด์ `status`), ลูกค้าได้ 403, ไม่พบคำขอได้ 404, `ShopJobs` เห็นเฉพาะงานอู่ตัวเอง + กรองสถานะได้, admin ไม่มี shop ได้ลิสต์ว่าง
- backend integration test (`service_request_repository_test.go`): กับ MongoDB จริง อู่ 2 แห่ง accept พร้อมกันได้ผู้ชนะเดียว 1/1, loser retry ยังแพ้, เอกสารมี accepted event เดียว, winner `List(ShopID)` ได้ 1 และ loser ได้ 0; ใช้ฐาน `vehicleassist_test` และลบข้อมูลทดสอบทิ้ง (ข้ามเทสต์เมื่อไม่มี `TEST_MONGODB_URI`)
- frontend test (`service_request_repository_test.dart`): `fetchShopJobs` เรียก `GET /service-requests/shop-jobs?pageSize=20` ถูก endpoint และ parse items ถูก, `accept` ส่ง `POST {}` ถูก endpoint, แพ้ race (422) ออกมาเป็น `ApiException` ฟิลด์ `status` (mock `http` + ช่องเก็บ token ในหน่วยความจำ)
- `.github/workflows/ci.yml`: ทุก push/PR รัน backend (gofmt check, vet, unit test, repository test กับ perpendicular MongoDB service `mongo:7`) และ frontend (`flutter pub get`, analyze, test version stable)

ตรวจ:
- `go test` usecase ผ่าน 5/5; repository test กับ Atlas ผ่าน (1.5s)
- `flutter test` ผ่าน 3/3
- รอผล CI run แรกบน GitHub หลัง push


## 2026-12-11 — หน้า "รถของฉัน" + โปรไฟล์ผู้ใช้ (ข้อ 3)

ทำ:
- frontend: เพิ่ม `VehicleRepository` (`frontend/lib/features/vehicle/data/vehicle_repository.dart`) เรียก API จริง `/vehicles` — `fetchMine` (GET, pageSize=50), `create` (POST), `update` (PUT `/:id`), `delete` (DELETE `/:id`); `VehicleItem.fromJson` แปลง camelCase ตรง contract, `title`/`subtitle`/`mileageText` สำหรับแสดงผล
- frontend: หน้า `MyVehiclesPage` — รายการรถของตัวเอง (ไอคอนแยก car/motorcycle, refresh ได้), ปุ่มเพิ่มรถ (FAB + ปุ่มใน empty state), แก้ไข/ลบรายคัน; ลบมี dialog ยืนยันและ snackbar หลังลบ
- frontend: หน้า `VehicleFormPage` (ใช้ร่วมเพิ่ม/แก้) — SegmentedButton เลือกประเภทรถ, validate ฝั่งเครื่อง (ยี่ห้อ/รุ่น/ปี/เลขไมล์), map error รายฟิลด์จาก 422 (`ApiException.fieldError`) ลงช่องที่ผิด
- frontend: หน้า `ProfilePage` (`GET /auth/me`) — แสดงชื่อ/อีเมล/เบอร์โทร/บทบาท/รหัสอู่ (เฉพาะเจ้าของอู่)/วันที่สมัคร + ปุ่มออกจากระบบ; เพิ่ม `UserProfile` และ `fetchProfile()` ใน `auth_repository.dart`
- frontend: wire ใน `main.dart` (สร้าง `VehicleRepository`) และ Home — ปุ่ม "รถของฉัน", ไอคอนโปรไฟล์ใน AppBar, และปุ่ม "คำขอของฉัน" กลับคืน (แก้ที่เผลอลบออกตอน wire ข้อ 3 ทำให้ `_openMyRequests` ไม่ถูกเรียก)
- ไม่แก้ backend: ใช้ API เดิมที่มีอยู่แล้ว (`/vehicles` CRUD + `GET /auth/me`)

ตรวจ:
- `flutter analyze --no-fatal-warnings --no-fatal-infos` ผ่าน (เหลือ info lint เดิม 18 รายการ, ไม่มี warning `_openMyRequests` unused) และ `flutter test` ผ่าน 3/3
- ทดสอบสัญญา API กับ backend + MongoDB โลคอลจริง (seed เข้า `vehicleassist_test`, API บน 8081): login customer ได้ token, `GET /auth/me` คืนโปรไฟล์, `POST /vehicles` ได้ 201, `GET /vehicles` เห็นรถที่สร้าง, `PUT /vehicles/:id` ได้ 200 และแก้ข้อมูลจริง, `DELETE` ได้ 204 และลิสต์ว่างหลังลบ (ลบข้อมูลทดสอบแล้ว)
- `flutter build web --release` ผ่าน และเปิด preview ให้ดู (หน้า Login โหลดขึ้น; การกรอก/คลิกผ่าน synthetic events ใน Flutter web ไม่ซิงก์เข้า controller จึงยืนยันหน้า Home/รถ/โปรไฟล์ด้วยภาพ Login + ผลทดสอบ API ข้างต้นแทน — ให้ผู้ใช้ลองพิมพ์ในเบราว์เซอร์จริง)

ต่อไป: ข้อ 4 หน้าจัดการร้านของอู่, ข้อ 5 polling ก่อน WebSocket

## 2026-12-11 — หน้าจัดการร้านของอู่ (ข้อ 4)

ทำ:
- backend: เพิ่ม `GET /api/v1/shops/mine` และ `PUT /api/v1/shops/mine` — ร้าน resolve จาก `owner_id` ของผู้ใช้ที่ล็อกอิน (ไม่รับ `shopId`/`ownerId` จาก client); ค้นด้วย `ShopRepository.FindByOwner`; ถ้ายังไม่มีร้านคืน `ErrShopMissing` → `404` "ยังไม่มีร้านของบัญชีนี้ กรุณาสร้างร้านก่อน" (RFC 7807); เฉพาะ `shopOwner`/`admin` (`customer` ได้ 403); `UpdateMine` ใช้ logic แก้ไขร้านเดียวกับ `Update` ผ่าน `applyShopUpdate` (validate ชื่อร้าน/เบอร์โทร/จังหวัดบังคับ, `queueStatus` ต้องเป็น available/busy/full, พิกัดอยู่ในช่วง)
- frontend: ขยาย `ShopRepository` — `fetchMine()` (`GET /shops/mine`), `updateMine()` (`PUT /shops/mine`), `createMine()` (`POST /shops`) พร้อม `shopBody` ตัวเดียว (trim + กรองบริการว่าง)
- frontend: หน้า `MyShopPage` — โหลดร้านของตัวเองจาก API แสดงชื่อ/ป้ายยืนยัน/ที่อยู่/เปิด-ปิด/สถานะคิว/รีวิว/รายละเอียด/เบอร์โทร/บริการ (chips) + pull-to-refresh; ถ้า `GET mine` ได้ 404 แสดงโหมดสร้างร้าน; ปุ่ม "แก้ไขข้อมูลร้าน"
- frontend: หน้า `MyShopFormPage` (ใช้ร่วมสร้าง/แก้ไข) — ชื่อร้าน, รายละเอียด, เบอร์โทร, ที่อยู่/ถนน, ตำบล, อำเภอ/เขต, จังหวัด, บริการ (คั่นด้วยจุลภาค), สวิตช์เปิดร้าน, SegmentedButton สถานะคิว (รับคิวได้/คิวแน่น/คิวเต็ม); validate ฝั่งเครื่อง (ชื่อ/เบอร์/จังหวัด) + map error รายฟิลด์จาก 422 ลงช่องที่ผิด; บันทึกสำเร็จกลับไปรีโหลดหน้าร้าน
- frontend: Home เพิ่มปุ่ม "ร้านของฉัน" แสดงเฉพาะบทบาท `shopOwner` ข้างปุ่มงานสำหรับอู่

ตรวจ:
- `gofmt`, `go vet ./...`, `go test ./...` ผ่าน; `flutter analyze --no-fatal-warnings --no-fatal-infos` ผ่าน (เหลือ info lint เดิม 19 รายการ), `flutter test` ผ่าน 3/3, `flutter build web --release` ผ่าน
- ทดสอบ API จริง (API โลคอล 8081 + MongoDB โลคอล): login `somchai.shop@vehicleassist.local` → `GET /shops/mine` 200 (อู่ช่างสมชาย การาจ), `PUT /shops/mine` แก้เบอร์เป็น `021234999` ได้ 200, `GET` กลับมาตรง, บัญชี `customer` เรียก `GET /shops/mine` ได้ 403
- เปิด preview ที่ `http://127.0.0.1:8091` ให้ดู: ล็อกอินเจ้าของอู่สำเร็จ เห็นปุ่ม "ร้านของฉัน" ใน Home, เปิดหน้า "ร้านของฉัน" เห็นข้อมูลร้านจาก API พร้อมเบอร์ที่แก้แล้ว, เปิดฟอร์มแก้ไขเห็นทุกช่องกรอกมีข้อมูลเดิมครบ (ชื่อ/รายละเอียด/เบอร์/ที่อยู่/ตำบล/อำเภอ/จังหวัด/บริการ/สวิตช์เปิดร้าน)

ต่อไป: ข้อ 5 polling ก่อน WebSocket

## 2026-12-11 — Polling รีเฟรชสถานะคำขออัตโนมัติ (ข้อ 5)

ทำ:
- เพิ่มคลาสกลาง `AutoRefresher` (`frontend/lib/shared/polling/auto_refresher.dart`): เรียก reload ทุก 15 วินาทีเมื่อหน้าเปิดอยู่และแอปอยู่หน้าจอ หยุดตอนแอปอยู่พื้นหลัง กลับมาหน้าจอแล้วรีเฟรชทันทีหนึ่งครั้ง ข้ามรอบที่รอบก่อนยังโหลดไม่เสร็จ หยุดถาวรใน `dispose` และมี `pause`/`resume` สำหรับหยุดชั่วคราว
- reload แบบเงียบ (`silent: true`) ใน 3 หน้า: "คำขอของฉัน" (`GET /service-requests/mine`), หน้างานอู่ (`GET /available` + `GET /shop-jobs` คู่ขนาน) และหน้ารายละเอียดคำขอ (`GET /service-requests/{id}`) — โหลดอยู่เบื้องหลัง ไม่เด้งหน้าโหลดซ้ำ และถ้าโหลดพลาดจะเก็บข้อมูลเดิมบนจอไว้ (รอบถัดไปหรือดึงรีเฟรชเองจะลองใหม่)
- หน้างานอู่อ่านค่า `busyId` ก่อนเริ่มโหลดเงียบ และหยุด polling ชั่วคราวขณะที่ bottom sheet เลือกสถานะเปิดอยู่ (กันสถานะเปลี่ยนใต้ชีตพอดี) แล้วกลับมาเดินต่อหลังปิดชีต
- เพิ่มแถบข้อความ `AutoRefreshHint` ใน `state_views.dart`: แสดง “อัปเดตล่าสุด HH:MM:SS น. · อัปเดตอัตโนมัติทุก 15 วินาที” บนหัวหน้ารายการและหน้ารายละเอียด
- ไม่แก้ backend: ใช้ endpoint เดิมทั้งหมด

ตรวจ:
- `flutter analyze --no-fatal-warnings --no-fatal-infos` ผ่าน (เหลือ info lint เดิม 19 รายการ), `flutter test` ผ่าน 3/3, `flutter build web --release` ผ่าน
- เปิด preview ที่ `http://127.0.0.1:8091` ให้ดู: ล็อกอินเจ้าของอู่แล้วเปิดหน้างานอู่ เห็นแถบ “อัปเดตล่าสุด 21:40:41 น. · อัปเดตอัตโนมัติทุก 15 วินาที” พร้อมหัวข้อ “งานที่อู่รับแล้ว (0)” และ “รอรับงาน (0)” จาก API จริง

ต่อไป: WebSocket แจ้งสถานะเรียลไทม์ (แทน polling)
## 2026-12-11 — WebSocket อัปเดตสถานะเรียลไทม์ (แทน polling)

ทำ:
- backend: เพิ่ม `domain.EventPublisher` + `ServiceRequestRealtimeEvent` และ `realtime.Hub` (`backend/src/infrastructure/realtime/hub.go`) เก็บการเชื่อมต่อที่เปิดอยู่และส่งอีเวนต์เฉพาะผู้ที่เกี่ยวข้อง — ลูกค้าเจ้าของคำขอ, admin, เจ้าของอู่เห็นทุกคำขอ `pending`, และอู่ที่รับงาน (resolve `shop_id` จากผู้ใช้ตอนเชื่อมต่อ) เห็นเฉพาะงานของร้านตัวเอง; client ที่ช้า (buffer เต็ม) จะพลาดอีเวนต์นั้นแทนการบล็อกผู้เขียน
- backend: `ServiceRequestUsecase` มี `SetPublisher` (ค่าเริ่มต้น `NullPublisher` ไม่กระทบเทสต์เดิม) และ publish `service_request.changed` หลัง `Create`/`Accept`/`ChangeStatus`/`Cancel` สำเร็จเท่านั้น โดยมีเฉพาะ ids + status (client โหลดข้อมูลจริงจาก REST เสมอ)
- backend: เพิ่ม `GET /api/v1/service-requests/events` (`service_request_ws_handler.go` + `websocket.go` เขียน RFC 6455 เอง ไม่เพิ่ม dependency ใหม่): browser ตั้ง header ตอนต่อ WebSocket ไม่ได้ จึงให้ client ส่ง token เป็นข้อความแรกหลังเชื่อมต่อแล้วตรวจด้วย `TokenManager` ก่อนส่ง `{"type":"connected"}`; ส่ง ping ทุก 30 วินาที; ผ่อน server timeout ไม่ให้ตัดการเชื่อมต่อยาว และแก้ `statusRecorder` ให้ส่งต่อ `http.Hijacker`/`Flusher` ไม่งั้น handshake จะ fail 500 ("hijack not supported")
- frontend: เพิ่ม package `web_socket` 1.0.1 และ `ServiceRequestSocket` (`frontend/lib/core/realtime/service_request_socket.dart`): ต่ออัตโนมัติ, ส่ง token เป็นข้อความแรก, ต่อใหม่ทุก 3 วินาทีเมื่อหลุด, หยุดเมื่อแอปอยู่พื้นหลังและต่อใหม่เมื่อกลับมา; แปลงที่อยู่จาก `AppConfig.apiBaseUrl` (http→ws / https→wss) ใน `app_config.dart`
- frontend: 3 หน้า (`MyRequestsPage`, `ShopRequestsPage`, `RequestDetailPage`) เปลี่ยนจาก `AutoRefresher` (polling 15 วินาที) เป็น WebSocket — รับ `service_request.changed` แล้ว silent reload ทันที, โหลดซ้ำหนึ่งครั้งตอนเพิ่ง (ต่อ) เชื่อมสำเร็จเพื่อเก็บงานที่พลาดระหว่างหลุด, หน้างานอู่หยุดรับขณะ bottom sheet เลือกสถานะเปิดอยู่; ลบ `frontend/lib/shared/polling/` ทิ้งและเปลี่ยน `AutoRefreshHint` เป็นข้อความ "อัปเดตทันทีเมื่อสถานะเปลี่ยน"

ตรวจ:
- `gofmt`, `go vet ./...`, `go test ./...` ผ่าน (เพิ่ม unit test ใหม่: hub ส่งเฉพาะคนที่เกี่ยวข้อง + accept-key ตามตัวอย่าง RFC 6455 + frame encoding); `flutter analyze --no-fatal-warnings --no-fatal-infos` ผ่าน (info 20 รายการ), `flutter test` ผ่าน 3/3, `flutter build web --release` ผ่าน
- ทดสอบ WebSocket จริงกับ API โลคอล 8081 + MongoDB โลคอลด้วย bun client: ล็อกอินลูกค้าและอู่ → ต่อ socket ทั้งคู่ได้ `connected` → สร้างคำขอได้ 201 และทั้งสองฝั่งได้รับ `service_request.changed` (pending) ทันที → อู่ accept ได้ 200 และทั้งสองฝั่งได้รับอีเวนต์ (accepted) ทันที
- เปิด preview ที่ `http://127.0.0.1:8091` ให้ดู: ล็อกอินเจ้าของอู่แล้วเปิดหน้างานอู่ เห็นแถบ "อัปเดตล่าสุด 21:59:54 น. · อัปเดตทันทีเมื่อสถานะเปลี่ยน" และงานที่รับแล้ว 2 รายการจาก API จริง
## 2026-12-11 — เปลี่ยน WebSocket เขียนเองเป็นไลบรารี coder/websocket

ทำ:
- backend: แทนโค้ด WebSocket ที่เขียนเอง (`websocket.go`: handshake RFC 6455, frame encode/decode, masking, ping/pong เอง) ด้วยไลบรารีที่ดูแลอยู่ `github.com/coder/websocket` v1.8.16 — ลบไฟล์ `websocket.go` และเทสต์เดิมของมันทิ้ง; `go.mod`/`go.sum` เพิ่มไลบรารีนี้ (dependency เดียวที่เพิ่ม)
- คงเดิมทุกอย่างที่ผู้ใช้เห็น: endpoint `GET /api/v1/service-requests/events`, การส่ง token เป็นข้อความแรกหลังเชื่อมต่อแล้วตรวจด้วย `TokenManager` (ได้ `connected` หรือ `auth.failed`), ข้อความอีเวนต์ `service_request.changed` โครงสร้างเดิม, ping ทุก 30 วินาที และ `realtime.Hub` เดิมไม่แตะต้อง
- handler เปลี่ยนเป็น `websocket.Accept`/`Conn.Read`/`Conn.Write`/`CloseRead` พร้อม deadline ต่อข้อความ 10 วินาที; ตั้ง `OriginPatterns` จาก `CORS_ORIGINS` (แปลง origin เต็มเป็น host pattern) เพราะค่าเริ่มต้นของไลบรารีอนุญาตเฉพาะ origin ที่เป็น host เดียวกัน — ถ้าไม่ตั้ง เบราว์เซอร์ preview (origin :8091 → API :8081) จะถูกปฏิเสธตอน handshake
- เพิ่มเทสต์ใหม่ `service_request_ws_handler_test.go` (httptest + ไลบรารีเดียวกันฝั่ง client): ลูกค้าได้ `connected` แล้วได้รับอีเวนต์ของตัวเอง, token ผิดได้ `auth.failed`, เจ้าของอู่เห็นเฉพาะงาน `pending`/งานที่ร้านตัวเองรับ ไม่เห็นงานของอู่ที่รับไปก่อนหน้า

ตรวจ:
- `gofmt`, `go vet ./...`, `go test ./...` ผ่านทุก package รวมเทสต์ handler ใหม่ 3 เคส และ `flutter test` ผ่าน 3/3 (frontend ไม่ได้แก้)
- ทดสอบจริงกับ API โลคอล 8081 + MongoDB โลคอลด้วย bun client: ล็อกอินลูกค้าและอู่ → ทั้งคู่ได้รับ `connected` → สร้างคำขอได้ 201 ทั้งสองฝั่งได้รับอีเวนต์ `pending` ทันที → อู่ accept ได้ 200 ทั้งสองฝั่งได้รับอีเวนต์ `accepted` ทันที; ทดสอบแยก: ต่อ WebSocket ด้วย header `Origin: http://127.0.0.1:8091` (เหมือนเบราว์เซอร์ preview) ต่อสำเร็จและได้รับ `connected`
## 2026-12-11 — เก็บ helper ใน WebSocket handler + เทสต์ถาวรเรื่อง origin เบราว์เซอร์

ทำ:
- backend: ลบ helper ที่ไม่จำเป็น 2 ตัวใน `service_request_ws_handler.go` — `ctxWrite` (คืน context เดิมตรง ๆ ใช้ครั้งเดียว) และ `acceptOptions()` (สร้าง `AcceptOptions` ที่มี field เดียว ให้ inline ที่จุดเรียก `websocket.Accept` แทน); พฤติกรรมเดิมทุกอย่างคงไว้ (endpoint, token เป็นข้อความแรก, hub, ping 30 วินาที, origin patterns จาก `CORS_ORIGINS`)
- backend: เพิ่มเทสต์ถาวร 3 เคสใน `service_request_ws_handler_test.go` — origin ที่อยู่ในรายการที่ตั้งค่า (จำลองหน้า preview คนละพอร์ต) ต่อได้และได้ `connected`; origin ที่ไม่อยู่ในรายการถูกปฏิเสธตอน handshake (403); `originHosts` แปลง origin เต็มเป็น host pattern และข้ามค่าที่ว่าง

ตรวจ:
- `gofmt`, `go vet ./...`, `go test ./...` ผ่านทุก package (handler 6/6 เคส รวม 3 เคสเดิมและ origin ใหม่ 3 เคส), `flutter test` ผ่าน 3/3
- ทดสอบจริงกับ API โลคอล 8081 อีกรอบหลังแก้: ลูกค้าและอู่ได้รับ `connected` → สร้างคำขอ 201 ทั้งสองฝั่งเห็น `pending` ทันที → อู่รับงาน 200 ทั้งสองฝั่งเห็น `accepted` ทันที; ต่อด้วย Origin ของเบราว์เซอร์ preview ต่อสำเร็จและได้ `connected`

## 2026-12-12 — เฟส 4: ใบเสนอราคา + อนุมัติการซ่อม + แนบรูป

ทำ:
- backend: เพิ่ม collection `service_quotes` (domain `ServiceQuote`/`QuoteItem`, `QuoteRepository` + mongo repository, index `idx_quote_request`) และ usecase `QuoteUsecase` — อู่ที่รับงานส่งใบเสนอราคาได้เมื่อสถานะ `accepted`/`onTheWay`/`arrived`, มี quote รออนุมัติได้ทีละใบ, ลูกค้าเจ้าของคำขออนุมัติ/ปฏิเสธได้, อนุมัติแล้ว quote ที่ยัง pending ตัวอื่นของคำขอเดียวกันถูกปฏิเสธอัตโนมัติ (atomic update เงื่อนไข `status=pending`), ทุกการเปลี่ยนส่งอีเวนต์ `service_request.changed` ผ่าน WebSocket เดิม
- backend: แนบรูปคำขอ — `POST /service-requests/{id}/images` (multipart ฟิลด์ `file`) ตรวจชนิดไฟล์จากไบต์จริง (jpg/png/webp), ไม่เกิน 5 MB และ 5 รูปต่อคำขอ; เก็บไฟล์ด้วย `infrastructure/storage.LocalImageStore` ในโฟลเดอร์ env `UPLOAD_DIR` (ค่าเริ่มต้น `./uploads`, gitignore) และเสิร์ฟที่ `GET /api/v1/uploads/{fileName}` (ชื่อไฟล์ต้องตรง pattern สุ่มเท่านั้น)
- backend: `ServiceRequest` มี `images[]` และ response คืน `{id,url,uploadedBy,at}`; `ServiceRequestUsecase.AttachImage` ตรวจสิทธิ์เจ้าของ/อู่ที่รับงาน, ปิดงานแล้วแนบไม่ได้
- backend: เทสต์ถาวร `quote_usecase_test.go` (สร้าง/อนุมัติ/ปฏิเสธ/สิทธิ์/แนบรูปผิดชนิด) — `go test ./...` ผ่านทุก package
- frontend: `ApiClient.postFile` (multipart), `AppConfig.mediaUrl`, โมเดล `ServiceQuoteItem`/`QuoteLine`/`ServiceRequestImage` + เมธอด `fetchQuotes`/`createQuote`/`decideQuote`/`uploadImage`
- frontend: หน้ารายละเอียดคำขอเพิ่มส่วน "รูปประกอบ" (แนบรูปด้วย `file_picker`, ปุ่มแสดงจำนวน n/5) และ "ใบเสนอราคา" (การ์ดยอดรวม รายการ หมายเหตุ สถานะ + ปุ่มอนุมัติ/ปฏิเสธเมื่อยังรอลูกค้า); หน้างานอู่เพิ่มเมนู "ส่งใบเสนอราคา" พร้อม dialog กรอกหลายรายการและคิดยอดรวมสด
- docs: อัปเดต `API_CONTRACT.md` หัวข้อ 11 (ใบเสนอราคา + รูปแนบ) และลบรายการที่ทำแล้วออกจากหัวข้อ 10

ตรวจ:
- backend: `gofmt`, `go vet ./...`, `go test ./...` ผ่านทุก package (เพิ่มเทสต์ quote 4 เคส + แนบรูป 1 เคส)
- frontend: `flutter analyze --no-fatal-warnings --no-fatal-infos` ไม่มี error (เหลือ info เดิม), `flutter test` ผ่าน 3/3, `flutter build web --release` ผ่าน
- ทดสอบจริงกับ API โลคอล 8081 + MongoDB โลคอล (`/tmp/phase4-test.js`, ทุกข้อผ่าน): อู่ส่งใบเสนอราคา 201 ยอด 1,800 → ส่งใบที่สองถูกบล็อก 422 → ลูกค้าเห็น 1 ใบสถานะ pending → ลูกค้าส่งใบเสนอราคาเองได้ 403 → อนุมัติ 200 → อนุมัติซ้ำ 422 → คำขอที่สองปฏิเสธ 200 → อู่พยายามอนุมัติเองได้ 403 → อัปโหลด PNG 200 แล้ว `GET /api/v1/uploads/...` คืน 200 `image/png` พร้อม CORS → อัปโหลด PDF ถูกปฏิเสธ 422
- เปิด preview 8091 ดูด้วยตา: หน้ารายละเอียดคำขอของลูกค้าแสดง "รูปประกอบ" พร้อมรูปที่แนบจริง (ปุ่ม "แนบรูป (1/5)") และการ์ดใบเสนอราคา 1,800 บาท (เปลี่ยนแบตเตอรี่ 1,500 + ค่าบริการ 300, หมายเหตุ, "ลูกค้าอนุมัติแล้ว"); หน้างานอู่มีเมนู "ส่งใบเสนอราคา" และ dialog กรอกหลายรายการพร้อมยอดรวม
- หมายเหตุ: ใน preview การพิมพ์/คลิกต้องยิง pointer event เองและ timer ถูก pause; ปุ่ม "แนบรูป" เปิด file dialog จริงจึงยังไม่ได้กดเลือกไฟล์ผ่าน preview (ยืนยันการอัปโหลดด้วย API แล้ว)
## 2026-12-13 — เฟส 5 (รีวิวร้าน + คะแนน)

ทำ (backend):
- collection ใหม่ `shop_reviews` (`shop_id`, `request_id`, `customer_id`, `customer_name`, `rating`, `comment`) + index `uniq_review_request` (unique) และ `idx_review_shop`
- `domain/review.go` (`ShopReview`, `IsValidRating`), `ReviewRepository` + `ShopRatingStore` ใน `domain/repositories.go`, `ErrReviewTaken` → 409
- `usecases/review_usecase.go`: รีวิวได้เฉพาะลูกค้าเจ้าของคำขอที่ `completed` เท่านั้น, 1 คำขอรีวิวได้ครั้ง, คะแนน 1–5, ความคิดเห็นไม่เกิน 500 ตัวอักษร; หลังบันทึกคำนวณ `ratingAverage`/`ratingCount` ใหม่จากรีวิวทั้งหมดแล้วเขียนลง `shops`
- `interface/handlers/review_handler.go` + routes: `POST|GET /service-requests/{id}/review`, `GET /shops/{id}/reviews` (สาธารณะ, `PagedResult`)
- `mongo/review_repository.go` (Create ตรวจ duplicate key → `ErrReviewTaken`), `NewShopRatingStore` + `SetRating` ใน `mongo/shop_repository.go`, wiring ใน `main.go`

ทำ (frontend):
- `shared/models/shop_review.dart`, `shared/widgets/rating_stars.dart`
- `ShopRepository.fetchReviews` (`/shops/{id}/reviews`), `ServiceRequestRepository.fetchReview` (404 → null) และ `createReview`
- หน้าอู่: ส่วน "รีวิวจากลูกค้า" แสดงดาว ชื่อ วันที่ ความคิดเห็น + ปุ่ม "ดูรีวิวเพิ่ม (แสดง/ทั้งหมด)"; ถ้าไม่มีรีวิวขึ้น "ยังไม่มีรีวิวที่เขียนผ่านแอป"
- หน้าสถานะคำขอ: เมื่อ `completed` มีส่วน "รีวิวอู่" — ถ้ามีรีวิวแล้วแสดงดาว + ความคิดเห็น, ถ้ายังไม่มีมีปุ่ม "ให้คะแนนอู่" เปิดไดอะล็อกเลือก 1–5 ดาว + ความคิดเห็น (ไม่บังคับ)

ตรวจ:
- `gofmt -l .` ไม่มีไฟล์, `go vet ./...` ผ่าน, `go test ./...` ผ่าน (เพิ่ม `review_usecase_test.go` 4 เคส: สร้างรีวิวแล้วอัปเดตคะแนนร้าน, ค่าเฉลี่ยหลายรีวิว 4.5/2, สิทธิ์/สถานะ, คะแนนนอกร่าง)
- `flutter analyze` 21 issues (info เดิม ไม่มี error), `flutter test` 3/3, `flutter build web --release` ผ่าน
- ทดสอบ API จริง 8081 + MongoDB โลคัล (`/tmp/phase5-test.js`): รีวิว 201, รีวิวซ้ำ 422 `requestId`, คะแนน 6 → 422 `rating`, คำขอที่ยังไม่เสร็จ 422, อู่สร้างรีวิว 403, GET รีวิวของคำขอ 200 (ลูกค้า/อู่ที่รับงาน/admin), GET `/shops/{id}/reviews` มีรีวิวใหม่, `ratingAverage` เปลี่ยนตามรีวิว (5 → 4.33 → 4.0), comment ถูก trim, ยังไม่มีรีวิว → 404
- preview 8091: หน้าอู่ "อู่ช่างสมชาย การาจ" แสดง "รีวิวจากลูกค้า · ในแอป 4 รีวิว" พร้อมการ์ดรีวิว 4 ใบ (ดาว/ชื่อ/วันที่/ข้อความ) และการ์ดสรุปร้าน 4.0 (4 รีวิว); หน้าสถานะคำขอที่ซ่อมเสร็จแสดงส่วน "รีวิวอู่" + ปุ่ม "ให้คะแนนอู่"

หมายเหตุ:
- คะแนนร้านที่ seed ไว้ (เช่น 4.8 / 63 รีวิว) เป็นค่าตั้งต้น; เมื่อมีรีวิวจริงครั้งแรก ระบบจะคำนวณใหม่จากรีวิวจริงทั้งหมด (จำนวนจึงลดลงเหลือเท่ารีวิวจริง) — ตั้งใจให้คะแนนมาจากผู้ใช้บริการจริงเท่านั้น
- ไดอะล็อกให้คะแนนยังไม่ได้เห็นใน preview: หน้าถูกพัก (paused) ทำให้แอนิเมชันของไดอะล็อกไม่เล่นและภาพนิ่งไม่แสดง; การบันทึกรีวิวตรวจด้วย API จริงแทน
## 2026-12-13 — เฟส 6 (ประวัติการซ่อม + แจ้งเตือนบำรุงรักษา)

ทำ (backend):
- `GET /api/v1/repair-history` — งานที่ `completed` ของลูกค้า, กรอง `vehicleId` ได้, แบ่งหน้าด้วย `page`/`pageSize`; แต่ละรายการมีชื่ออู่, ยอดใบเสนอราคาที่ `accepted`, รีวิว, `completedAt` (จาก history) และรหัสบริการ
- `GET /api/v1/maintenance-reminders` — แจ้งเตือนต่อรถแต่ละคัน: `OIL_CHANGE` ทุก 6 เดือน, `ANNUAL_CHECK` ทุก 12 เดือน นับจากงานที่เสร็จล่าสุด; สถานะ `overdue` / `dueSoon` (≤14 วัน) / `upcoming` / `noHistory` (รถยังไม่มีงานเสร็จ → `CHECK_UP`)
- `domain/maintenance.go` (ตารางรอบบำรุงรักษา + สถานะ), `ServiceRequestFilter.VehicleID` + Mongo filter, `usecases/history_usecase.go`, `interface/handlers/history_handler.go`, routes + wiring; role อื่นได้ `403`
- ยิง API จริง: ประวัติแสดงชื่ออู่/ยอด 1,500 บาท/รีวิว 4 ดาว/รหัส `BRAKE_PAD_REPLACE`, กรองตามรถได้, รถไม่มีงานได้ `noHistory`, shopOwner ได้ 403

ทำ (frontend):
- `features/history/data/history_repository.dart` (`RepairHistoryItem`, `MaintenanceReminder`, `RepairHistoryPage`, `fetchHistory`, `fetchReminders`)
- `features/history/presentation/history_page.dart` — ส่วน "แจ้งเตือนบำรุงรักษา" (สีตามความเร่งด่วน) และ "ประวัติการซ่อม" (ดาว, ยอดเงิน, ความคิดเห็น, โหลดเพิ่ม); แตะรายการเพื่อเปิดหน้าสถานะคำขอเดิม
- หน้า Home: เพิ่มปุ่ม "ประวัติการซ่อม / แจ้งเตือน"; `main.dart` สร้าง `HistoryRepository` ส่งต่อให้ `HomePage`

ตรวจ:
- `gofmt` เรียบร้อย, `go vet ./...`, `go test ./...` ผ่าน (เพิ่ม `history_usecase_test.go`: ประวัติเฉพาะงานเสร็จ+ยอดใบเสนอราคา+รีวิว, สิทธิ์ shopOwner 403, สถานะ overdue/upcoming/noHistory ตามวัน, dueSoon ภายใน 14 วัน)
- `flutter analyze` 22 issues (info เดิม ไม่มี error), `flutter test` 3/3, `flutter build web --release` ผ่าน
- ทดสอบ API จริง 8081 + MongoDB โลคัล (`/tmp/phase6-test.js`) ผ่านครบ 27 ข้อ: ประวัติ 200 พร้อมข้อมูลครบ, กรองตามรถ, รถไม่มีงาน totalCount 0, แจ้งเตือน 2 รายการต่อรถ, รถไม่มีประวัติได้ `noHistory`, shopOwner 403, ไม่มี token 401
- preview 8091: หน้า "ประวัติการซ่อม" แสดง Honda Wave "ยังไม่มีประวัติซ่อม แนะนำให้ตรวจสภาพรถ", Toyota Yaris 2 แจ้งเตือน ("อีก 181 วัน / อีก 364 วันถึงกำหนด" พร้อมวันที่), และรายการประวัติ (อู่ช่างสมชาย การาจ, 13/12/2026 19:11, 4 ดาว, 1,500 บาท, ความคิดเห็น)

หมายเหตุ:
- ฟอร์มสร้างคำขอยังไม่ส่ง `serviceCodes` และ `vehicleId` จากแอป จึงแสดงยอด/รหัสบริการเฉพาะคำขอที่ส่งข้อมูลนี้มาทาง API; แจ้งเตือนยังใช้ได้เพราะคิดจากวันที่งานเสร็จ
- ยังไม่มีปุ่มปิด/เลื่อนแจ้งเตือน (ตั้งใจตามขอบเขตเฟสนี้)
## 2026-12-13 — ฟอร์มคำขอส่ง vehicleId และ serviceCodes

ทำ:
- `ServiceRequestRepository.create` รับ `vehicleId` และ `serviceCodes` เพิ่ม (ไม่ส่งเมื่อว่าง)
- `RequestFormPage` โหลดรถของฉันและรายการบริการตามประเภทรถ, มีdropdown "รถของฉัน (ไม่บังคับ)" และชิป "บริการที่ต้องการ (ไม่บังคับ)" (เลือกได้ไม่เกิน 15)
  - เลือกรถแล้วตั้งประเภทรถตามรถคันนั้น และโหลดบริการใหม่; เปลี่ยนประเภทรถแล้วล้างรหัสที่เลือกและรถที่ไม่ตรงประเภท
  - error ฟิลด์ `vehicleId` จาก API แสดงใต้ช่องเลือกรถ
- `MyRequestsPage` และหน้า Home ส่ง `VehicleRepository` + `EstimateRepository` ต่อให้ฟอร์ม
- `API_CONTRACT.md`: ระบุว่าฟอร์มแอปส่ง `vehicleId`/`serviceCodes`
- เทสต์ใหม่ใน `test/service_request_repository_test.dart`: body มี `vehicleId`/`serviceCodes` เมื่อเลือก และไม่มีเมื่อเว้นว่าง

ตรวจ:
- `flutter analyze` 22 issues (info เดิม ไม่มี error), `flutter test` 5/5, `flutter build web --release` ผ่าน, `go vet ./...` + `go test ./...` ผ่าน
- ทดสอบ API จริง (`/tmp/phase6b-test.js`) ผ่านครบ 11 ข้อ: สร้างคำขอพร้อม `vehicleId` + `serviceCodes` ได้ 201 และเก็บค่าครบ, รหัสบริการผิด → 422 `serviceCodes`, รถของคนอื่น → 403, รถไม่มีจริง → 422 `vehicleId`, after complete ประวัติผูกกับรถ (ยอด 2,200) และแจ้งเตือนเริ่มนับจากงานนี้
- preview 8091: ฟอร์มแสดง "รถของฉัน (ไม่บังคับ)" พร้อม dropdown ที่เปิดดูรายการรถได้จริง, ส่วน "บริการที่ต้องการ" แสดงชิปครบบริการ และกดเลือกชิปได้ (ขึ้นเครื่องหมายถูก)
## 2026-12-13 — ปรับหน้าตาตาม MotoAuto Design System

ที่มา: ไฟล์ `motoauto_design_system.md`, `motoauto_mobile.html`, `motoauto_desktop.html` จากผู้ใช้

ทำ:
- ฟอนต์: เปลี่ยนจาก Sarabun เป็น **IBM Plex Sans Thai** (400/500/600/700) และเพิ่ม **IBM Plex Mono** (400/500) สำหรับป้ายทะเบียน/ตัวเลข; ฝังในแอปและโหลดก่อน `runApp`
- `app_theme.dart` เขียนใหม่ตาม token ของดีไซน์: terracotta `#781F00` เป็นสีหลัก, `#9A3412` เป็น primary container, olive `#456818` สำหรับสถานะดี, cobalt `#004172` สำหรับข้อมูล, พื้นหลังอุ่น `#FFF8F6`, การ์ดขาว `#FFFFFF`, เส้นขอบ `#DEC0B7`, ตัวอักษร `#241916` / `#57423C`
- เพิ่ม `AppRadius` (8/12/20/28/pill) และปรับ `AppSpacing` เป็น 4/8/16/20/24/32 (page margin 20)
- component theme: ปุ่ม Filled/Outlined/Text เป็นทรงแคปซูล สูง 48, ชิปทรงแคปซูล, input มุม 12 พื้นขาว, dialog/การ์ดมุม 20, snackbar ลอยมุม 12
- หน้า Home ปรับตาม mock: การ์ดฉุกเฉินสี terracotta ("รถเสียกลางทาง? เรียกช่างทันที" + ปุ่ม "ส่งพิกัดเรียกช่างฉุกเฉิน"), ปุ่มลัด 3 ปุ่ม (รถของฉัน / คำขอของฉัน / ประวัติซ่อม), การ์ด "รถที่เลือกใช้งาน" แสดงเลขไมล์ + แจ้งเตือนถัดไป (สีส้มแดงเมื่อใกล้/เลยกำหนด) และใช้ `IBM Plex Mono` กับป้ายทะเบียน
- เปลี่ยนมุมการ์ดจาก 16 เป็น `AppRadius.card` (20) ทั้งแอป

ตรวจ:
- `flutter analyze` 22 issues (info เดิม ไม่มี error/warning), `flutter test` 5/5, `flutter build web --release` ผ่าน
- preview 8091: หน้า Home แสดงพื้นหลังอุ่น การ์ดฉุกเฉิน terracotta ปุ่มแคปซูล การ์ดรถ Mazda 2 (ป้ายทะเบียน mono, ป้าย "อีก 181 วันถึงกำหนด" สีเขียวมะกอก, เลขไมล์ 64,000 กม., กำหนด 13/06/2027) และชิปอาการ/ตัวกรอง/รายการอู่ใช้ชุดสีใหม่

หมายเหตุ:
- ยังไม่ได้ทำ bottom navigation 4 แท็บ (หน้าหลัก / ค้นหาอู่ / บันทึกซ่อม / โปรไฟล์) ตาม mock และยังไม่ได้ทำเลย์เอาต์เดสก์ท็อป (sidebar) — หน้าในแอปใช้ธีมใหม่ทั้งหมดแล้ว
- หน้า Home แสดงรถคันแรกจาก "รถของฉัน" (ไม่มีตัวสลับคันรถ)
## 2026-12-13 — แยกหน้าหลักเป็นแท็บ (ลดความยาวหน้าเดียว)

ทำ:
- เพิ่ม `MainShell` (`frontend/lib/features/shell/presentation/main_shell.dart`) มี 4 แท็บ: หน้าหลัก / อู่ซ่อม / ประวัติ / โปรไฟล์ ใช้ `NavigationBar` บนมือถือ และ `NavigationRail` เมื่อหน้าจอกว้าง 900px ขึ้นไป แต่ละแท็บถูกสร้างครั้งแรกที่เปิด (lazy) จึงไม่ยิง API ของทุกแท็บพร้อมกัน
- สร้างหน้าใหม่ `ShopListPage` (`frontend/lib/features/shop/presentation/shop_list_page.dart`): ย้ายช่องค้นหา ตัวกรองจังหวัด/คิว/เปิด-ปิด รายการอู่ และปุ่มโหลดเพิ่ม จากหน้า Home มาที่นี่ พร้อม pull-to-refresh
- ย้าย `_ShopCard` ออกมาเป็น `ShopCard` (`frontend/lib/features/shop/presentation/shop_card.dart`) ใช้ร่วมกันทั้งหน้า Home และหน้ารายการอู่
- หน้า Home เหลือ: การ์ดฉุกเฉิน, ปุ่มลัด 3 ปุ่ม (ปุ่มประวัติซ่อมสลับไปแท็บประวัติ), การ์ดรถ + แจ้งเตือน, บล็อกสำหรับเจ้าของอู่, วิเคราะห์อาการ, ราคากลางงานซ่อม และบล็อก "อู่แนะนำ" 3 ร้านพร้อมปุ่ม "ดูทั้งหมด" ที่สลับไปแท็บอู่ซ่อม
- แท็บประวัติใช้ `HistoryPage` เดิม และแท็บโปรไฟล์ใช้ `ProfilePage` เดิม (มีปุ่มออกจากระบบอยู่แล้ว) จึงเอาปุ่มโปรไฟล์/ออกจากระบบออกจาก AppBar ของ Home

ตรวจ:
- `flutter analyze` 25 issues (info เดิม ไม่มี error/warning), `flutter test` 5/5, `flutter build web --release` ผ่าน
- เปิด preview 8091: หน้า Home มีแถบแท็บล่าง 4 เมนู, แท็บอู่ซ่อมแสดงช่องค้นหา + ตัวกรอง + "พบ 13 อู่" + การ์ดร้าน, แท็บประวัติแสดงแจ้งเตือนบำรุงรักษา, แท็บโปรไฟล์แสดงข้อมูลผู้ใช้และปุ่มออกจากระบบ
- การสลับแท็บด้วยการกดจริงใน preview ทำไม่ได้ เพราะ Flutter semantics ไม่เปิด (ข้อจำกัดเดิม) จึงตรวจแต่ละแท็บโดยตั้งค่าแท็บเริ่มต้นแล้ว build ดูทีละแท็บ
## 2026-12-13 — ตรวจหน้าจออื่นหลังเปลี่ยนธีม + แก้จุดที่เพี้ยน

ตรวจด้วยการเปิดแต่ละหน้าตรง ๆ ใน preview (ชั่วคราวเพิ่ม `?p=<ชื่อหน้า>` แล้วลบออกหลังตรวจ):
หน้าร้าน, รายละเอียดคำขอ, ฟอร์มสร้างคำขอ, รถของฉัน, ฟอร์มเพิ่มรถ, คำขอของฉัน, งานสำหรับอู่, ร้านของฉัน, วิเคราะห์อาการ, ราคากลางงานซ่อม, เข้าสู่ระบบ

แก้:
- ปุ่มเลือกประเภทยานพาหนะ (รถยนต์ / จักรยานยนต์) ใน Diagnose, ฟอร์มสร้างคำขอ, ฟอร์มเพิ่มรถ, ราคากลาง และหน้าร้าน ยังเป็นสีเขียวมะนาวจาก Material default ซึ่งขัดกับธีม → เพิ่ม `segmentedButtonTheme` ใน `app_theme.dart` ให้ส่วนที่เลือกเป็นพื้น `#FFE9E4` ตัวอักษร/ไอคอน terracotta และขอบมนทรงแคปซูล
- หน้าเข้าสู่ระบบ: กล่องโลโก้รถถูกยืดเต็มความกว้างเพราะ `Column` ใช้ `crossAxisAlignment.stretch` → ครอบด้วย `Align` ให้เป็นสี่เหลี่ยมมน 56x56 ตามที่ออกแบบ

ตรวจแล้วไม่พบปัญหาเรื่องฟอนต์ สีอ่านง่าย หรือข้อความล้นในหน้าอื่น — การ์ดทุกหน้าใช้มุม 20, ปุ่มเป็นแคปซูล, ตัวเลข/ทะเบียนใช้ IBM Plex Mono

ตรวจซ้ำ: `flutter analyze` 25 issues (info เดิม ไม่มี error/warning), `flutter test` 5/5, `flutter build web --release` ผ่าน และเปิดหน้า Home ตามปกติได้หลังถอดโค้ดชั่วคราวออก
## 2026-12-13 — เตรียม deploy + ย้ายชุดทดสอบ API เข้าเรโป + CI

Deploy:
- `backend/Dockerfile` (multi-stage, alpine, รันด้วย user `app`, มีทั้ง `/app/api` และ `/app/seed`, volume `/app/uploads`) และ `backend/.dockerignore`
- `frontend/Dockerfile` (build ด้วย `ghcr.io/cirruslabs/flutter:stable`, รับ `API_BASE_URL` เป็น build arg, เสิร์ฟด้วย nginx) + `frontend/nginx.conf` (SPA fallback, cache assets, gzip) + `frontend/.dockerignore`
- `docker-compose.yml` สำหรับทดสอบทั้งระบบในเครื่อง: mongo + api (8080) + web (8088) พร้อมโวลุ่มข้อมูลและรูป
- API เดิม bind `127.0.0.1` ตายตัว จึงเพิ่ม `APP_HOST` ใน config (ค่าเริ่มต้น `127.0.0.1`, Dockerfile/compose ตั้ง `0.0.0.0`) และให้ `cmd/api` ใช้ค่านี้
- `backend/.env.example` เพิ่ม `APP_HOST` และ `UPLOAD_DIR`
- `docs/DEPLOY.md`: วิธีตั้ง MongoDB Atlas, ตัวแปรที่ต้องตั้ง, ทางเลือก Render/Railway/Fly.io/VPS, การ seed ครั้งแรก, เช็กลิสต์หลัง deploy (health, รูปในโวลุ่ม, WebSocket wss)
- `README.md`: อัปเดตตาราง env, หัวข้อทดสอบ, deploy, รายการ endpoint (ใบเสนอราคา/รีวิว/ประวัติ/WebSocket), ฟอนต์

ทดสอบ API + CI:
- ย้ายสคริปต์ทดสอบจาก `/tmp` เข้า `backend/tests/api/` เป็น `client.mjs` (helper ร่วม), `01-quotes.mjs`, `02-reviews.mjs`, `03-history.mjs`, `04-request-form.mjs` และ `run.mjs` (รันทุกชุดตามลำดับ, ใช้ `API_BASE_URL` จาก env)
- `.github/workflows/ci.yml` เพิ่มงาน `api` (MongoDB service, seed, build+start API, รอ health, รัน `node tests/api/run.mjs`) และงาน `docker` (build อิมเมจ API + `docker compose config -q`) พร้อมเพิ่ม `flutter build web` ในงาน frontend
- แก้เทสต์ `02-reviews`: เดิมนับ `ratingCount` จากร้าน ซึ่ง seed ใส่คะแนนตัวอย่างไว้ (38) ทำให้รอบแรกบนฐานข้อมูลใหม่ล้มเหลว → เปลี่ยนไปนับจำนวนรีวิวจริงจาก `GET /shops/{id}/reviews` แทน

ตรวจ:
- รันชุดทดสอบใหม่กับ MongoDB ฐานข้อมูลสด (`vehicleassist_ci2`) ผ่านทั้ง 4 ชุด (ALL SUITES PASS) และรันซ้ำผ่านอีกครั้ง
- `gofmt -l`, `go vet ./...`, `go test ./...` ผ่าน
- ยังตรวจ Docker build ไม่ได้ เพราะเครื่องนี้ไม่มี Docker — ให้ CI งาน `docker` เป็นตัวยืนยัน

CI รอบแรกบน main (`fd5c03c`) + แก้:
- งาน `docker` เพิ่มขั้น `Build the web image`: `docker build -t vehicle-assist-web --build-arg API_BASE_URL=... frontend`
- รอบแรกงาน `docker` ล้มที่ขั้นนี้: `ghcr.io/cirruslabs/flutter:stable` ให้ Dart 3.12.0 แต่ `pubspec.yaml` ต้องการ `sdk: ^3.14.3` → `flutter pub get` ล้ม
- แก้ `frontend/Dockerfile`: เลิกใช้แท็ก `stable` ที่ค้าง เปลี่ยนเป็นติดตั้ง Flutter จากไฟล์ release ทางการ (`debian:bookworm-slim` + `ARG FLUTTER_VERSION=3.50.3` ให้ตรงกับเครื่อง dev)
- push `6efd3a4` แล้ว CI รอบสองผ่านทั้ง 4 งาน (`backend`, `api`, `frontend`, `docker` รวม build ทั้งอิมเมจ API และเว็บ)

เตรียม deploy จริงด้วย docker-compose + Atlas:
- `docker-compose.yml`: เอา service `mongo` ในเครื่องออก (ใช้ Atlas ตาม `docs/DEPLOY.md`), บังคับตั้ง `MONGODB_URI`, `JWT_SECRET`, `CORS_ORIGINS`, `API_BASE_URL` (ใช้ `${VAR:?}` ให้หยุดทันทีถ้าลืมตั้ง), เพิ่ม `API_PORT`/`WEB_PORT` เป็นตัวแปร
- เพิ่ม `deploy.env.example` (ต้นแบบไฟล์ `.env` ที่รากเรโป) และสร้าง `.env` ในเครื่องพร้อม `JWT_SECRET` สุ่มใหม่แล้ว (ไม่ถูกคอมมิต)
- `.github/workflows/ci.yml`: ขั้น `docker compose config -q` ใส่ env ตัวอย่าง เพราะ compose บังคับตัวแปรแล้ว
- `docs/DEPLOY.md` ข้อ 4 (VPS) เขียนคำสั่งจริงครบ: ติดตั้ง Docker, clone, `cp deploy.env.example .env`, `up -d --build`, `exec api /app/seed`, `curl health` + หมายเหตุ HTTPS/พอร์ต; ข้อ 6 เปลี่ยนเป็นทดสอบชุด compose กับฐานข้อมูลทดสอบบน Atlas
- `README.md` หัวข้อ deploy ใช้ `deploy.env.example`

ทางเลือกเซิร์ฟเวอร์ฟรี (ARM):
- Flutter ไม่มี SDK สำหรับ Linux ARM (`flutter_linux_arm64_*` ตอบ 404) อิมเมจเว็บจึง build บน VM ARM ฟรีไม่ได้
- เพิ่ม `docker-compose.arm.yml`: API build จาก `backend/Dockerfile` (มีอิมเมจ Go ARM) + เว็บใช้ `nginx:1.27-alpine` แบบ multi-arch แล้ว mount `frontend/build/web`
- `.github/workflows/ci.yml` ตรวจ compose ทั้งสองไฟล์
- `docs/DEPLOY.md` เพิ่มข้อ 4.1 Oracle Cloud Always Free (2 OCPU/12 GB ARM): ขั้นตอนสร้าง VM, เปิดพอร์ต, build เว็บบนเครื่องตัวเอง + scp, คำสั่ง compose

## 2026-12-13 — เทียบ Render กับทางเลือกฟรีอื่น

ทำ:
- ตรวจข้อจำกัด Render แผนฟรีจาก docs.free ของ Render: web service 512 MB / 0.1 CPU, 750 ชั่วโมง/เดือน, หลับเมื่อไม่มีคนใช้ 15 นาที, **ไม่มีดิสก์ถาวร** (Static Site ฟรี)
- แก้ `docs/DEPLOY.md` ข้อ 3 จากเดิมที่บอกให้ Add Disk บนแผนฟรี (ทำไม่ได้) เป็นตารางข้อจำกัดจริง + เตือนว่ารูปที่อัปโหลดจะหาย
- คำสั่ง build เว็บของ Static Site เดิมใช้ `cd frontend && flutter build web` ทั้งที่เครื่อง build ไม่มี Flutter → เพิ่มคำสั่งติดตั้ง Flutter SDK ก่อน build และกำกับว่ายังไม่ได้ทดสอบบน Render
- ข้อ 4.1 เปลี่ยนหัวข้อเป็นตัวเลือกที่เหมาะกับแอปนี้ที่สุด (Oracle Always Free: ไม่หลับ มีโวลุ่ม มี compose ครบ)

ทางเลือกที่เทียบ (ธ.ค. 2026):
- Render ฟรี: ง่ายสุด, API จาก Dockerfile ได้, แต่หลับ 15 นาที + รูปหาย; จะให้รูปอยู่ต้อง Starter $7/เดือน
- Oracle Cloud Always Free: 2 OCPU / 12 GB ARM ฟรีถาวร, compose + โวลุ่มครบ, ต้องดูแลเครื่องเอง, ต้องใช้ SSH key + เปิดพอร์ต
- Northflank Sandbox: $20 เครดิต/เดือน, always on, 2 services, ต้องใส่บัตร
- Google Cloud Run / Azure Container Apps: ฟรีตามโควตารายเดือน แต่ต้องมีบัตรและไม่เก็บไฟล์บนดิสก์
- Fly.io Free: $5/เดือน หลังใส่บัตร, volume ได้; Koyeb ฟรี: 1 service, ต้องมีบัตร ($29 hold), ไม่มี volume

ตรวจ:
- อ่านไฟล์ `docs/DEPLOY.md` ยืนยันข้อความใหม่ทั้ง 3 จุด
- ยังไม่ได้ทดสอบ deploy บนผู้ให้บริการใด ๆ (ยังไม่มีบัญชีและค่า Atlas)

## 2026-12-13 — สคริปต์ deploy คำสั่งเดียวสำหรับ Oracle VM

ทำ:
- เพิ่ม `scripts/deploy-oracle.sh`: build เว็บด้วย `API_BASE_URL` ของจริง → ติดตั้ง Docker/git บน VM → clone/อัปเดตเรโป → อัปโหลด `frontend/build/web` (tar ผ่าน ssh) → เขียน `.env` พร้อม `JWT_SECRET` สุ่ม (ไม่ทับของเดิมถ้าไม่ใส่ `--rewrite-env`) → `docker compose -f docker-compose.arm.yml up -d --build` → รอ health 2 นาที → seed → เรียก health/หน้าเว็บจากเครื่องผู้ใช้
- ออปชัน: `--user`, `--key`, `--api-port`, `--web-port`, `--api-base-url`, `--dir`, `--repo`, `--branch`, `--skip-build`, `--skip-seed`, `--rewrite-env`
- ถ้าผู้ใช้ SSH ยังไม่อยู่ในกลุ่ม docker สคริปต์จะเรียก docker ด้วยสิทธิ์ผู้ดูแลเครื่องให้เอง; ตั้ง timeout และรับ host key ใหม่ให้ ssh
- `docs/DEPLOY.md` ข้อ 4.1 เปลี่ยนขั้น 4–6 จากคำสั่ง manual หลายบรรทัดเป็นคำสั่งเดียว + ตารางว่าสคริปต์ทำอะไร + ตารางออปชัน

ตรวจ:
- `bash -n scripts/deploy-oracle.sh` ผ่าน และ `bash -n` ของ remote heredoc ทั้ง 5 ก้อนผ่าน
- `--help` แสดงถูก, รันเปล่า ๆ ออกด้วย code 1 พร้อมข้อความ "missing --host"
- ยังไม่ได้รันกับ VM จริง (ไม่มี IP/ค่า Atlas) — ขั้นที่แตะ ssh/docker/Atlas จึงยังไม่ถูกทดสอบ

## 2026-12-13 — เปลี่ยนแผนกลับไปใช้ Render (ช่วงทดลอง)

ทำ:
- ตัดสินใจใช้ Render เป็นทางหลัก เพราะยังอยู่ในช่วงทดลอง: deploy จาก GitHub ทุกครั้งที่ push, ไม่ต้องดูแลเครื่อง, ฟรีจริง (750 ชม./เดือน)
- เพิ่ม `render.yaml` เป็น Blueprint: service `vehicle-assist-api` (runtime docker, `backend/Dockerfile`, health `/api/v1/health`, plan free, region singapore) + `vehicle-assist-web` (runtime static, build เว็บด้วย Flutter 3.50.3 ที่ดาวน์โหลดในคำสั่ง build, publish `frontend/build/web`, rewrite `/*` → `/index.html`)
- ค่าลับไม่อยู่ใน git: `MONGODB_URI`/`CORS_ORIGINS` เป็น `sync: false` (Render ถามตอน Apply), `JWT_SECRET` เป็น `generateValue: true`
- เขียน `docs/DEPLOY.md` ใหม่: ข้อ 3 = Render (ตารางข้อจำกัดแผนฟรี, 3.1 ใช้ Blueprint, 3.2 ทำมือ, หมายเหตุ) ; ข้อ 4 = ทางเลือก (4.1 Oracle Always Free + สคริปต์เดิม, 4.2 VPS compose, Railway/Fly) ; ข้อ 5–6 คงไว้และปรับถ้อยคำ health (`database: up`)
- `README.md` ลิงก์ชี้ `render.yaml` เพิ่ม
- คง `scripts/deploy-oracle.sh` และ `docker-compose.arm.yml` ไว้ใช้ตอนเลิกทดลอง

ข้อจำกัดที่ยอมรับตอนทดลอง: แผนฟรีไม่มีดิสก์ถาวร → รูปที่อัปโหลดหายเมื่อ service หลับ/รีสตาร์ต; service หลับหลังไม่มีคนใช้ 15 นาที; Atlas Network Access ต้องเป็น `0.0.0.0/0` เพราะ IP ขาออกของ Render เปลี่ยนได้

ตรวจ:
- parse `render.yaml` ด้วย `gopkg.in/yaml.v3`: ผ่าน ได้ 2 services, build command ต่อบรรทัดถูก, rewrite 1 เส้นทาง
- ยังไม่ได้ Apply Blueprint บน Render จริง และยังไม่ได้ทดสอบคำสั่ง build เว็บบน Render (ไม่มีบัญชี/ค่า Atlas)

## 2026-12-13 — แก้ Blueprint: static site ห้ามมี region

- Render ปฏิเสธตอน Apply: `services[1] static sites cannot have a region`
- ลบ `region: singapore` ออกจาก service `vehicle-assist-web` ใน `render.yaml` (คงไว้ที่ service API)
- ตรวจด้วย `gopkg.in/yaml.v3`: services[0] region=singapore, services[1] region=nil
