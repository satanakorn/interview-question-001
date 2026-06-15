# interview-question-001

Person Management  
Golang + Angular + PostgreSQL  
ชื่อ package ใช้ person-management.com

## โครงสร้าง

```
interview-question-001/
├── backend/
├── frontend/
└── docker-compose.yml
```

Backend แยก layer: routes -> controllers -> services -> repositories

## วิธีรัน

1. เปิด Docker Desktop

2. ตั้งค่า pgAdmin (ครั้งแรก)
```
copy pgadmin\servers.json.example pgadmin\servers.json
```

3. รัน database
```
docker compose up -d
```

4. รัน backend (terminal 1)
```
cd backend
copy .env.example .env
go mod tidy
go run main.go
```
รันที่ http://localhost:8080

5. รัน frontend (terminal 2)
```
cd frontend
copy .env.example .env
npm install
npm start
```
เปิด http://localhost:4200

## ดู database ผ่าน browser (ไม่บังคับ)

รัน `docker compose up -d` แล้วเปิด
```
http://localhost:5050
```

login
```
email: admin@person-management.com
password: admin
```

server `person-management` ตั้งให้อัตโนมัติจาก `pgadmin/servers.json` (copy จาก `pgadmin/servers.json.example`)

ดูตารางที่
```
Servers > person-management > Databases > person_management > Schemas > public > Tables > people
```

ถ้า error ตอน docker up ให้ลบโฟลเดอร์ `pgadmin/pgpass` กับ `pgadmin/servers.json` ถ้ามันกลายเป็น directory แล้วรัน `docker compose up -d` ใหม่

ตาราง `people` ถูกสร้างตอนรัน backend (`go run main.go`) ครั้งแรก

## API

GET    /api/persons?page=1&pageSize=10
GET    /api/persons/:id
POST   /api/persons

POST body ตัวอย่าง
```json
{
  "firstName": "สมชาย",
  "lastName": "ใจดี",
  "birthDate": "1990-05-15",
  "address": "กรุงเทพมหานคร"
}
```
