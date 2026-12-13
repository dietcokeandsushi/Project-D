# API Contract สำหรับ Flutter (backend เฟส 1)

อ่านจากโค้ด `backend/` จริง ณ วันที่ 2026-12-11

## 1. ค่าที่แอปต้องตั้ง

| ค่า | Dev |
| --- | --- |
| Base URL | `http://127.0.0.1:8080/api/v1` |
| Android emulator | `http://10.0.2.2:8080/api/v1` |
| iOS simulator | `http://127.0.0.1:8080/api/v1` |
| มือถือจริง | `http://<IP ของคอม>:8080/api/v1` (ตอนนี้ server bind `127.0.0.1` ต้องแก้ก่อน) |
| Header ทุก request | `Content-Type: application/json`, `Authorization: Bearer <accessToken>` (เฉพาะที่ต้อง login) |

CORS เปิดให้ `http://localhost:3000` และ `http://127.0.0.1:3000` (จำเป็นเฉพาะ Flutter Web)

## 2. สิทธิ์ 3 บทบาท

| บทบาท | ค่าใน API | ทำอะไรได้ (เฟส 1) |
| --- | --- | --- |
| ลูกค้า | `customer` | จัดการรถของตัวเอง, ดูร้าน, ดูข้อมูลตัวเอง |
| เจ้าของอู่/ช่าง | `shopOwner` | ทุกอย่างของ customer + สร้างร้าน, แก้ร้านของตัวเอง |
| ผู้ดูแล | `admin` | ดู/แก้รถใครก็ได้, แก้ร้านใครก็ได้ (ยังไม่มี endpoint จัดการผู้ใช้) |

`admin` สมัครเองผ่าน API ไม่ได้ (role ที่สมัครได้มีแค่ `customer`, `shopOwner`)

## 3. Token

- เป็น JWT Bearer, อายุ **24 ชั่วโมง**, ไม่มี refresh token
- Login คืน `accessToken`, `tokenType` (`Bearer`), `expiresAt` (ISO 8601), `user`
- เก็บ `accessToken` ใน **flutter_secure_storage** (Keychain / Android Keystore) ห้ามใช้ `shared_preferences`
- เก็บ `expiresAt` และ `user.role` ไว้ด้วย เพื่อกัน token หมดอายุและเลือกหน้าแรก
- ทุกครั้งที่ได้ `401` → ลบ token แล้วไปหน้า Login
- อย่าใส่ token ลง log, crash report หรือ analytics

## 4. Endpoints

### 4.1 Health (ไม่ต้อง login)

`GET /health`

```json
{ "status": "ok", "database": "up" }
```

ถ้า DB ล่ม → `503` `{ "status": "degraded", "database": "down" }`

### 4.2 สมัครสมาชิก

`POST /auth/register`

```json
{
  "email": "somchai@example.com",
  "password": "secret1234",
  "fullName": "สมชาย ใจดี",
  "phone": "0812345678",
  "role": "customer"
}
```

- `role` ไม่ส่ง = `customer`; ค่าที่รับ: `customer`, `shopOwner`
- กฎ: email ต้องถูกรูปแบบ, password ≥ 8 ตัว, fullName ห้ามว่าง, phone ถ้ามีต้อง ≥ 9 ตัว
- `201` คืน user (ไม่มี token) → **ต้องเรียก `/auth/login` ต่อทันที**

```json
{
  "id": "6b1b96c9f74c8e839e24d9ce",
  "email": "somchai@example.com",
  "fullName": "สมชาย ใจดี",
  "phone": "0812345678",
  "role": "customer",
  "shopId": "",
  "createdAt": "2026-12-11T06:23:05Z"
}
```

### 4.3 เข้าสู่ระบบ

`POST /auth/login`

```json
{ "email": "customer@vehicleassist.local", "password": "Customer@1234" }
```

`200`

```json
{
  "accessToken": "eyJhbGciOi...",
  "tokenType": "Bearer",
  "expiresAt": "2026-12-12T06:23:05Z",
  "user": {
    "id": "6b1b96c9f74c8e839e24d9d0",
    "email": "customer@vehicleassist.local",
    "fullName": "ณัฐพล ใจดี",
    "phone": "0812345678",
    "role": "customer",
    "createdAt": "2026-12-11T06:23:05Z"
  }
}
```

### 4.4 ข้อมูลบัญชีตัวเอง

`GET /auth/me` (ต้อง login) → คืน object user เหมือนใน login

### 4.5 รถของผู้ใช้

| Method | Path | สิทธิ์ | ผล |
| --- | --- | --- | --- |
| GET | `/vehicles?page=1&pageSize=20` | login | รถของตัวเอง (PagedResult) |
| POST | `/vehicles` | login | `201` สร้างรถ |
| GET | `/vehicles/{id}` | เจ้าของ, admin | `200` หรือ `403` |
| PUT | `/vehicles/{id}` | เจ้าของ, admin | `200` แทนที่ทุกฟิลด์ |
| DELETE | `/vehicles/{id}` | เจ้าของ, admin | `204` |

