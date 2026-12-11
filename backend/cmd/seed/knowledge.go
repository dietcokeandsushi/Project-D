package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"vehicleassist/src/domain"
)

var seedServices = []seedService{
	{
		Code:            "TIRE_PATCH",
		Name:            "ปะยาง",
		Description:     "ปะยางรถยนต์หรือรถจักรยานยนต์",
		Category:        "tires",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        150,
		PriceMax:        400,
		DurationMinutes: 30,
	},
	{
		Code:            "TIRE_REPLACE",
		Name:            "เปลี่ยนยางใหม่",
		Description:     "เปลี่ยนยางพร้อมถอดและใส่ล้อ",
		Category:        "tires",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        1200,
		PriceMax:        4500,
		DurationMinutes: 45,
	},
	{
		Code:            "BATTERY_REPLACE",
		Name:            "เปลี่ยนแบตเตอรี่",
		Description:     "เปลี่ยนแบตเตอรี่และตรวจระบบชาร์จ",
		Category:        "battery",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        1800,
		PriceMax:        4500,
		DurationMinutes: 30,
	},
	{
		Code:            "BRAKE_PAD_REPLACE",
		Name:            "เปลี่ยนผ้าเบรก",
		Description:     "เปลี่ยนผ้าเบรกหน้าและตรวจระบบเบรก",
		Category:        "brakes",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        800,
		PriceMax:        2500,
		DurationMinutes: 60,
	},
	{
		Code:            "OIL_CHANGE",
		Name:            "เปลี่ยนถ่ายน้ำมันเครื่อง",
		Description:     "เปลี่ยนน้ำมันเครื่องและไส้กรอง",
		Category:        "engine",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        700,
		PriceMax:        1800,
		DurationMinutes: 45,
	},
	{
		Code:            "ENGINE_DIAGNOSE",
		Name:            "ตรวจวินิจฉัยเครื่องยนต์",
		Description:     "เสียบเครื่องตรวจ วิเคราะห์อาการ และสรุปสาเหตุ",
		Category:        "engine",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        300,
		PriceMax:        800,
		DurationMinutes: 30,
	},
	{
		Code:            "COOLANT_FLUSH",
		Name:            "ล้างระบบน้ำหล่อเย็น",
		Description:     "ล้างหม้อน้ำและเปลี่ยนน้ำหล่อเย็นใหม่",
		Category:        "cooling",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        600,
		PriceMax:        1500,
		DurationMinutes: 60,
	},
	{
		Code:            "WHEEL_ALIGN",
		Name:            "ตั้งศูนย์ล้อ",
		Description:     "ตั้งศูนย์ล้อหน้าหลังและตรวจช่วงล่าง",
		Category:        "suspension",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar},
		PriceMin:        400,
		PriceMax:        900,
		DurationMinutes: 40,
	},
	{
		Code:            "STARTER_REPLACE",
		Name:            "เปลี่ยนไดสตาร์ท",
		Description:     "เปลี่ยนไดสตาร์ทใหม่พร้อมตรวจระบบไฟสตาร์ท",
		Category:        "engine",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        2500,
		PriceMax:        6500,
		DurationMinutes: 120,
	},
	{
		Code:            "ALTERNATOR_REPLACE",
		Name:            "เปลี่ยนไดชาร์จ",
		Description:     "เปลี่ยนไดชาร์จและตรวจการชาร์จไฟทั้งระบบ",
		Category:        "electrical",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar},
		PriceMin:        2800,
		PriceMax:        7500,
		DurationMinutes: 120,
	},
	{
		Code:            "LIGHT_FIX",
		Name:            "ซ่อมระบบไฟและไฟส่องสว่าง",
		Description:     "ตรวจหลอด ฟิวส์ และสายไฟที่ชำรุด",
		Category:        "electrical",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        300,
		PriceMax:        1200,
		DurationMinutes: 60,
	},
	{
		Code:            "AIRCON_RECHARGE",
		Name:            "เติมน้ำยาแอร์",
		Description:     "ตรวจแรงดันและเติมน้ำยาแอร์ให้ได้ระดับ",
		Category:        "aircon",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar},
		PriceMin:        900,
		PriceMax:        2000,
		DurationMinutes: 60,
	},
	{
		Code:            "AIRCON_CLEAN",
		Name:            "ล้างตู้แอร์",
		Description:     "ล้างตู้แอร์และเปลี่ยนไส้กรองแอร์",
		Category:        "aircon",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar},
		PriceMin:        1200,
		PriceMax:        2800,
		DurationMinutes: 90,
	},
	{
		Code:            "TRANS_FLUID",
		Name:            "เปลี่ยนน้ำมันเกียร์",
		Description:     "เปลี่ยนน้ำมันเกียร์และตรวจการทำงานของเกียร์",
		Category:        "transmission",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        1200,
		PriceMax:        3200,
		DurationMinutes: 60,
	},
	{
		Code:            "CLUTCH_REPLACE",
		Name:            "เปลี่ยนชุดคลัตช์",
		Description:     "เปลี่ยนชุดคลัตช์พร้อมตรวจระบบส่งกำลัง",
		Category:        "transmission",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        4500,
		PriceMax:        12000,
		DurationMinutes: 240,
	},
	{
		Code:            "SUSPENSION_FIX",
		Name:            "ซ่อมช่วงล่างและเปลี่ยนโช้คอัพ",
		Description:     "เปลี่ยนโช้คอัพ บูช และตรวจช่วงล่างทั้งคัน",
		Category:        "suspension",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        1500,
		PriceMax:        6000,
		DurationMinutes: 180,
	},
	{
		Code:            "BODY_DENT",
		Name:            "เคาะพ่นสีและซ่อมตัวถัง",
		Description:     "เคาะขึ้นรูป ปรับสี และพ่นสีตัวถัง",
		Category:        "body",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        1500,
		PriceMax:        8000,
		DurationMinutes: 240,
	},
	{
		Code:            "CHECKUP",
		Name:            "ตรวจสภาพรถก่อนเดินทางไกล",
		Description:     "ตรวจ 30 จุด ทั้งเครื่องยนต์ เบรก ยาง และระบบไฟ",
		Category:        "inspection",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        500,
		PriceMax:        1200,
		DurationMinutes: 60,
	},
	{
		Code:            "TOW_SERVICE",
		Name:            "รถสไลด์และรถยกฉุกเฉิน",
		Description:     "รับส่งรถที่ขับต่อไม่ได้ ครอบคลุมในเขตเมือง",
		Category:        "emergency",
		VehicleTypes:    []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
		PriceMin:        800,
		PriceMax:        2500,
		DurationMinutes: 45,
	},
}

