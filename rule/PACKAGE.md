# Go Package Best Practices

## 📦 Naming Convention
- **Lowercase only**: `userservice`, `auth`, `database`
- **Singkat & jelas**: `http` bukan `httphandler`
- **Hindari generic**: `util`, `common`, `helper`

## 📁 Struktur Folder
```
project/
├── main.go (package main)
├── auth/
│   └── login.go (package auth)
├── database/
│   ├── connection.go (package database)
│   └── mysql/
│       └── driver.go (package mysql)
└── userservice/
    ├── user.go (package userservice)
    └── profile.go (package userservice)
```

## ⚡ Aturan Emas
- **1 folder = 1 package**
- **1 file = 1 package** (tidak bisa multi package per file)
- **Nama package = nama folder** (biasanya)
- **Function public = huruf kapital**

## 📥 Import
```go
import (
    "project/auth"
    "project/database/mysql"
    dbconn "project/database"  // alias jika perlu
)
```

## ❌ Hindari
- CamelCase package names
- Generic names (`util`, `common`)
- Nested package names (`package auth/login`)

---
**Rule**: lowercase, descriptive, 1 folder = 1 package