Request body (POST/PUT ใช้ชุดเดียวกัน):

```json
{
  "vehicleType": "car",
  "brand": "Toyota",
  "model": "Yaris",
  "year": 2019,
  "plateNumber": "1กข1234",
  "currentMileage": 85000
}
```

- `vehicleType`: `car` หรือ `motorcycle`
- `year` ต้องอยู่ระหว่าง 1980 ถึงปีหน้าปัจจุบัน
- `currentMileage` ≥ 0
- `plateNumber` ไม่บังคับ

Response:

```json
{
  "id": "6b1b96c9f74c8e839e24d9d1",
  "ownerId": "6b1b96c9f74c8e839e24d9d0",
  "vehicleType": "car",
  "brand": "Toyota",
  "model": "Yaris",
  "year": 2019,
  "plateNumber": "1กข1234",
  "currentMileage": 85000,
  "createdAt": "2026-12-11T06:25:00Z",
  "updatedAt": "2026-12-11T06:25:00Z"
}
```

### 4.6 อู่ซ่อม

| Method | Path | สิทธิ์ | ผล |
| --- | --- | --- | --- |
| GET | `/shops` | ไม่ต้อง login | ค้นร้าน (PagedResult) |
| GET | `/shops/{id}` | ไม่ต้อง login | `200` หรือ `404` |
| POST | `/shops` | shopOwner, admin | `201` สร้างร้าน |
| PUT | `/shops/{id}` | เจ้าของร้าน, admin | `200` แทนที่ทุกฟิลด์ |

Query ของ `GET /shops`:

| ชื่อ | ค่า | ตัวอย่าง |
| --- | --- | --- |
| `q` | ค้นจากชื่อร้าน (ไม่สนตัวพิมพ์) | `?q=สมชาย` |
| `province` | จังหวัด ตรงตัว | `?province=เชียงใหม่` |
| `isOpen` | `true` / `false` | `?isOpen=true` |
| `queueStatus` | `available` / `busy` / `full` | `?queueStatus=available` |
| `page` | เริ่มที่ 1 | `?page=1` |
| `pageSize` | 1–100 | `?pageSize=20` |

`queueStatus` ผิดค่า → `400`

`GET /shops/provinces` (ไม่ต้อง login) — คืนรายชื่อจังหวัดที่มีอู่อยู่ ไว้ทำเมนูกรอง

```json
{ "items": ["กรุงเทพมหานคร", "ขอนแก่น", "เชียงใหม่"] }
```

- เรียงตามตัวอักษร, ไม่มีค่าซ้ำ, ไม่รวมจังหวัดที่ว่าง
- ใช้คู่กับ `?province=` ของ `GET /shops`

Request body (POST/PUT):

```json
{
  "name": "อู่ช่างสมชาย การาจ",
  "description": "รับซ่อมเครื่องยนต์และช่วงล่าง",
  "phone": "021234567",
  "addressLine": "88/9 ถนนลาดพร้าว",
  "subDistrict": "จอมพล",
  "district": "จตุจักร",
  "province": "กรุงเทพมหานคร",
  "location": { "longitude": 100.5597, "latitude": 13.8167 },
  "services": ["ปะยาง", "เปลี่ยนผ้าเบรก"],
  "isOpen": true,
  "queueStatus": "available"
}
```

- `name`, `phone`, `province` บังคับ
- `location` ไม่ส่งได้ (จะกลายเป็น 0,0)
- `services` ไม่ส่งได้ (จะได้ `[]`)

Response:

```json
{
  "id": "6b1b96c9f74c8e839e24d9d2",
  "ownerId": "6b1b96c9f74c8e839e24d9cf",
  "name": "อู่ช่างสมชาย การาจ",
  "description": "รับซ่อมเครื่องยนต์และช่วงล่าง",
  "phone": "021234567",
  "addressLine": "88/9 ถนนลาดพร้าว",
  "subDistrict": "จอมพล",
  "district": "จตุจักร",
  "province": "กรุงเทพมหานคร",
  "location": { "longitude": 100.5597, "latitude": 13.8167 },
  "services": ["ปะยาง", "เปลี่ยนผ้าเบรก"],
  "isOpen": true,
  "queueStatus": "available",
  "ratingAverage": 0,
  "ratingCount": 0,
  "isVerified": true,
  "createdAt": "2026-12-11T06:23:06Z",
  "updatedAt": "2026-12-11T06:23:06Z"
}
```

### 4.7 เรียกรถสไลด์ / ช่างนอกสถานที่

