# Testing Documentation

Dokumen ini menjelaskan struktur dan cara menjalankan test suite untuk project Management Produk Multi-Tenant.

## Struktur Test Files

### 1. Repository Layer Tests

#### `repository/autentikasi_repository_impl_test.go`
Tests untuk Repository Authentication yang memiliki 3 main methods:
- **TestCreateDb_Success**: Test membuat database baru
- **TestCreateDb_CreateDatabaseError**: Test error saat membuat database
- **TestCreateUser_Success**: Test membuat user/tenant baru
- **TestCreateUser_InsertError**: Test error saat insert
- **TestGetUser_Success**: Test mengambil data user
- **TestGetUser_NotFound**: Test user tidak ditemukan
- **TestGetUser_QueryError**: Test query error

#### `repository/produk_repository_impl_test.go`
Tests untuk Repository Produk dengan coverage:
- **TestGetAllProduk_Success**: Test ambil semua produk dengan pagination
- **TestGetAllProduk_Empty**: Test saat tidak ada produk
- **TestCreateProduk_Success**: Test buat produk baru
- **TestGetById_Success**: Test ambil produk by ID
- **TestDelete_Success**: Test hapus produk
- **TestUpdate_Success**: Test update produk
- **TestCountProduk_Success**: Test hitung total produk

#### `repository/tenant_repository_impl_test.go`
Tests untuk Repository Tenant:
- **TestGetInfoTenant_Success**: Test ambil info tenant by API key
- **TestGetInfoTenant_NotFound**: Test tenant tidak ditemukan
- **TestGetInfoTenant_QueryError**: Test error query

### 2. Service Layer Tests

#### `service/autentikasi_service_impl_test.go`
Tests untuk Authentication Service:
- **TestRegistrasi_Success**: Test registrasi tenant baru
- **TestRegistrasi_CreateUserError**: Test error pada pembuatan user
- **TestRegistrasi_CreateDbError**: Test error pada pembuatan database
- **TestLogin_Success**: Test login dengan password benar
- **TestLogin_WrongPassword**: Test login dengan password salah
- **TestLogin_UserNotFound**: Test login user tidak ditemukan
- **TestLogin_TransactionError**: Test error transaksi

#### `service/produk_service_impl_test.go`
Tests untuk Produk Service:
- **TestGetAllProdukService_Success**: Test ambil semua produk
- **TestGetAllProdukService_Empty**: Test saat tidak ada produk
- **TestCreateProdukService_Success**: Test membuat produk
- **TestCreateProdukService_Error**: Test error membuat produk
- **TestGetByIdService_Success**: Test ambil produk by ID
- **TestGetByIdService_NotFound**: Test produk tidak ditemukan
- **TestDeleteProdukService_Success**: Test hapus produk
- **TestDeleteProdukService_Error**: Test error hapus
- **TestUpdateProdukService_Success**: Test update produk

#### `service/tenant_service_impl_test.go`
Tests untuk Tenant Service:
- **TestGetInfoTenant_Success**: Test ambil info tenant
- **TestGetInfoTenant_NotFound**: Test tenant tidak ditemukan
- **TestGetInfoTenant_Error**: Test database error

#### `service/autentikasi_service_test.go` (Updated)
Integration test templates (commented) untuk testing dengan database real:
- `TestRegistrasiIntegration`: Integration test registrasi
- `TestLoginIntegration`: Integration test login

### 3. Controller Layer Tests

#### `controller/autentikasi_controller_unit_test.go`
Tests untuk Authentication Controller:
- **TestLoginController_Success**: Test login endpoint success
- **TestLoginController_InvalidRequest**: Test login dengan invalid request
- **TestRegisterController_Success**: Test register endpoint success
- **TestRegisterController_Error**: Test register error
- **TestLoginView_NotAuthenticated**: Test login page render
- **TestRegisterView_NotAuthenticated**: Test register page render
- **TestLogout_WithSession**: Test logout

#### `controller/produk_controller_test.go`
Tests untuk Produk Controller:
- **TestGetProduk_Success**: Test GET /produk
- **TestGetProduk_Empty**: Test GET /produk empty result
- **TestCreateProduk_Success**: Test POST /produk
- **TestCreateProduk_InvalidInput**: Test POST dengan invalid input
- **TestGetById_Success**: Test GET /produk/:id
- **TestGetById_NotFound**: Test GET /produk/:id not found
- **TestDelete_Success**: Test DELETE /produk/:id
- **TestUpdate_Success**: Test PUT /produk/:id

### 4. Helper Layer Tests

