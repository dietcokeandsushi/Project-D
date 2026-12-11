package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"vehicleassist/src/config"
	"vehicleassist/src/domain"
	"vehicleassist/src/infrastructure/database"
	"vehicleassist/src/infrastructure/security"
	repomongo "vehicleassist/src/interface/repositories/mongo"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config_invalid", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg.MongoURI, cfg.MongoDBName)
	if err != nil {
		slog.Error("database_connect_failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		closeContext, cancelClose := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelClose()
		_ = db.Close(closeContext)
	}()

	if err := db.EnsureIndexes(ctx); err != nil {
		slog.Error("database_index_failed", "error", err)
		os.Exit(1)
	}

	users := repomongo.NewUserRepository(db.Database)
	shops := repomongo.NewShopRepository(db.Database)
	hasher := security.NewBcryptHasher(cfg.BcryptCost)

	admin := ensureUser(ctx, users, hasher, seedUser{
		Email:    "admin@vehicleassist.local",
		Password: "Admin@1234",
		FullName: "ผู้ดูแลระบบ",
		Phone:    "020000000",
		Role:     domain.RoleAdmin,
	})

	shopOwner := ensureUser(ctx, users, hasher, seedUser{
		Email:    "somchai.shop@vehicleassist.local",
		Password: "Shop@1234",
		FullName: "สมชาย ช่างยนต์",
		Phone:    "0891112222",
		Role:     domain.RoleShopOwner,
	})

	ensureUser(ctx, users, hasher, seedUser{
		Email:    "customer@vehicleassist.local",
		Password: "Customer@1234",
		FullName: "ณัฐพล ใจดี",
		Phone:    "0812345678",
		Role:     domain.RoleCustomer,
	})

	createdShop := ensureShop(ctx, shops, seedShop{
		OwnerID:       shopOwner.ID,
		Name:          "อู่ช่างสมชาย การาจ",
		Description:   "อู่ซ่อมรถยนต์และรถจักรยานยนต์ เปิดมากว่า 15 ปี รับซ่อมเครื่องยนต์ ช่วงล่าง และระบบไฟฟ้า",
		Phone:         "021234567",
		AddressLine:   "88/9 ถนนลาดพร้าว",
		SubDistrict:   "จอมพล",
		District:      "จตุจักร",
		Province:      "กรุงเทพมหานคร",
		Longitude:     100.5597,
		Latitude:      13.8167,
		Services:      []string{"เปลี่ยนถ่ายน้ำมันเครื่อง", "ซ่อมเครื่องยนต์", "เปลี่ยนผ้าเบรก", "ปะยาง"},
		IsOpen:        true,
		QueueStatus:   domain.QueueAvailable,
		RatingAverage: 4.6,
		RatingCount:   38,
		IsVerified:    true,
	})

	ensureShop(ctx, shops, seedShop{
		OwnerID:       shopOwner.ID,
		Name:          "ร้านปั๊มยางล้อทอง",
		Description:   "บริการปะยาง เปลี่ยนยาง ตั้งศูนย์ล้อ และเปลี่ยนแบตเตอรี่รถยนต์",
		Phone:         "053444555",
		AddressLine:   "12 ถนนห้วยแก้ว",
		SubDistrict:   "สุเทพ",
		District:      "เมืองเชียงใหม่",
		Province:      "เชียงใหม่",
		Longitude:     98.9650,
		Latitude:      18.7980,
		Services:      []string{"ปะยาง", "เปลี่ยนยาง", "ตั้งศูนย์ล้อ", "เปลี่ยนแบตเตอรี่"},
		IsOpen:        true,
		QueueStatus:   domain.QueueBusy,
		RatingAverage: 4.2,
		RatingCount:   17,
		IsVerified:    false,
	})

	for _, shop := range extraShops(shopOwner.ID) {
		ensureShop(ctx, shops, shop)
	}

	if createdShop != nil && shopOwner.ShopID != createdShop.ID {
		shopOwner.ShopID = createdShop.ID
		if err := users.Update(ctx, shopOwner); err != nil {
			slog.Error("seed_owner_shop_link_failed", "error", err)
		}
	}

	symptomRepository := repomongo.NewSymptomRepository(db.Database)
	causeRepository := repomongo.NewCauseRepository(db.Database)
	serviceRepository := repomongo.NewServiceRepository(db.Database)

	ensureServices(ctx, serviceRepository, seedServices)
	symptomIDs := ensureSymptoms(ctx, symptomRepository, seedSymptoms)
	ensureCauses(ctx, causeRepository, symptomIDs, seedCauses)

	slog.Info("seed_finished", "adminId", admin.ID, "shopOwnerId", shopOwner.ID)
}