var seedSymptoms = []seedSymptom{
	{
		Code:         "ENG_START",
		Title:        "สตาร์ทไม่ติด",
		Description:  "เปิดกุญแจแล้วเครื่องไม่ติด หรือสตาร์ทติดยาก",
		Category:     "engine",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "ENG_NOISE",
		Title:        "เครื่องยนต์มีเสียงผิดปกติ",
		Description:  "ได้ยินเสียงเคาะ เสียงดัง หรือเสียงแหลมจากห้องเครื่อง",
		Category:     "engine",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "DASH_WARNING",
		Title:        "มีไฟเตือนบนหน้าปัด",
		Description:  "ไฟเตือนเครื่องยนต์ แบตเตอรี่ หรือระบบอื่นติดค้างบนหน้าปัด",
		Category:     "electrical",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "BRAKE_SOFT",
		Title:        "เบรกไม่ค่อยอยู่",
		Description:  "แป้นเบรกนุ่มหรือยวบ มีเสียงดังเวลาเบรก และระยะเบรกยาวขึ้น",
		Category:     "brakes",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "TIRE_FLAT",
		Title:        "ยางแบนหรือยางรั่ว",
		Description:  "ลมยางอ่อนเร็ว รถเอียง หรือได้ยินเสียงลมรั่ว",
		Category:     "tires",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "OVERHEAT",
		Title:        "เครื่องร้อนจัด",
		Description:  "เข็มอุณหภูมิขึ้นสูง มีควันหรือกลิ่นไหม้จากห้องเครื่อง",
		Category:     "cooling",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "BRAKE_NOISE",
		Title:        "มีเสียงดังเวลาเบรก",
		Description:  "ได้ยินเสียงหวีดหรือเสียงครูดทุกครั้งที่เหยียบเบรก",
		Category:     "brakes",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "STEER_VIBRATE",
		Title:        "พวงมาลัยสั่นหรือรถเอียง",
		Description:  "พวงมาลัยสั่นที่ความเร็วสูง หรือรถวิ่งเอียงไปข้างหนึ่ง",
		Category:     "suspension",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "SUSP_NOISE",
		Title:        "มีเสียงดังจากล้อหรือช่วงล่าง",
		Description:  "ได้ยินเสียงกุกกักตอนผ่านทางขรุขระ หรือเสียงครางจากล้อ",
		Category:     "suspension",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "AC_NOT_COLD",
		Title:        "แอร์ไม่เย็น",
		Description:  "แอร์เป่าลมแต่ไม่เย็น หรือเย็นเฉพาะตอนรถวิ่ง",
		Category:     "aircon",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar},
	},
	{
		Code:         "LIGHT_OUT",
		Title:        "ไฟหน้าไฟท้ายไม่ติด",
		Description:  "ไฟส่องสว่างด้านใดด้านหนึ่งไม่ติด หรือไฟกะพริบไม่ปกติ",
		Category:     "electrical",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "BATT_DRAIN",
		Title:        "แบตเตอรี่หมดเร็ว",
		Description:  "จอดทิ้งไว้ไม่นานแบตเตอรี่หมด ต้องพ่วงบ่อยครั้ง",
		Category:     "electrical",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "TRANS_SLIP",
		Title:        "เกียร์กระตุกหรือเปลี่ยนเกียร์ช้า",
		Description:  "รอบเครื่องขึ้นแต่รถไม่ไป หรือเกียร์เปลี่ยนช้ากว่าปกติ",
		Category:     "transmission",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "CHAIN_LOOSE",
		Title:        "โซ่หรือสายพานหลวม",
		Description:  "โซ่หย่อน มีเสียงดัง หรือสะบัดขณะวิ่ง",
		Category:     "transmission",
		VehicleTypes: []domain.VehicleType{domain.VehicleMotorcycle},
	},
	{
		Code:         "IDLE_UNSTABLE",
		Title:        "รอบเครื่องเดินไม่นิ่ง",
		Description:  "รอบเครื่องขึ้นลงเอง หรือดับเวลาจอดติดไฟแดง",
		Category:     "engine",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "SMOKE_EXHAUST",
		Title:        "มีควันขาวหรือควันดำจากท่อไอเสีย",
		Description:  "เห็นควันผิดปกติจากท่อไอเสีย หรือมีกลิ่นน้ำมันไหม้",
		Category:     "engine",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "OIL_LEAK",
		Title:        "น้ำมันเครื่องรั่ว",
		Description:  "มีคราบน้ำมันใต้รถ หรือระดับน้ำมันเครื่องลดเร็ว",
		Category:     "engine",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
	{
		Code:         "TIRE_UNEVEN",
		Title:        "ยางสึกไม่สม่ำเสมอ",
		Description:  "ดอกยางสึกด้านเดียว หรือดอกยางสึกไม่เท่ากันทั้งเส้น",
		Category:     "tires",
		VehicleTypes: []domain.VehicleType{domain.VehicleCar, domain.VehicleMotorcycle},
	},
}

