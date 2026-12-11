# PROJECT BLUEPRINT — Vehicle Assist

แอปค้นหาและให้บริการช่วยเหลือด้านการซ่อมบำรุงรถยนต์และรถจักรยานยนต์

## Stack

| ส่วน | เทคโนโลยี |
| --- | --- |
| Frontend | Flutter (Dart) — Android/iOS |
| Backend | Go (REST API, JWT Bearer) |
| Database | MongoDB (Atlas) |
| Realtime | WebSocket (เฟสถัดไป) |
| Map | Google Maps Platform (ฝั่งแอป) |

## ขอบเขตงาน backend แบ่งเป็นเฟส

| เฟส | เนื้อหา | สถานะ |
| --- | --- | --- |
| 1 | โครงระบบ, config, auth 3 บทบาท, จัดการรถ, จัดการอู่, seed | เสร็จ (รอตรวจ) |
| 2 | วิเคราะห์อาการเบื้องต้น (symptom → สาเหตุ → อู่), ราคากลางงานซ่อม | เสร็จ (รอตรวจ) |
| 3 | เรียกรถสไลด์/ช่างนอกสถานที่, ติดตามสถานะ, WebSocket | REST + หน้าจอแอปเสร็จ (รอตรวจ), WebSocket ยังไม่เริ่ม |
| 4 | ใบเสนอราคา + อนุมัติการซ่อม + แนบรูป | ยังไม่เริ่ม |
| 5 | รีวิว (เฉพาะผู้ใช้บริการจริง) | ยังไม่เริ่ม |
| 6 | ประวัติการซ่อม + แจ้งเตือนบำรุงรักษา | ยังไม่เริ่ม |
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

## Security invariants

- รหัสผ่านเก็บเป็น bcrypt hash เท่านั้น
- JWT มี `exp`, ตรวจ `iss` และลงชื่อ HS256
- ตรวจสิทธิ์เจ้าของข้อมูลที่ backend ทุกครั้ง (ไม่มี IDOR)
- Error ใช้ RFC 7807 + `correlationId`, ไม่ส่ง entity ดิบและไม่ log ความลับ
- `.env.local` ถูก gitignore, ค่าลับไม่ขึ้น Git

## ลำดับการสร้าง

DB ➔ BE ➔ FE (Flutter จะเริ่มหลัง backend เฟส 1–2 พร้อม)