type seedUser struct {
	Email    string
	Password string
	FullName string
	Phone    string
	Role     domain.Role
}

type seedService struct {
	Code            string
	Name            string
	Description     string
	Category        string
	VehicleTypes    []domain.VehicleType
	PriceMin        int
	PriceMax        int
	DurationMinutes int
}

type seedSymptom struct {
	Code         string
	Title        string
	Description  string
	Category     string
	VehicleTypes []domain.VehicleType
}

type seedCause struct {
	SymptomCodes []string
	Title        string
	Description  string
	Severity     domain.Severity
	ServiceCodes []string
}

type seedShop struct {
	OwnerID       string
	Name          string
	Description   string
	Phone         string
	AddressLine   string
	SubDistrict   string
	District      string
	Province      string
	Longitude     float64
	Latitude      float64
	Services      []string
	IsOpen        bool
	QueueStatus   domain.QueueStatus
	RatingAverage float64
	RatingCount   int
	IsVerified    bool
}

// ensureUser creates the account only when the email is new.
func ensureUser(ctx context.Context, users domain.UserRepository, hasher domain.PasswordHasher, seed seedUser) *domain.User {
	existing, err := users.FindByEmail(ctx, seed.Email)
	if err == nil && existing != nil {
		slog.Info("seed_user_exists", "email", seed.Email)
		return existing
	}
	if err != nil && err != domain.ErrNotFound {
		slog.Error("seed_user_lookup_failed", "email", seed.Email, "error", err)
		os.Exit(1)
	}

	hash, err := hasher.Hash(seed.Password)
	if err != nil {
		slog.Error("seed_user_hash_failed", "email", seed.Email, "error", err)
		os.Exit(1)
	}

	now := time.Now().UTC()
	user := &domain.User{
		Email:        seed.Email,
		PasswordHash: hash,
		FullName:     seed.FullName,
		Phone:        seed.Phone,
		Role:         seed.Role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := users.Create(ctx, user); err != nil {
		slog.Error("seed_user_create_failed", "email", seed.Email, "error", err)
		os.Exit(1)
	}
	slog.Info("seed_user_created", "email", seed.Email)
	return user
}

// ensureShop creates the shop only when the name is new.
func ensureShop(ctx context.Context, shops domain.ShopRepository, seed seedShop) *domain.Shop {
	existing, total, err := shops.List(ctx, domain.ShopFilter{Query: seed.Name}, 1, 1)
	if err != nil {
		slog.Error("seed_shop_lookup_failed", "name", seed.Name, "error", err)
		os.Exit(1)
	}
	if total > 0 && len(existing) > 0 {
		slog.Info("seed_shop_exists", "name", seed.Name)
		return &existing[0]
	}

	now := time.Now().UTC()
	shop := &domain.Shop{
		OwnerID:       seed.OwnerID,
		Name:          seed.Name,
		Description:   seed.Description,
		Phone:         seed.Phone,
		AddressLine:   seed.AddressLine,
		SubDistrict:   seed.SubDistrict,
		District:      seed.District,
		Province:      seed.Province,
		Location:      domain.GeoPoint{Longitude: seed.Longitude, Latitude: seed.Latitude},
		Services:      seed.Services,
		IsOpen:        seed.IsOpen,
		QueueStatus:   seed.QueueStatus,
		RatingAverage: seed.RatingAverage,
		RatingCount:   seed.RatingCount,
		IsVerified:    seed.IsVerified,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := shops.Create(ctx, shop); err != nil {
		slog.Error("seed_shop_create_failed", "name", seed.Name, "error", err)
		os.Exit(1)
	}
	slog.Info("seed_shop_created", "name", seed.Name)
	return shop
}

// extraShops returns the demo shops for the remaining provinces.
// Their service names match seedServices, so the diagnosis can recommend them.
func extraShops(ownerID string) []seedShop {
	return []seedShop{
		{
			OwnerID:     ownerID,
			Name:        "อู่เจริญยนต์ การาจ",
			Description: "อู่ซ่อมรถยนต์ครบวงจร รับเครื่องยนต์ ช่วงล่าง และเบรก อยู่ติดถนนมิตรภาพ",
			Phone:       "044312345",
			AddressLine: "168 หมู่ 4 ถนนมิตรภาพ",
			SubDistrict: "หนองสาหร่าย",
			District:    "ปากช่อง",
			Province:    "นครราชสีมา",
			Longitude:   101.1841,
			Latitude:    14.7080,
			Services: []string{
				"ซ่อมเครื่องยนต์", "เปลี่ยนผ้าเบรก", "ซ่อมช่วงล่างและเปลี่ยนโช้คอัพ",
				"เปลี่ยนถ่ายน้ำมันเครื่อง", "ตรวจวินิจฉัยเครื่องยนต์",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueAvailable,
			RatingAverage: 4.7,
			RatingCount:   52,
			IsVerified:    true,
		},
		{
			OwnerID:     ownerID,
			Name:        "ศูนย์บริการรถยนต์ขอนแก่น",
			Description: "ศูนย์บริการมาตรฐาน รับตรวจเช็ก เปลี่ยนถ่าย และล้างระบบแอร์",
			Phone:       "043221456",
			AddressLine: "99 ถนนศรีจันทร์",
			SubDistrict: "ในเมือง",
			District:    "เมืองขอนแก่น",
			Province:    "ขอนแก่น",
			Longitude:   102.8360,
			Latitude:    16.4322,
			Services: []string{
				"เปลี่ยนถ่ายน้ำมันเครื่อง", "เปลี่ยนผ้าเบรก", "ตั้งศูนย์ล้อ",
				"เติมน้ำยาแอร์", "ล้างตู้แอร์", "ตรวจสภาพรถก่อนเดินทางไกล",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueBusy,
			RatingAverage: 4.3,
			RatingCount:   24,
			IsVerified:    true,
		},
		{
			OwnerID:     ownerID,
			Name:        "อู่ช่างนก ภูเก็ต",
			Description: "ช่างไฟฟ้ารถยนต์ รับซ่อมระบบไฟ ไดชาร์จ และไดสตาร์ท โดยเฉพาะ",
			Phone:       "076345678",
			AddressLine: "45/7 ถนนเทพกระษัตรี",
			SubDistrict: "ฉลอง",
			District:    "เมืองภูเก็ต",
			Province:    "ภูเก็ต",
			Longitude:   98.3380,
			Latitude:    7.8410,
			Services: []string{
				"ซ่อมเครื่องยนต์", "เปลี่ยนไดชาร์จ", "ซ่อมระบบไฟและไฟส่องสว่าง",
				"เปลี่ยนไดสตาร์ท",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueAvailable,
			RatingAverage: 4.5,
			RatingCount:   31,
			IsVerified:    true,
		},
		{
			OwnerID:     ownerID,
			Name:        "ปั๊มยางหาดใหญ่",
			Description: "ปะยาง เปลี่ยนยาง และตั้งศูนย์ล้อ เปิดทุกวันจนถึงสองทุ่ม",
			Phone:       "074555666",
			AddressLine: "220 ถนนเพชรเกษม",
			SubDistrict: "หาดใหญ่",
			District:    "หาดใหญ่",
			Province:    "สงขลา",
			Longitude:   100.4710,
			Latitude:    7.0080,
			Services: []string{
				"ปะยาง", "เปลี่ยนยางใหม่", "ตั้งศูนย์ล้อ",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueFull,
			RatingAverage: 4.1,
			RatingCount:   12,
			IsVerified:    false,
		},
		{
			OwnerID:     ownerID,
			Name:        "อู่ช่างเอก ชลบุรี",
			Description: "อู่ใกล้ท่าเรือแหลมฉบัง รับงานช่วงล่าง เบรก และบำรุงรักษาตามระยะ",
			Phone:       "038777888",
			AddressLine: "31/2 ถนนสุขุมวิท",
			SubDistrict: "ศรีราชา",
			District:    "ศรีราชา",
			Province:    "ชลบุรี",
			Longitude:   100.9200,
			Latitude:    13.1740,
			Services: []string{
				"เปลี่ยนถ่ายน้ำมันเครื่อง", "เปลี่ยนผ้าเบรก",
				"ซ่อมช่วงล่างและเปลี่ยนโช้คอัพ", "ล้างระบบน้ำหล่อเย็น",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueAvailable,
			RatingAverage: 4.4,
			RatingCount:   44,
			IsVerified:    true,
		},
		{
			OwnerID:     ownerID,
			Name:        "ร้านมอเตอร์ไซค์เชียงราย",
			Description: "ซ่อมรถจักรยานยนต์ทุกยี่ห้อ รับโซ่ สายพาน คลัตช์ และระบบไฟ",
			Phone:       "053666777",
			AddressLine: "88 ถนนพหลโยธิน",
			SubDistrict: "เวียง",
			District:    "เมืองเชียงราย",
			Province:    "เชียงราย",
			Longitude:   99.8320,
			Latitude:    19.9100,
			Services: []string{
				"ซ่อมเครื่องยนต์", "ปะยาง", "เปลี่ยนชุดคลัตช์",
				"เปลี่ยนน้ำมันเกียร์", "ซ่อมระบบไฟและไฟส่องสว่าง",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueAvailable,
			RatingAverage: 4.8,
			RatingCount:   63,
			IsVerified:    true,
		},
		{
			OwnerID:     ownerID,
			Name:        "อู่ระยองออโต้แคร์",
			Description: "รับตรวจวินิจฉัยด้วยเครื่อง งานสี และระบบแอร์รถยนต์",
			Phone:       "038222333",
			AddressLine: "77/1 ถนนสุขุมวิท",
			SubDistrict: "เนินพระ",
			District:    "เมืองระยอง",
			Province:    "ระยอง",
			Longitude:   101.2700,
			Latitude:    12.6800,
			Services: []string{
				"ตรวจวินิจฉัยเครื่องยนต์", "เปลี่ยนไดชาร์จ",
				"เติมน้ำยาแอร์", "เคาะพ่นสีและซ่อมตัวถัง",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueBusy,
			RatingAverage: 4.0,
			RatingCount:   9,
			IsVerified:    false,
		},
		{
			OwnerID:     ownerID,
			Name:        "อู่สุราษฎร์ไดนาโม",
			Description: "ช่างไฟรถยนต์โดยตรง รับไดชาร์จ ไดสตาร์ท และแบตเตอรี่",
			Phone:       "077111222",
			AddressLine: "55 ถนนตลาดใหม่",
			SubDistrict: "ตลาด",
			District:    "เมืองสุราษฎร์ธานี",
			Province:    "สุราษฎร์ธานี",
			Longitude:   99.3300,
			Latitude:    9.1380,
			Services: []string{
				"เปลี่ยนไดชาร์จ", "เปลี่ยนไดสตาร์ท",
				"ซ่อมระบบไฟและไฟส่องสว่าง", "เปลี่ยนแบตเตอรี่",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueAvailable,
			RatingAverage: 4.6,
			RatingCount:   21,
			IsVerified:    true,
		},
		{
			OwnerID:     ownerID,
			Name:        "บริการรถสไลด์ 24 ชม. พิษณุโลก",
			Description: "รถสไลด์และรถยกฉุกเฉิน เปิดตลอด 24 ชั่วโมง พร้อมพ่วงแบตเตอรี่",
			Phone:       "055333444",
			AddressLine: "12 ถนนบรมไตรโลกนารถ",
			SubDistrict: "ในเมือง",
			District:    "เมืองพิษณุโลก",
			Province:    "พิษณุโลก",
			Longitude:   100.2590,
			Latitude:    16.8210,
			Services: []string{
				"รถสไลด์และรถยกฉุกเฉิน", "เปลี่ยนแบตเตอรี่", "ปะยาง",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueAvailable,
			RatingAverage: 4.3,
			RatingCount:   15,
			IsVerified:    true,
		},
		{
			OwnerID:     ownerID,
			Name:        "อู่ช่างตี๋ อุบลราชธานี",
			Description: "อู่เครื่องยนต์และเกียร์ รับงานหนักทั้งเครื่องดีเซลและเบนซิน",
			Phone:       "045444555",
			AddressLine: "234 ถนนชยางกูร",
			SubDistrict: "ในเมือง",
			District:    "เมืองอุบลราชธานี",
			Province:    "อุบลราชธานี",
			Longitude:   104.8560,
			Latitude:    15.2440,
			Services: []string{
				"เปลี่ยนถ่ายน้ำมันเครื่อง", "ซ่อมเครื่องยนต์",
				"เปลี่ยนน้ำมันเกียร์", "เปลี่ยนชุดคลัตช์",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueFull,
			RatingAverage: 3.9,
			RatingCount:   8,
			IsVerified:    false,
		},
		{
			OwnerID:     ownerID,
			Name:        "ศูนย์ล้อและช่วงล่าง นครปฐม",
			Description: "ตั้งศูนย์ล้อด้วยเครื่องดิจิทัล เปลี่ยนยาง และงานช่วงล่าง",
			Phone:       "034555111",
			AddressLine: "9/9 ถนนเพชรเกษม",
			SubDistrict: "พระปฐมเจดีย์",
			District:    "เมืองนครปฐม",
			Province:    "นครปฐม",
			Longitude:   100.0600,
			Latitude:    13.8190,
			Services: []string{
				"ตั้งศูนย์ล้อ", "เปลี่ยนยางใหม่",
				"ซ่อมช่วงล่างและเปลี่ยนโช้คอัพ", "เปลี่ยนผ้าเบรก",
			},
			IsOpen:        true,
			QueueStatus:   domain.QueueAvailable,
			RatingAverage: 4.5,
			RatingCount:   27,
			IsVerified:    true,
		},
	}
}