| Method | Path | สิทธิ์ | ผล |
| --- | --- | --- | --- |
| POST | `/service-requests` | customer, admin | `201` สร้างคำขอ (status `pending`) |
| GET | `/service-requests/mine?status=&page=&pageSize=` | เจ้าของคำขอ | รายการคำขอของฉัน (PagedResult) |
| GET | `/service-requests/available?province=&page=&pageSize=` | shopOwner, admin | คำขอที่ยังไม่มีอู่รับ (PagedResult) |
| GET | `/service-requests/shop-jobs?status=&page=&pageSize=` | shopOwner, admin | งานที่อู่ของผู้ใช้รับแล้ว (shop มาจากบัญชี ไม่ต้องส่ง shopId) (PagedResult) |
| GET | `/service-requests/{id}` | ลูกค้าเจ้าของ, อู่ที่รับงาน, admin | `200` หรือ `404`/`403` |
| POST | `/service-requests/{id}/accept` | shopOwner, admin | `200` อู่รับงาน (ตั้ง `shopId`, status `accepted`) |
| PUT | `/service-requests/{id}/status` | อู่ที่รับงาน, admin | `200` เปลี่ยนสถานะ |
| POST | `/service-requests/{id}/cancel` | ลูกค้าเจ้าของ, admin | `200` ยกเลิกคำขอ |

Request body ของ `POST /service-requests`:

```json
{
  "vehicleId": "6b1bb53a8cbd8fa33e1deabf",
  "vehicleType": "car",
  "contactPhone": "0812345678",
  "province": "กรุงเทพมหานคร",
  "addressLine": "ปากซอยลาดพร้าว 88",
  "location": { "longitude": 100.5597, "latitude": 13.8167 },
  "issueDescription": "รถสตาร์ทไม่ติด ต้องพ่วงแบตเตอรี่",
  "symptomIds": [],
  "serviceCodes": ["BATTERY_REPLACE"]
}
```

- `issueDescription`, `addressLine`, `province`, `vehicleType` บังคับ
- `vehicleId` ไม่ส่งได้; ถ้าส่งต้องเป็นรถของตัวเอง (ไม่ใช่ → `403`, ไม่พบ → `422`)
- `serviceCodes` ไม่ส่งได้; ถ้าส่งต้องมีอยู่จริง (ไม่ครบ → `422`)
- `symptomIds` เก็บไว้อ้างอิงเท่านั้น ยังไม่ตรวจสอบ
- ฟอร์มในแอปส่ง `vehicleId` (เลือกรถจาก "รถของฉัน") และ `serviceCodes` (ติ๊กจากรายการบริการที่โหลดตามประเภทรถ) มาด้วยเมื่อผู้ใช้เลือก เพื่อให้ประวัติการซ่อมและแจ้งเตือนผูกกับรถได้

Query ของ `/mine`, `/available` และ `/shop-jobs` (เหมือน list อื่นทุกตัว):

| ชื่อ | ค่า | ค่าเริ่มต้น |
| --- | --- | --- |
| `page` | เริ่มที่ 1, ค่าที่น้อยกว่า 1 ถูกปรับเป็น 1 | 1 |
| `pageSize` | 1–100 (เกิน 100 ลูกตัดเหลือ 100) | 20 |
| `status` | (`/mine` และ `/shop-jobs` เท่านั้น) `pending`, `accepted`, `onTheWay`, `arrived`, `completed`, `cancelled`; ค่าอื่น → `422` | ไม่กรอง |
| `province` | (`/available` เท่านั้น) จังหวัด ตรงตัว | ไม่กรอง |

ทั้งสาม endpoint คืน `{ items, totalCount, page, pageSize }` โดย `totalCount` คือจำนวนทั้งหมดที่ตรงเงื่อนไข ไม่ใช่จำนวนในหน้านี้

สถานะ (`status`) และลำดับที่อนุญาต:

| จาก | ไปได้ | ใครทำ |
| --- | --- | --- |
| `pending` | `accepted` | อู่ (`/accept`) |
| `pending` | `cancelled` | ลูกค้า (`/cancel`) |
| `accepted` | `onTheWay`, `arrived`, `completed`* , `pending`, `cancelled` | อู่ที่รับงาน |
| `onTheWay` | `arrived`, `pending`, `cancelled` | อู่ที่รับงาน |
| `arrived` | `completed` | อู่ที่รับงาน |
| `completed`, `cancelled` | — | จบแล้ว เปลี่ยนไม่ได้ (`422`) |

\* อู่ส่ง `completed` ได้เมื่ออยู่สถานะ `arrived` เท่านั้นในทางปฏิบัติ; ตารางนี้คือชุดที่ API ยอมรับ

- อู่ตั้ง `pending` = ปล่อยงานคืนระบบ (`shopId` ถูกล้าง เป็น `""` อู่ใหม่รับได้)
- ลูกค้ายกเลิกไม่ได้เมื่อ status เป็น `arrived`, `completed` หรือ `cancelled` (`422`)
- `accept` ใช้การอัปเดตแบบมีเงื่อนไข `status=pending` ครั้งเดียวฝั่ง MongoDB ดังนั้นอู่รับงานเดียวกันได้เพียงแห่งเดียว; ผู้แพ้ได้ `422` ที่ฟิลด์ `status` ข้อความ "งานนี้มีอู่รับไปแล้ว" (คำขอไม่มีอยู่จริงได้ `404`)
- อู่ที่ไม่ได้เป็นเจ้าของงานเปลี่ยนสถานะ → `403`

