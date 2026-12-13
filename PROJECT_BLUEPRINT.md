# PROJECT BLUEPRINT — Vehicle Assist

แอปค้นหาและให้บริการช่วยเหลือด้านการซ่อมบำรุงรถยนต์และรถจักรยานยนต์

## Stack

| ส่วน | เทคโนโลยี |
| --- | --- |
| Frontend | Flutter (Dart) — Android/iOS |
| Backend | Go (REST API, JWT Bearer) |
| Database | MongoDB (Atlas) |
| Realtime | WebSocket (แจ้งสถานะเรียลไทม์) |
| Map | Google Maps Platform (ฝั่งแอป) |

## ขอบเขตงาน backend แบ่งเป็นเฟส

| เฟส | เนื้อหา | สถานะ |
| --- | --- | --- |
| 1 | โครงระบบ, config, auth 3 บทบาท, จัดการรถ, จัดการอู่, seed | เสร็จ (รอตรวจ) |
| 2 | วิเคราะห์อาการเบื้องต้น (symptom → สาเหตุ → อู่), ราคากลางงานซ่อม | เสร็จ (รอตรวจ) |
| 3 | เรียกรถสไลด์/ช่างนอกสถานที่, ติดตามสถานะ, WebSocket | REST + หน้าจอแอป + WebSocket เสร็จ (รอตรวจ) |
| 4 | ใบเสนอราคา + อนุมัติการซ่อม + แนบรูป | เสร็จ (รอตรวจ) |
| 5 | รีวิว (เฉพาะผู้ใช้บริการจริง) | เสร็จ (รอตรวจ) |
| 6 | ประวัติการซ่อม + แจ้งเตือนบำรุงรักษา | เสร็จ (รอตรวจ) |
| 7 | คิวว่างแบบเรียลไทม์ + อะไหล่ | ยังไม่เริ่ม |

## Requirement Traceability (เฟส 1)

| Req ID | Requirement & AC | API Endpoint | Collection | Verification |
| --- | --- | --- | --- | --- |
| REQ-A1 | สมัครบัญชี customer/shopOwner, อีเมลซ้ำต้องได้ 409 | `POST /api/v1/auth/register` | `users` | tested |
| REQ-A2 | เข้าสู่ระบบด้วยอีเมล/รหัสผ่าน, รหัสผิดได้ 401 | `POST /api/v1/auth/login` | `users` | tested |
| REQ-A3 | ดูบัญชีปัจจุบันด้วย Bearer token | `GET /api/v1/auth/me` | `users` | tested |
| REQ-V1 | เพิ่ม/ดู/แก้/ลบรถของตัวเอง, คนอื่นแก้ไม่ได้ (403) | `/api/v1/vehicles` | `vehicles` | tested |
| REQ-S1 | ค้นอู่ด้วยชื่อ/จังหวัด/เปิด-ปิด/คิว + pagination | `GET /api/v1/shops` | `shops` | tested |
| REQ-S2 | shopOwner สร้างอู่ของตัวเอง, แก้ได้เฉพาะเจ้าของ/admin | `POST/PUT /api/v1/shops` | `shops` | tested |
| REQ-H1 | health check ตรวจ MongoDB จริง | `GET /api/v1/health` | — | tested |

## Requirement Traceability (เฟส 2)

| Req ID | Requirement & AC | API Endpoint | Collection | Verification |
| --- | --- | --- | --- | --- |
| REQ-T1 | เลือกอาการแล้วเห็นสาเหตุที่เป็นไปได้ พร้อมระดับความรุนแรง | `GET /api/v1/symptoms`, `POST /api/v1/troubleshoot` | `symptoms`, `causes` | tested |
| REQ-T2 | ผลวิเคราะห์แนะนำอู่ที่รับงานตรงกับสาเหตุ (กรองจังหวัดได้) | `POST /api/v1/troubleshoot` | `shops` | tested |
| REQ-T3 | อาการที่ปิดใช้งานต้องไม่แสดงให้ผู้ใช้ทั่วไป แต่ admin เห็น | `GET /api/v1/symptoms` | `symptoms` | tested |
| REQ-P1 | แสดงราคากลางงานซ่อมพื้นฐาน พร้อมช่วงราคา | `GET /api/v1/services` | `services` | tested |
| REQ-P2 | เลือกหลายรายการแล้วคิดราคารวมต่ำสุด–สูงสุด | `POST /api/v1/price-estimate` | `services` | tested |
| REQ-P3 | admin เพิ่ม/แก้ข้อมูลอาการ บริการ และสาเหตุได้ | `/api/v1/admin/*` | 3 collections | tested |
| REQ-P4 | ผู้ใช้ทั่วไปเรียก admin endpoint ต้องได้ 401/403 | `/api/v1/admin/*` | — | tested |