#### `helper/helper_test.go`
Tests untuk Helper Functions:
- **TestGenerateApiKey_ValidLength**: Test API key generation dengan valid length
- **TestGenerateApiKey_DifferentLengths**: Test dengan berbagai length
- **TestGenerateApiKey_UniqueKeys**: Test API keys unique
- **TestGenerateApiKey_ValidHex**: Test API key adalah valid hex string
- **TestValidateDBName_Valid**: Test valid database names
- **TestValidateDBName_Invalid**: Test invalid database names
- **TestIsValidEmail_Valid**: Test valid email validation
- **TestIsValidEmail_Invalid**: Test invalid email validation

## Cara Menjalankan Tests

### Run Semua Tests
```bash
go test ./...
```

### Run Tests dengan Coverage
```bash
go test ./... -cover
```

### Run Tests dengan Detail Coverage Report
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Run Specific Test Package
```bash
# Repository tests
go test ./repository/...

# Service tests
go test ./service/...

# Controller tests
go test ./controller/...

# Helper tests
go test ./helper/...
```

### Run Specific Test Function
```bash
go test -run TestCreateUser_Success ./repository/
```

### Run Tests dengan Verbose Output
```bash
go test ./... -v
```

### Run Tests dengan Race Detector
```bash
go test ./... -race
```

### Run Tests dengan Timeout
```bash
go test ./... -timeout 30s
```

## Mocking Strategy

Project menggunakan beberapa strategi mocking:

### 1. Database Mocking (go-sqlmock)
Menggunakan library `github.com/DATA-DOG/go-sqlmock` untuk mock database operations:

```go
db, mock, err := sqlmock.New()
defer db.Close()

// Setup mock expectations
mock.ExpectQuery("SELECT ...").
    WithArgs(...).
    WillReturnRows(rows)
```

### 2. Interface Mocking
Membuat mock structs yang implement interfaces untuk service & repository:

```go
type mockProdukRepository struct {
    getAllFn func(ctx context.Context, tx *sql.Tx, limit int, offset int) ([]domain.Produk, error)
}

func (m *mockProdukRepository) GetAllProduk(...) {
    return m.getAllFn(...)
}
```

### 3. HTTP Testing (net/http/httptest)
Untuk controller tests menggunakan Fiber's built-in testing:

```go
app := fiber.New()
app.Post("/login", controller.Login)

req := httptest.NewRequest(http.MethodPost, "/login", body)
resp, _ := app.Test(req)
```

## Testing Best Practices

1. **Isolations**: Setiap test independent dan tidak bergantung pada test lain
2. **Clarity**: Test names jelas menjelaskan apa yang di-test
3. **Coverage**: Covering positive cases, negative cases, dan error scenarios
4. **Mocking**: Mock external dependencies (database, services)
5. **Assertions**: Gunakan testify/assert untuk assertions

## Dependencies

Tests memerlukan beberapa dependencies:

```go
// Testing framework
"github.com/stretchr/testify/assert" - Assertions

// Database mocking
"github.com/DATA-DOG/go-sqlmock" - SQL mock

// Web framework
"github.com/gofiber/fiber/v2" - HTTP testing

// Cryptography (untuk testing password)
"golang.org/x/crypto/bcrypt" - Password hashing
```

## Integration Tests

Beberapa integration tests sudah disiapkan (commented out) di `service/autentikasi_service_test.go`.

Untuk menjalankan integration tests dengan database real:
1. Buat database test di MySQL
2. Uncomment fungsi test di file
3. Update `.env` dengan database test credentials
4. Run: `go test ./service/ -v`

**Perhatian**: Integration tests memerlukan database real, jangan jalankan di CI/CD tanpa isolated test database.

## CI/CD Integration

Untuk integrasi dengan CI/CD (GitHub Actions, GitLab CI, etc):

```yaml
- name: Run Tests
  run: go test ./... -race -coverprofile=coverage.out

- name: Upload Coverage
  run: |
    go tool cover -html=coverage.out -o coverage.html
    # Upload to coverage service
```

## Troubleshooting

### Error: "unmet expectations"
- Pastikan mock expectations sesuai dengan actual query
- Check database query format

### Error: "no rows returned"
- Verify mock rows setup dengan expectedRows
- Check query parameters

### Test Timeout
- Increase timeout flag: `go test -timeout 60s ./...`
- Check untuk infinite loops atau blocking operations

### Session/Cookie Issues (Controller Tests)
- Fiber session middleware mungkin memerlukan setup
- Gunakan mock services untuk bypass authentication logic

## Performance

Untuk check test performance:

```bash
go test ./... -bench=. -benchmem
```

## Contributing

Saat menambah feature/function baru, pastikan:
1. Membuat unit tests untuk function baru
2. Update test files yang relevan
3. Run semua tests: `go test ./... -race`
4. Check coverage remains good