Body ของ `PUT /service-requests/{id}/status`:

```json
{ "status": "onTheWay", "note": "ช่างออกเดินทางแล้ว" }
```

Body ของ `POST /service-requests/{id}/cancel`:

```json
{ "reason": "แก้ปัญหาเองได้แล้ว" }
```

ตัวอย่าง response:

```json
{
  "id": "6b1bbfac49e0bf3894a410e0",
  "customerId": "6b1b96c9f74c8e839e24d9d0",
  "vehicleId": "",
  "vehicleType": "car",
  "contactPhone": "0812345678",
  "province": "กรุงเทพมหานคร",
  "addressLine": "ปากซอยลาดพร้าว 88",
  "location": { "longitude": 100.5597, "latitude": 13.8167 },
  "hasLocation": true,
  "issueDescription": "รถสตาร์ทไม่ติด ต้องพ่วงแบตเตอรี่",
  "symptomIds": [],
  "serviceCodes": ["BATTERY_REPLACE"],
  "status": "accepted",
  "shopId": "6b1b96caf74c8e839e24d9d1",
  "cancelReason": "",
  "history": [
    { "status": "pending", "note": "สร้างคำขอเรียกรถสไลด์", "actorId": "...", "at": "2026-12-11T09:17:32Z" },
    { "status": "accepted", "note": "อู่รับงานแล้ว", "actorId": "...", "at": "2026-12-11T09:17:34Z" }
  ],
  "createdAt": "2026-12-11T09:17:32Z",
  "updatedAt": "2026-12-11T09:17:34Z"
}
```

## 5. รูปแบบ list

ทุก list ใช้โครงเดียวกัน:

```json
{ "items": [], "totalCount": 0, "page": 1, "pageSize": 20 }
```

หน้า Flutter คำนวณ `hasMore` จาก `page * pageSize < totalCount`

## 6. Error

Content-Type: `application/problem+json; charset=utf-8`

> **กฎ charset (สำคัญ):** ทุก response ต้องประกาศ `charset=utf-8` ทั้ง `application/json` และ `application/problem+json`
> ถ้าไม่ประกาศ แพ็กเกจ `http` ของ Dart จะถอดรหัสเป็น latin1 ทำให้ข้อความไทยเพี้ยนเป็นกล่อง
> ฝั่งแอปต้องอ่าน `response.bodyBytes` แล้ว `utf8.decode(...)` เองเสมอ ไม่ใช้ `response.body`

```json
{
  "type": "https://httpstatuses.com/422",
  "title": "Validation Failed",
  "status": 422,
  "detail": "ข้อมูลไม่ถูกต้อง กรุณาตรวจสอบอีกครั้ง",
  "correlationId": "req_0b3977769318686f",
  "errors": {
    "email": ["รูปแบบอีเมลไม่ถูกต้อง"],
    "password": ["รหัสผ่านต้องมีอย่างน้อย 8 ตัวอักษร"]
  }
}
```

| Status | เมื่อไร | แอปทำอะไร |
| --- | --- | --- |
| 400 | body/query ผิดรูป | แจ้งเตือนทั่วไป |
| 401 | ไม่มี token / token ผิดหรือหมดอายุ / รหัสผ่านผิด | ลบ token → หน้า Login |
| 403 | ไม่มีสิทธิ์ (ไม่ใช่เจ้าของ) | แจ้ง "ไม่มีสิทธิ์" ไม่ต้อง logout |
| 404 | ไม่พบข้อมูล | แสดง empty state |
| 409 | อีเมลซ้ำ (`errors.email`) | แสดงใต้ช่องอีเมล |
| 422 | validation | แสดง `errors[ชื่อฟิลด์]` ใต้ช่องนั้น |
| 500 | server error | แจ้ง + แสดง `correlationId` ให้ผู้ใช้แจ้งทีม |

ชื่อฟิลด์ใน `errors` เป็น camelCase ตรงกับ request: `email`, `password`, `fullName`, `phone`, `role`, `vehicleType`, `brand`, `model`, `year`, `currentMileage`, `name`, `province`, `queueStatus`, `location`

ทุก response มี header `X-Correlation-ID` (หรือสร้างเองได้) ใช้ตาม log ได้

## 7. ตัวอย่างโค้ด Dart