## Requirement Traceability (เฟส 3 — REST)

| Req ID | Requirement & AC | API Endpoint | Collection | Verification |
| --- | --- | --- | --- | --- |
| REQ-R1 | ลูกค้าสร้างคำขอเรียกรถสไลด์/ช่างนอกสถานที่ พร้อมสถานที่และอาการ | `POST /api/v1/service-requests` | `service_requests` | tested |
| REQ-R2 | ลูกค้าเห็นเฉพาะคำขอของตัวเอง กรองตามสถานะได้ | `GET /api/v1/service-requests/mine` | `service_requests` | tested |
| REQ-R3 | อู่เห็นเฉพาะคำขอที่ยังไม่มีใครรับ และรับงานได้ครั้งเดียว (accept แบบ atomic มีเงื่อนไข `pending` ฝั่ง MongoDB — พร้อมกันได้ผู้ชนะเดียว, คนอื่น 422) | `GET /api/v1/service-requests/available`, `POST /{id}/accept`, `GET /api/v1/service-requests/shop-jobs` (งานที่อู่ตัวเองรับแล้ว) | `service_requests` | tested |
| REQ-R4 | อู่ที่รับงานเลื่อนสถานะ accepted → onTheWay → arrived → completed ตามลำดับ | `PUT /api/v1/service-requests/{id}/status` | `service_requests` | tested |
| REQ-R5 | ลูกค้ายกเลิกได้ก่อนช่างถึง และยกเลิกซ้ำไม่ได้ | `POST /api/v1/service-requests/{id}/cancel` | `service_requests` | tested |
| REQ-R6 | คนอื่น/อู่ที่ไม่ได้เป็นเจ้าของงานดูหรือเปลี่ยนสถานะไม่ได้ (403) | ทุก endpoint ของ `/service-requests` | — | tested |
| REQ-R7 | ทุกการเปลี่ยนสถานะถูกเก็บใน history พร้อมผู้กระทำและเวลา | ทุก endpoint ที่เปลี่ยนสถานะ | `service_requests.history` | tested |

## Requirement Traceability (เฟส 4)

| Req ID | Requirement & AC | API Endpoint | Collection | Verification |
| --- | --- | --- | --- | --- |
| REQ-Q1 | อู่ที่รับงานส่งใบเสนอราคา (หลายรายการ + ยอดรวม) ได้ | `POST /api/v1/service-requests/{id}/quotes` | `service_quotes` | tested |
| REQ-Q2 | มีใบเสนอราคารออนุมัติได้ทีละใบ, อู่ที่ไม่ได้เป็นเจ้าของงานส่งไม่ได้ (403/422) | `POST /api/v1/service-requests/{id}/quotes` | `service_quotes` | tested |
| REQ-Q3 | ลูกค้าเห็นใบเสนอราคาของคำขอตัวเอง และอนุมัติ/ปฏิเสธได้ครั้งเดียว (ซ้ำได้ 422) | `GET /api/v1/service-requests/{id}/quotes`, `POST .../{quoteId}/approve`, `POST .../{quoteId}/reject` | `service_quotes` | tested |
| REQ-Q4 | อนุมัติแล้วใบเสนอราคาอื่นที่ยังรออยู่ถูกปฏิเสธอัตโนมัติ | `POST .../{quoteId}/approve` | `service_quotes` | tested |
| REQ-I1 | แนบรูป jpg/png/webp ไม่เกิน 5 รูป รูปละไม่เกิน 5 MB | `POST /api/v1/service-requests/{id}/images` | `service_requests.images` | tested |
| REQ-I2 | ไฟล์ผิดชนิดหรือใหญ่เกินถูกปฏิเสธ (422), เข้าถึงไฟล์ได้ทาง `GET /api/v1/uploads/{fileName}` | `POST /api/v1/service-requests/{id}/images` | `service_requests.images` | tested |

## Requirement Traceability (เฟส 5)