var seedCauses = []seedCause{
	{
		SymptomCodes: []string{"ENG_START", "DASH_WARNING"},
		Title:        "แบตเตอรี่อ่อนหรือเสื่อมสภาพ",
		Description:  "แรงดันไฟไม่พอทำให้สตาร์ทไม่ติด และมีไฟเตือนแบตเตอรี่ขึ้นบนหน้าปัด",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"BATTERY_REPLACE"},
	},
	{
		SymptomCodes: []string{"ENG_START"},
		Title:        "ไดสตาร์ทหรือระบบสตาร์ทเสีย",
		Description:  "ได้ยินเสียงกึก ๆ แต่เครื่องไม่หมุน อาจมาจากไดสตาร์ทหรือรีเลย์",
		Severity:     domain.SeverityHigh,
		ServiceCodes: []string{"STARTER_REPLACE", "ENGINE_DIAGNOSE"},
	},
	{
		SymptomCodes: []string{"ENG_START", "ENG_NOISE"},
		Title:        "หัวเทียนหรือระบบจุดระเบิดเสื่อม",
		Description:  "สตาร์ทติดยาก เครื่องสั่น และมีเสียงผิดปกติจากการเผาไหม้ไม่สมบูรณ์",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"ENGINE_DIAGNOSE"},
	},
	{
		SymptomCodes: []string{"BRAKE_SOFT"},
		Title:        "ผ้าเบรกสึกหรือน้ำมันเบรกพร่อง",
		Description:  "ผ้าเบรกบางลงหรือมีลมในระบบเบรก ทำให้เบรกไม่ค่อยอยู่",
		Severity:     domain.SeverityCritical,
		ServiceCodes: []string{"BRAKE_PAD_REPLACE"},
	},
	{
		SymptomCodes: []string{"TIRE_FLAT"},
		Title:        "ยางรั่วหรือยางเสื่อมสภาพ",
		Description:  "มีวัสดุตำยาง ดอกยางสึก หรือวาล์วลมเสื่อม ทำให้ลมรั่ว",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"TIRE_PATCH", "TIRE_REPLACE"},
	},
	{
		SymptomCodes: []string{"OVERHEAT"},
		Title:        "ระบบระบายความร้อนผิดปกติ",
		Description:  "น้ำหล่อเย็นพร่อง หม้อน้ำตัน หรือพัดลมไม่ทำงาน ทำให้เครื่องร้อนจัด",
		Severity:     domain.SeverityHigh,
		ServiceCodes: []string{"COOLANT_FLUSH", "ENGINE_DIAGNOSE"},
	},
	{
		SymptomCodes: []string{"ENG_NOISE"},
		Title:        "สายพานหรือตลับลูกปืนสึก",
		Description:  "สายพานหย่อนหรือตลับลูกปืนสึก ทำให้มีเสียงดังจากห้องเครื่อง",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"ENGINE_DIAGNOSE"},
	},
	{
		SymptomCodes: []string{"BRAKE_NOISE", "BRAKE_SOFT"},
		Title:        "ผ้าเบรกสึกหรือจานเบรกบิดเบี้ยว",
		Description:  "ผ้าเบรกบางหรือจานเบรกบิด ทำให้มีเสียงหวีดและเบรกไม่นิ่ง",
		Severity:     domain.SeverityCritical,
		ServiceCodes: []string{"BRAKE_PAD_REPLACE"},
	},
	{
		SymptomCodes: []string{"STEER_VIBRATE"},
		Title:        "ล้อและยางไม่สมดุล",
		Description:  "ล้อไม่สมดุลหรือตั้งศูนย์ล้อผิด ทำให้พวงมาลัยสั่นที่ความเร็วสูง",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"WHEEL_ALIGN", "SUSPENSION_FIX"},
	},
	{
		SymptomCodes: []string{"SUSP_NOISE", "STEER_VIBRATE"},
		Title:        "โช้คอัพหรือบูชช่วงล่างเสื่อม",
		Description:  "โช้คอัพหรือบูชช่วงล่างสึก ทำให้มีเสียงดังและรถไม่นุ่ม",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"SUSPENSION_FIX"},
	},
	{
		SymptomCodes: []string{"AC_NOT_COLD"},
		Title:        "น้ำยาแอร์พร่องหรือคอมเพรสเซอร์อ่อน",
		Description:  "น้ำยาแอร์รั่วหรือคอมเพรสเซอร์ทำงานไม่เต็มที่ แอร์จึงไม่เย็น",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"AIRCON_RECHARGE", "AIRCON_CLEAN"},
	},
	{
		SymptomCodes: []string{"LIGHT_OUT"},
		Title:        "หลอดขาดหรือฟิวส์และสายไฟชำรุด",
		Description:  "หลอดไฟขาด ฟิวส์ขาด หรือขั้วสายไฟหลวม ทำให้ไฟไม่ติด",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"LIGHT_FIX"},
	},
	{
		SymptomCodes: []string{"BATT_DRAIN", "DASH_WARNING"},
		Title:        "ไดชาร์จเสื่อมหรือมีกระแสไฟรั่ว",
		Description:  "ไดชาร์จชาร์จไฟไม่พอ หรือมีไฟรั่วในระบบ ทำให้แบตเตอรี่หมดเร็ว",
		Severity:     domain.SeverityHigh,
		ServiceCodes: []string{"ALTERNATOR_REPLACE", "BATTERY_REPLACE"},
	},
	{
		SymptomCodes: []string{"TRANS_SLIP"},
		Title:        "น้ำมันเกียร์เสื่อมหรือคลัตช์สึก",
		Description:  "น้ำมันเกียร์เสื่อมสภาพหรือผ้าคลัตช์สึก ทำให้เกียร์กระตุก",
		Severity:     domain.SeverityHigh,
		ServiceCodes: []string{"TRANS_FLUID", "CLUTCH_REPLACE"},
	},
	{
		SymptomCodes: []string{"CHAIN_LOOSE"},
		Title:        "โซ่หย่อนหรือสเตอร์สึก",
		Description:  "โซ่หย่อนหรือสเตอร์สึก ทำให้มีเสียงดังและส่งกำลังไม่เต็มที่",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"ENGINE_DIAGNOSE"},
	},
	{
		SymptomCodes: []string{"IDLE_UNSTABLE", "ENG_START"},
		Title:        "หัวเทียนหรือระบบไอเดิลเสื่อม",
		Description:  "หัวเทียนเสื่อมหรือลิ้นไอเดิลสกปรก ทำให้รอบเครื่องเดินไม่นิ่ง",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"ENGINE_DIAGNOSE", "OIL_CHANGE"},
	},
	{
		SymptomCodes: []string{"SMOKE_EXHAUST"},
		Title:        "แหวนลูกสูบสึกหรือหัวฉีดผิดปกติ",
		Description:  "แหวนลูกสูบสึกหรือหัวฉีดจ่ายน้ำมันเกิน ทำให้มีควันผิดปกติ",
		Severity:     domain.SeverityHigh,
		ServiceCodes: []string{"ENGINE_DIAGNOSE"},
	},
	{
		SymptomCodes: []string{"OIL_LEAK"},
		Title:        "ปะเก็นหรือซีลน้ำมันเสื่อม",
		Description:  "ปะเก็นฝาสูบหรือซีลข้อเหวี่ยงเสื่อม ทำให้น้ำมันเครื่องรั่ว",
		Severity:     domain.SeverityHigh,
		ServiceCodes: []string{"ENGINE_DIAGNOSE", "OIL_CHANGE"},
	},
	{
		SymptomCodes: []string{"TIRE_UNEVEN"},
		Title:        "ตั้งศูนย์ล้อผิดหรือช่วงล่างสึก",
		Description:  "มุมล้อผิดหรือช่วงล่างสึก ทำให้ยางสึกไม่สม่ำเสมอ",
		Severity:     domain.SeverityMedium,
		ServiceCodes: []string{"WHEEL_ALIGN", "TIRE_REPLACE"},
	},
}