```dart
class ApiClient {
  ApiClient(this._tokenStorage);

  final TokenStorage _tokenStorage;
  static const baseUrl = 'http://10.0.2.2:8080/api/v1'; // Android emulator

  Future<Map<String, dynamic>> send(String method, String path, {Map<String, dynamic>? body}) async {
    final token = await _tokenStorage.readToken();
    final request = http.Request(method, Uri.parse('$baseUrl$path'))
      ..headers['Content-Type'] = 'application/json';
    if (token != null) {
      request.headers['Authorization'] = 'Bearer $token';
    }
    if (body != null) {
      request.body = jsonEncode(body);
    }

    final response = await http.Response.fromStream(await request.send());
    // อ่านเป็น UTF-8 เองเสมอ: error response อาจไม่ประกาศ charset
    final decoded = jsonDecode(utf8.decode(response.bodyBytes)) as Map<String, dynamic>;

    if (response.statusCode == 401) {
      await _tokenStorage.clear();
      throw UnauthorizedException();
    }
    if (response.statusCode >= 400) {
      throw ApiException.fromProblemDetails(decoded, response.statusCode);
    }
    return decoded;
  }
}
```

```dart
class TokenStorage {
  final _storage = const FlutterSecureStorage();
  static const _tokenKey = 'accessToken';
  static const _expiresKey = 'expiresAt';

  Future<void> save(String token, DateTime expiresAt) async {
    await _storage.write(key: _tokenKey, value: token);
    await _storage.write(key: _expiresKey, value: expiresAt.toUtc().toIso8601String());
  }

  Future<String?> readToken() async {
    final raw = await _storage.read(key: _expiresKey);
    if (raw == null) return null;
    if (DateTime.parse(raw).isBefore(DateTime.now().toUtc())) {
      await clear();
      return null;
    }
    return _storage.read(key: _tokenKey);
  }

  Future<void> clear() async {
    await _storage.delete(key: _tokenKey);
    await _storage.delete(key: _expiresKey);
  }
}
```

## 8. ลำดับหน้าจอที่ควรทำก่อน

1. **Splash** — อ่าน token, เช็ก `expiresAt`, ถ้าใช้ได้ไป Home ตาม role, ถ้าไม่ได้ไป Login
2. **Login** — email/password, แสดง `401` เป็นข้อความในหน้า
3. **Register** — เลือก role 2 ปุ่ม (`customer`, `shopOwner`); สำเร็จแล้วเรียก login ต่อทันที
4. **Home (customer)** — ช่องค้นหาร้าน + รายการร้านใกล้เคียง (ใช้ `GET /shops`), ช่องวิเคราะห์อาการเป็นป้าย "เร็ว ๆ นี้"
5. **Shop list + filter** — ค้นหา, จังหวัด, เปิด/ปิด, คิว; ทำ pull-to-refresh + pagination
6. **Shop detail** — ข้อมูลร้าน, บริการ, สถานะคิว, ปุ่มโทร (ใช้ `phone`)
7. **My vehicles** — list, add, edit, delete (5 UI states: loading/empty/error/data/disabled)
8. **Profile** — จาก `GET /auth/me`, ปุ่ม logout

ทำต่อหลังเฟสนี้:

9. **Shop owner dashboard** — แก้ร้าน, เปิด/ปิด, เปลี่ยน `queueStatus` (ใช้ `PUT /shops/{id}`)
10. **Symptom analysis** — รอ backend เฟส 2
11. **เรียกช่าง / ติดตามสถานะ** — รอเฟส 3
12. **ใบเสนอราคา + อนุมัติ** — รอเฟส 4
13. **รีวิว** — ดูหัวข้อ 12 (ทำแล้ว): หน้าอู่มีรายการรีวิว, หน้าคำขอที่ซ่อมเสร็จมีปุ่ม "ให้คะแนนอู่"
14. **ประวัติซ่อม + แจ้งเตือน** — ดูหัวข้อ 13 (ทำแล้ว): หน้าประวัติการซ่อมแสดงแจ้งเตือนบำรุงรักษาและรายการงานที่เสร็จแล้ว

## 9. เฟส 2 — วิเคราะห์อาการและราคากลาง

### 9.1 อาการที่เลือกได้

`GET /symptoms?vehicleType=car&category=engine&q=สตาร์ท&page=1&pageSize=20` (ไม่ต้อง login)

```json
{
  "items": [
    {
      "id": "6b1b99ec8d01b138c26b828a",
      "code": "ENG_START",
      "title": "สตาร์ทไม่ติด",
      "description": "เปิดกุญแจแล้วเครื่องไม่ติด หรือสตาร์ทติดยาก",
      "category": "engine",
      "vehicleTypes": ["car", "motorcycle"],
      "isActive": true,
      "createdAt": "2026-12-11T06:36:28Z",
      "updatedAt": "2026-12-11T06:36:28Z"
    }
  ],
  "totalCount": 6,
  "page": 1,
  "pageSize": 20
}
```

`GET /symptoms/{id}` → อาการเดียว (ถ้าปิดใช้งานและไม่ได้ login เป็น admin จะได้ `404`)

category ที่ seed ไว้: `engine`, `electrical`, `brakes`, `tires`, `cooling`

