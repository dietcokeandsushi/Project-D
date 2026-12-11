# AGENTS.md — กฎของโปรเจกต์ Vehicle Assist

อ่านไฟล์นี้ก่อนแก้โค้ดทุกครั้ง

## Stack

- Backend: Go 1.27 (`backend/`), REST ที่ `/api/v1`, MongoDB
- Frontend: Flutter (จะอยู่ที่ `frontend/` เมื่อเริ่ม)

## กฎ backend

1. แยกชั้น: `src/domain` (ไม่มี dependency ภายนอก) → `src/usecases` → `src/interface` → `src/infrastructure`
2. Handler บาง: อ่าน request ➔ เรียก usecase ➔ แปลง DTO ห้ามใส่ business rule ใน handler
3. กฎ validation อยู่ที่ usecase ที่เดียว คืน `domain.ValidationError` (422)
4. JSON ออกเป็น `camelCase`, list คืน `PagedResult` (`items`, `totalCount`, `page`, `pageSize`)
5. Error เป็น RFC 7807 + `correlationId` (`writeProblem`)
6. ตรวจสิทธิ์เจ้าของข้อมูลทุก endpoint ที่แตะข้อมูลส่วนตัว (IDOR)
7. ห้าม hardcode ค่า config/ความลับ ใช้ `src/config` + `.env` / `.env.local`
8. ใช้ slog เท่านั้น ห้าม log รหัสผ่าน/token/connection string
9. เขียนแบบ junior-friendly: `if/else`, early return, ไม่ over-engineer

## คำสั่งที่ใช้

```bash
cd backend
export PATH="/c/Users/liz/sdk/go/bin:$PATH"
gofmt -l -w . && go vet ./... && go build ./...
go run ./cmd/seed
go run ./cmd/api
```

## ลำดับงาน

DB ➔ BE ➔ FE ห้ามทำ UI ด้วย mock data ก่อน API จริงพร้อม
