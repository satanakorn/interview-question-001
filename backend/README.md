# Backend

Golang + Gin + GORM + PostgreSQL

## โครงสร้าง

```
backend/
├── config/         เชื่อม database
├── models/         struct ตาราง people
├── repositories/   query database
├── services/       business logic คำนวณอายุ
├── controllers/    รับ request ส่ง response
├── routes/         กำหนด url
├── docs/           swagger (auto generate)
└── main.go
```

อายุไม่เก็บใน database คำนวณใน service ด้วย ปีปัจจุบัน - ปีเกิด

## วิธีรัน

1. รัน postgres ก่อน (จาก root project)
```
docker compose up -d
```

2. copy ไฟล์ env
```
copy .env.example .env
```

3. ติดตั้ง dependency แล้วรัน
```
go mod tidy
go run main.go
```

รันที่ port 8080

Swagger UI
```
http://localhost:8080/swagger/index.html
```

สร้าง swagger docs ใหม่ (หลังแก้ annotation)
```
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g main.go -o docs
```

## API

GET /api/persons?page=1&pageSize=10
- ดึงรายการแบบแบ่งหน้า เรียง id จากน้อยไปมาก
- response: items, total, page, pageSize

GET /api/persons/:id
- ดึงรายการตาม id

POST /api/persons
- เพิ่มข้อมูล
- body: firstName, lastName, birthDate (YYYY-MM-DD), address

## env

ใช้กับ Docker (`docker compose up -d`) ให้ค่าตรงกับ `docker-compose.yml`

```
copy .env.example .env
```

```
PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=person_management
DB_SSLMODE=disable
DB_TIMEZONE=Asia/Bangkok

CORS_ALLOW_ORIGINS=http://localhost:4200
CORS_ALLOW_METHODS=GET,POST,OPTIONS
CORS_ALLOW_HEADERS=Origin,Content-Type,Accept
```

DB_HOST ใช้ `localhost` เพราะ backend รันบนเครื่อง แล้วต่อเข้า Docker ที่ port 5432