### 9.2 วิเคราะห์อาการ

`POST /troubleshoot` (ไม่ต้อง login)

```json
{
  "symptomIds": ["6b1b99ec8d01b138c26b828a", "6b1b99ec8d01b138c26b828b"],
  "vehicleType": "car",
  "province": "กรุงเทพมหานคร"
}
```

- `symptomIds` 1–5 รายการ, `vehicleType` = `car` / `motorcycle`, `province` ไม่ส่งได้

`200`

```json
{
  "symptoms": [ { "id": "...", "code": "ENG_START", "title": "สตาร์ทไม่ติด" } ],
  "causes": [
    {
      "id": "6b1b99ec8d01b138c26b8290",
      "title": "แบตเตอรี่อ่อนหรือเสื่อมสภาพ",
      "description": "แรงดันไฟไม่พอทำให้สตาร์ทไม่ติด",
      "severity": "medium",
      "services": [
        { "code": "BATTERY_REPLACE", "name": "เปลี่ยนแบตเตอรี่", "priceMin": 1800, "priceMax": 4500 }
      ]
    }
  ],
  "shops": [ { "id": "...", "name": "อู่ช่างสมชาย การาจ", "province": "กรุงเทพมหานคร", "queueStatus": "available", "isOpen": true } ],
  "disclaimer": "ผลนี้เป็นการประเมินเบื้องต้น..."
}
```

- `severity`: `low` / `medium` / `high` / `critical` (UI ใช้เรียงความเร่งด่วนหรือแสดงสีข้อความ)
- `shops` ไม่เกิน 5 แห่ง เอาเฉพาะร้านที่เปิด, ร้านที่รับงานตรงก่อน, ตามด้วยคะแนนรีวิว
- `causes` ว่างได้ ถ้าอาการที่เลือกยังไม่มีข้อมูลสาเหตุ → UI แสดง "ยังไม่มีข้อมูลสาเหตุ"
- `disclaimer` ต้องแสดงในหน้าผลลัพธ์เสมอ

### 9.3 ราคากลางงานซ่อม

`GET /services?vehicleType=car&category=brakes&q=เบรก` (ไม่ต้อง login)

```json
{
  "items": [
    {
      "id": "...",
      "code": "BRAKE_PAD_REPLACE",
      "name": "เปลี่ยนผ้าเบรก",
      "description": "เปลี่ยนผ้าเบรกหน้าและตรวจระบบเบรก",
      "category": "brakes",
      "vehicleTypes": ["car", "motorcycle"],
      "priceMin": 800,
      "priceMax": 2500,
      "durationMinutes": 60,
      "isActive": true
    }
  ],
  "totalCount": 1,
  "page": 1,
  "pageSize": 20
}
```

`GET /services/{id}` → รายการเดียว

`POST /price-estimate` (ไม่ต้อง login)

```json
{ "vehicleType": "car", "serviceCodes": ["TIRE_PATCH", "BATTERY_REPLACE"] }
```

`200`

```json
{
  "vehicleType": "car",
  "items": [
    { "id": "...", "code": "TIRE_PATCH", "name": "ปะยาง", "priceMin": 150, "priceMax": 400, "durationMinutes": 30 },
    { "id": "...", "code": "BATTERY_REPLACE", "name": "เปลี่ยนแบตเตอรี่", "priceMin": 1800, "priceMax": 4500, "durationMinutes": 30 }
  ],
  "totalMin": 1950,
  "totalMax": 4900,
  "currency": "THB",
  "disclaimer": "ราคานี้เป็นราคากลางประเมิน..."
}
```

- 1–15 รายการ, รหัสที่ไม่มีหรือไม่รองรับประเภทรถ → `422` ที่ฟิลด์ `serviceCodes`
- เงินเป็นจำนวนเต็มหน่วยบาท

### 9.4 Endpoint สำหรับ admin

ต้อง login เป็น `admin` เท่านั้น (ไม่ใช่ admin → `403`, ไม่มี token → `401`)

| Method | Path | Body | ผล |
| --- | --- | --- | --- |
| POST | `/admin/symptoms` | `{code,title,description,category,vehicleTypes,isActive}` | `201` |
| PUT | `/admin/symptoms/{id}` | เหมือน POST | `200` |
| POST | `/admin/services` | `{code,name,description,category,vehicleTypes,priceMin,priceMax,durationMinutes,isActive}` | `201` |
| PUT | `/admin/services/{id}` | เหมือน POST | `200` |
| POST | `/admin/causes` | `{symptomIds,title,description,severity,serviceCodes}` | `201` |
| PUT | `/admin/causes/{id}` | เหมือน POST | `200` |

- `code` ซ้ำ → `409` (`errors.code`)
- `vehicleTypes` ว่างไม่ได้สำหรับอาการ; ของบริการเว้นได้ (= ใช้ได้ทุกประเภท)
- `priceMax` ต้อง ≥ `priceMin`