| Req ID | Requirement & AC | API Endpoint | Collection | Verification |
| --- | --- | --- | --- | --- |
| REQ-V1 | ลูกค้ารีวิวได้เฉพาะคำขอที่ซ่อมเสร็จแล้วของตัวเอง, คำขอที่ยังไม่เสร็จหรือของคนอื่นไม่ได้ (422/403) | `POST /api/v1/service-requests/{id}/review` | `shop_reviews` | tested |
| REQ-V2 | 1 คำขอรีวิวได้ครั้งเดียว; รีวิวซ้ำได้ 422 (มี unique index `uniq_review_request` กันซ้ำ) | `POST /api/v1/service-requests/{id}/review` | `shop_reviews` | tested |
| REQ-V3 | คะแนน 1–5 ดาว + ความคิดเห็นไม่เกิน 500 ตัวอักษร, คะแนนนอกร่างได้ 422 | `POST /api/v1/service-requests/{id}/review` | `shop_reviews` | tested |
| REQ-V4 | หลังมีรีวิว `ratingAverage`/`ratingCount` ของร้านถูกคำนวณใหม่จากรีวิวทั้งหมด | `GET /api/v1/shops/{id}` | `shops` | tested |
| REQ-V5 | ทุกคนดูรีวิวของร้านได้; รีวิวของคำขอเห็นได้เฉพาะลูกค้าเจ้าของคำขอ อู่ที่รับงาน และ admin | `GET /api/v1/shops/{id}/reviews`, `GET /api/v1/service-requests/{id}/review` | `shop_reviews` | tested |

## Requirement Traceability (เฟส 6)

| Req ID | Requirement & AC | API Endpoint | Collection | Verification |
| --- | --- | --- | --- | --- |
| REQ-G1 | ลูกค้าเห็นประวัติงานที่ `completed` ของตัวเอง พร้อมชื่ออู่ ยอดใบเสนอราคาที่อนุมัติ และรีวิว | `GET /api/v1/repair-history` | `service_requests`, `shops`, `service_quotes`, `shop_reviews` | tested |
| REQ-G2 | กรองประวัติตาม `vehicleId` และแบ่งหน้าได้ | `GET /api/v1/repair-history?vehicleId=` | `service_requests` | tested |
| REQ-G3 | shopOwner เรียกประวัติ/แจ้งเตือนไม่ได้ (403), ไม่มี token ได้ 401 | `/api/v1/repair-history`, `/api/v1/maintenance-reminders` | — | tested |
| REQ-M1 | แจ้งเตือนบำรุงรักษาคำนวณจากงานที่เสร็จล่าสุดของแต่ละรถ (6 และ 12 เดือน) พร้อมสถานะ overdue/dueSoon/upcoming | `GET /api/v1/maintenance-reminders` | `vehicles`, `service_requests` | tested |
| REQ-M2 | รถที่ยังไม่มีงานเสร็จได้แจ้งเตือน `noHistory` (แนะนำตรวจสภาพรถ) | `GET /api/v1/maintenance-reminders` | `vehicles` | tested |

## Design system (MotoAuto)

- Palette: terracotta `#781F00` (primary), primary container `#9A3412`, olive `#456818` (secondary/success), cobalt `#004172` (info), warm canvas `#FFF8F6`, white cards, outline variant `#DEC0B7`
- Typography: **IBM Plex Sans Thai** 400/500/600/700 (bundled) + **IBM Plex Mono** 400/500 for plates and numbers
- Shapes: cards 20px, inner blocks 12px, buttons/chips full pill; page margin 20px
- Source: `frontend/lib/core/theme/app_theme.dart` (`AppColors`, `AppSpacing`, `AppRadius`)

## Security invariants

- รหัสผ่านเก็บเป็น bcrypt hash เท่านั้น
- JWT มี `exp`, ตรวจ `iss` และลงชื่อ HS256
- ตรวจสิทธิ์เจ้าของข้อมูลที่ backend ทุกครั้ง (ไม่มี IDOR)
- Error ใช้ RFC 7807 + `correlationId`, ไม่ส่ง entity ดิบและไม่ log ความลับ
- `.env.local` ถูก gitignore, ค่าลับไม่ขึ้น Git

## ลำดับการสร้าง

DB ➔ BE ➔ FE (Flutter จะเริ่มหลัง backend เฟส 1–2 พร้อม)
