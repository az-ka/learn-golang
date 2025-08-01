# Go Function Naming

## 🔓 Public Function (Accessible from other packages)
```go
// ✅ Huruf pertama KAPITAL
func LoginUser() {}
func GetUserProfile() {}
func ConnectDatabase() {}
```

## 🔒 Private Function (Only within same package)
```go
// ✅ Huruf pertama kecil
func validatePassword() {}
func parseConfig() {}
func connectToMySQL() {}
```

## 📋 Naming Rules

### Package Name
```go
package auth        // lowercase
package database    // lowercase  
package userservice // lowercase
```

### Function Name
```go
// auth/login.go
package auth

func LoginUser() {}     // Public - PascalCase
func validateToken() {} // Private - camelCase
```

### Usage Example
```go
// main.go
import "project/auth"

func main() {
    auth.LoginUser()     // ✅ Accessible
    auth.validateToken() // ❌ Error - private
}
```

---
**Rule**: 
- **Package**: lowercase (`auth`, `database`)
- **Public func**: PascalCase (`LoginUser()`, `ConnectDatabase()`)
- **Private func**: camelCase (`validatePassword()`, `parseConfig()`)