### 9.5 ลำดับหน้าจอที่เพิ่มในเฟส 2

หลังหน้า Shop detail ทำได้เลย:

1. **เลือกอาการ (Symptom picker)** — เลือกได้ 1–5 รายการ, กรองด้วยประเภทรถ, ปุ่ม "วิเคราะห์" ใช้ `POST /troubleshoot`
2. **ผลวิเคราะห์ (Diagnose result)** — การ์ดอาการที่เลือก, รายการสาเหตุ + `severity`, ช่วงราคาต่อสาเหตุ, ร้านแนะนำ + ปุ่มโทร, แสดง `disclaimer`
3. **ราคากลาง (Price estimate)** — ติ๊กบริการจาก `GET /services`, แสดง `totalMin`–`totalMax` จาก `POST /price-estimate`, ต้องแสดง `disclaimer`

## 10. ยังไม่มีใน backend (อย่าเพิ่งทำ UI)

- refresh token, ลืมรหัสผ่าน, ยืนยันอีเมล
- อะไหล่, คิวแบบละเอียด (ตอนนี้มีแค่ `queueStatus` ระดับร้าน)
- endpoint สำหรับ admin (จัดการสมาชิก/รีวิว)

## 11. เฟส 4 — ใบเสนอราคาและรูปแนบ

### 11.1 ใบเสนอราคา

| Method | Path | Body | ผล |
| --- | --- | --- | --- |
| POST | `/service-requests/{id}/quotes` | `{items:[{name,price}],note}` | `201` quote |
| GET | `/service-requests/{id}/quotes` | — | `200` `PagedResult` ของ quote |
| POST | `/service-requests/{id}/quotes/{quoteId}/approve` | — | `200` quote ที่ `status=accepted` |
| POST | `/service-requests/{id}/quotes/{quoteId}/reject` | — | `200` quote ที่ `status=rejected` |

- `status` ของ quote: `pending` → `accepted` / `rejected` (ตัดสินใจซ้ำ → `422` ที่ฟิลด์ `status`)
- ส่งใบเสนอราคาได้เฉพาะอู่ที่เจ้าของงาน (`accepted`/`onTheWay`/`arrived`); งาน `pending`, งานที่ปิดแล้ว, หรืออู่ที่ไม่ใช่เจ้าของงาน → `422`/`403`
- มี quote รออนุมัติอยู่แล้ว → `422` ที่ฟิลด์ `requestId`
- `items` 1–10 บรรทัด, ราคาเป็นจำนวนเต็มหน่วยบาท ≥ 0, ยอดรวมมากกว่า 0
- อนุมัติใบหนึ่งแล้ว quote `pending` อื่นของคำขอเดียวกันถูกปฏิเสธอัตโนมัติ; อนุมัติ/ปฏิเสธได้เฉพาะลูกค้าเจ้าของคำขอ (หรือ admin)
- ทุกการเปลี่ยนแปลงส่งอีเวนต์ `service_request.changed` ผ่าน WebSocket เหมือนเดิม

### 11.2 รูปแนบ

| Method | Path | Body | ผล |
| --- | --- | --- | --- |
| POST | `/service-requests/{id}/images` | `multipart/form-data` ฟิลด์ `file` | `200` คำขอพร้อม `images[]` |
| GET | `/uploads/{fileName}` | — | ไฟล์รูป (สาธารณะ, cache 1 วัน) |

- รองรับ `jpg`, `png`, `webp` ตรวจจากไบต์จริงของไฟล์, ใหญ่สุด 5 MB, ไม่เกิน 5 รูปต่อคำขอ
- แนบได้ทั้งลูกค้าเจ้าของคำขอและอู่ที่รับงาน; แนบในคำขอที่ปิดแล้วไม่ได้ (`422`), ไฟล์ผิดชนิด/ใหญ่เกิน → `422` ที่ฟิลด์ `file`
- ไฟล์เก็บในโฟลเดอร์จาก env `UPLOAD_DIR` (ค่าเริ่มต้น `./uploads`, ถูก gitignore); response คืน `images[] = {id,url,uploadedBy,at}` โดย `url` เป็น path เช่น `/uploads/a1b2.jpg` ให้แอปต่อกับ base URL เอง

## 12. เฟส 5 — รีวิวและคะแนนร้าน

### 12.1 Endpoint

| Method | Path | Body | ผล |
| --- | --- | --- | --- |
| POST | `/service-requests/{id}/review` | `{rating,comment}` | `201` รีวิว |
| GET | `/service-requests/{id}/review` | — | `200` รีวิว หรือ `404` เมื่อยังไม่มี |
| GET | `/shops/{id}/reviews?page=1&pageSize=10` | — | `200` `PagedResult` ของรีวิว (สาธารณะ) |