// ensureServices creates the catalog items that do not exist yet.
func ensureServices(ctx context.Context, repo domain.ServiceRepository, seeds []seedService) {
	codes := []string{}
	for _, seed := range seeds {
		codes = append(codes, seed.Code)
	}

	existing, err := repo.FindByCodes(ctx, codes)
	if err != nil {
		slog.Error("seed_service_lookup_failed", "error", err)
		os.Exit(1)
	}

	found := map[string]bool{}
	for _, service := range existing {
		found[service.Code] = true
	}

	for _, seed := range seeds {
		if found[seed.Code] {
			slog.Info("seed_service_exists", "code", seed.Code)
			continue
		}

		now := time.Now().UTC()
		service := &domain.Service{
			Code:            seed.Code,
			Name:            seed.Name,
			Description:     seed.Description,
			Category:        seed.Category,
			VehicleTypes:    seed.VehicleTypes,
			PriceMin:        seed.PriceMin,
			PriceMax:        seed.PriceMax,
			DurationMinutes: seed.DurationMinutes,
			IsActive:        true,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := repo.Create(ctx, service); err != nil {
			slog.Error("seed_service_create_failed", "code", seed.Code, "error", err)
			os.Exit(1)
		}
		slog.Info("seed_service_created", "code", seed.Code)
	}
}

// ensureSymptoms creates the symptoms that do not exist yet and returns code to ID.
func ensureSymptoms(ctx context.Context, repo domain.SymptomRepository, seeds []seedSymptom) map[string]string {
	existing, _, err := repo.List(ctx, domain.SymptomFilter{IncludeInactive: true}, 1, 200)
	if err != nil {
		slog.Error("seed_symptom_lookup_failed", "error", err)
		os.Exit(1)
	}

	idsByCode := map[string]string{}
	for _, symptom := range existing {
		idsByCode[symptom.Code] = symptom.ID
	}

	for _, seed := range seeds {
		if _, ok := idsByCode[seed.Code]; ok {
			slog.Info("seed_symptom_exists", "code", seed.Code)
			continue
		}

		now := time.Now().UTC()
		symptom := &domain.Symptom{
			Code:         seed.Code,
			Title:        seed.Title,
			Description:  seed.Description,
			Category:     seed.Category,
			VehicleTypes: seed.VehicleTypes,
			IsActive:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := repo.Create(ctx, symptom); err != nil {
			slog.Error("seed_symptom_create_failed", "code", seed.Code, "error", err)
			os.Exit(1)
		}
		idsByCode[seed.Code] = symptom.ID
		slog.Info("seed_symptom_created", "code", seed.Code)
	}
	return idsByCode
}

// ensureCauses creates the causes that do not exist yet.
func ensureCauses(ctx context.Context, repo domain.CauseRepository, symptomIDs map[string]string, seeds []seedCause) {
	for _, seed := range seeds {
		ids := []string{}
		for _, code := range seed.SymptomCodes {
			id, ok := symptomIDs[code]
			if !ok {
				slog.Warn("seed_cause_skipped_missing_symptom", "code", code)
				continue
			}
			ids = append(ids, id)
		}
		if len(ids) == 0 {
			continue
		}

		existing, err := repo.FindBySymptomIDs(ctx, ids)
		if err != nil {
			slog.Error("seed_cause_lookup_failed", "title", seed.Title, "error", err)
			os.Exit(1)
		}

		alreadyExists := false
		for _, cause := range existing {
			if cause.Title == seed.Title {
				alreadyExists = true
				break
			}
		}
		if alreadyExists {
			slog.Info("seed_cause_exists", "title", seed.Title)
			continue
		}

		now := time.Now().UTC()
		cause := &domain.Cause{
			SymptomIDs:   ids,
			Title:        seed.Title,
			Description:  seed.Description,
			Severity:     seed.Severity,
			ServiceCodes: seed.ServiceCodes,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := repo.Create(ctx, cause); err != nil {
			slog.Error("seed_cause_create_failed", "title", seed.Title, "error", err)
			os.Exit(1)
		}
		slog.Info("seed_cause_created", "title", seed.Title)
	}
}