```json
{
  "id": "...",
  "shopId": "...",
  "requestId": "...",
  "customerId": "...",
  "customerName": "ณัฐพล ใจดี",
  "rating": 5,
  "comment": "ช่างมาตรงเวลา งานเรียบร้อย",
  "createdAt": "2026-12-13T11:19:00Z"
}
```

### 12.2 กติกา

- รีวิวได้เฉพาะลูกค้าเจ้าของคำขอ และเฉพาะคำขอที่ `status=completed` แล้ว; คำขออื่น → `422` ที่ฟิลด์ `requestId`
- 1 คำขอรีวิวได้ 1 ครั้ง; ซ้ำ → `422` ที่ฟิลด์ `requestId` (index `uniq_review_request` ใน MongoDB กันซ้ำกรณีส่งพร้อมกัน)
- `rating` เป็นจำนวนเต็ม 1–5 (นอกร่าง → `422` ที่ฟิลด์ `rating`); `comment` ไม่บังคับ ยาวได้ไม่เกิน 500 ตัวอักษร
- อ่านรีวิวของคำขอได้เฉพาะลูกค้าเจ้าของคำขอ อู่ที่รับงานนั้น และ admin (คนอื่น → `403`)
- หลังบันทึกรีวิว ระบบคำนวณ `ratingAverage` / `ratingCount` ของร้านใหม่จากรีวิวทั้งหมด และเขียนลง `shops`; ค่าที่ seed ไว้จะถูกแทนที่ด้วยค่าจริงเมื่อมีรีวิวแรก
- `GET /shops/{id}` ยังคืน `ratingAverage` / `ratingCount` เหมือนเดิม หน้าจออู่แสดงรายการรีวิวและจำนวนรีวิวที่เขียนผ่านแอป (`totalCount`) แยกกัน
- Collection ใหม่ `shop_reviews` (`shop_id`, `request_id`, `customer_id`, `customer_name`, `rating`, `comment`) พร้อม index `uniq_review_request` และ `idx_review_shop`

## 13. เฟส 6 — ประวัติการซ่อมและแจ้งเตือนบำรุงรักษา

### 13.1 Endpoint

| Method | Path | Query | ผล |
| --- | --- | --- | --- |
| GET | `/repair-history` | `vehicleId` (ไม่บังคับ), `page`, `pageSize` | `200` `PagedResult` ของงานที่ `completed` |
| GET | `/maintenance-reminders` | — | `200` `{items[],totalCount}` |

ต้อง login เป็น `customer` หรือ `admin`; role อื่น → `403`, ไม่มี token → `401`

```json
{
  "items": [
    {
      "requestId": "...",
      "vehicleId": "...",
      "vehicleType": "car",
      "shopId": "...",
      "shopName": "อู่ช่างสมชาย การาจ",
      "province": "กรุงเทพมหานคร",
      "issueDescription": "ทดสอบประวัติการซ่อม",
      "serviceCodes": ["BRAKE_PAD_REPLACE"],
      "completedAt": "2026-12-13T12:11:20Z",
      "total": 1500,
      "hasTotal": true,
      "rating": 4,
      "reviewComment": "งานเร็ว ราคาโอเค"
    }
  ],
  "totalCount": 9,
  "page": 1,
  "pageSize": 50
}
```

- `completedAt` คือเวลาที่คำขอไปถึงสถานะ `completed` (จาก `history`)
- `total` = ยอดของใบเสนอราคาที่ `accepted` เท่านั้น; ถ้าไม่มี `hasTotal=false` และ `total=0`
- `rating`/`reviewComment` = 0/ว่าง เมื่อยังไม่มีรีวิว

```json
{
  "items": [
    {
      "vehicleId": "...",
      "vehicleLabel": "Toyota Yaris · ทก 880886",
      "code": "OIL_CHANGE",
      "title": "เปลี่ยนถ่ายน้ำมันเครื่องและตรวจเช็คระยะ",
      "lastDoneAt": "2026-12-13T12:11:20Z",
      "dueAt": "2027-06-13T12:11:20Z",
      "status": "upcoming",
      "daysLeft": 181
    }
  ],
  "totalCount": 3
}
```

### 13.2 กติกาแจ้งเตือน

- ตารางบำรุงรักษาปัจจุบัน: `OIL_CHANGE` ทุก 6 เดือน และ `ANNUAL_CHECK` ทุก 12 เดือน (ดู `domain/maintenance.go`)
- จุดเริ่มของรอบคือเวลาของงานที่ `completed` ล่าสุดของรถคันนั้น
- `status`: `overdue` (เลยกำหนด), `dueSoon` (เหลือไม่เกิน 14 วัน), `upcoming` (เหลือมากกว่า 14 วัน), `noHistory` (รถยังไม่มีงานที่เสร็จแล้ว → ได้ `CHECK_UP` 1 รายการ)
- รถที่ไม่มีที่อยู่ในรายการ `vehicles` และคำขอที่ไม่มี `vehicleId` จะไม่ถูกนำมาคิด
