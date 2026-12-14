# Test Quick Reference Guide

## 🚀 Essential Commands

### Run Tests
```bash
# All tests
go test ./...

# All tests with output
go test ./... -v

# Specific package
go test ./service/...

# Specific test
go test -run TestCreateUser_Success ./repository/
```

### Coverage
```bash
# Basic coverage
go test ./... -cover

# Coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# Coverage percentage
go tool cover -func=coverage.out | tail -1
```

### Performance
```bash
# Race detection
go test ./... -race

# Benchmarks
go test ./... -bench=.

# With custom timeout
go test ./... -timeout=60s
```

## 📦 Using Makefile

```bash
# View all available commands
make help

# Run tests
make test                  # Run all tests
make test-verbose         # Verbose output
make test-coverage        # With coverage
make test-coverage-html   # Generate HTML report
make test-race            # With race detector
make test-repo            # Repository tests only
make test-service         # Service tests only
make test-controller      # Controller tests only
make test-helper          # Helper tests only

# Specific test
make test-func FUNC=TestCreateUser_Success

# Cleanup
make clean
```

## 🏗️ Project Test Structure

```
management-produk-multi-tenant/
├── repository/
│   ├── autentikasi_repository_impl_test.go      (7 tests)
│   ├── produk_repository_impl_test.go           (8 tests)
│   └── tenant_repository_impl_test.go           (3 tests)
├── service/
│   ├── autentikasi_service_impl_test.go         (9 tests)
│   ├── produk_service_impl_test.go              (11 tests)
│   ├── tenant_service_impl_test.go              (3 tests)
│   └── autentikasi_service_test.go              (integration templates)
├── controller/
│   ├── autentikasi_controller_unit_test.go      (7 tests)
│   └── produk_controller_test.go                (8 tests)
├── helper/
│   └── helper_test.go                           (7 tests)
├── test/
│   └── test_utils.go                            (test utilities)
├── .github/
│   └── workflows/
│       └── test.yml                             (CI/CD pipeline)
├── TEST_DOCUMENTATION.md                        (Full guide)
├── TEST_SUMMARY.md                              (Summary & stats)
├── TEST_QUICK_REFERENCE.md                      (This file)
├── Makefile                                     (Test commands)
└── .env.test.example                            (Test config)
```

## 📊 Test Coverage Matrix

### Repository Tests (18 total)
| Component | Tests | Coverage |
|-----------|-------|----------|
| Autentikasi | CreateDb (2), CreateUser (2), GetUser (3) | 7 ✅ |
| Produk | GetAll (2), Create (2), GetById (2), Delete (1), Update (1), Count (1) | 8 ✅ |
| Tenant | GetInfo (3) | 3 ✅ |

### Service Tests (26 total)
| Component | Tests | Coverage |
|-----------|-------|----------|
| Autentikasi | Registrasi (3), Login (5) | 9 ✅ |
| Produk | GetAll (2), Create (2), GetById (2), Delete (2), Update (1) | 11 ✅ |
| Tenant | GetInfo (3) | 3 ✅ |

### Controller Tests (15 total)
| Component | Tests | Coverage |
|-----------|-------|----------|
| Autentikasi | Login (2), Register (2), Views (2), Logout (1) | 7 ✅ |
| Produk | GetAll (2), Create (2), GetById (2), Delete (1), Update (1) | 8 ✅ |

### Helper Tests (7 total)
| Component | Tests | Coverage |
|-----------|-------|----------|
| API Key | Valid length, Different lengths, Unique, Hex format | 4 ✅ |
| DB Name | Valid names, Invalid names | 2 ✅ |
| Email | Valid, Invalid | 1 ✅ |

## 🔧 Common Test Scenarios

### Testing Authentication
```go
// Login success
mockService := &mockAutentikasiService{
    loginFn: func(ctx interface{}, request web.LoginRequest) (web.LoginResponse, error) {
        return web.LoginResponse{Name: "test", ApiKey: "key"}, nil
    },
}

// Wrong password
return web.LoginResponse{}, helper.Unauthorized("password salah")

// User not found
return web.LoginResponse{}, helper.NotFound("tenant not found")
```

### Testing Products
```go
// Get all with pagination
ctx := context.WithValue(context.Background(), "db_name", "db_test")
response, err := repo.GetAllProduk(ctx, tx, 10, 0)

// Create product
produk := domain.Produk{Nama: "Monitor", Harga: 3000000}
result, err := repo.CreateProduk(ctx, tx, produk)

// Update product
updated, err := repo.Update(ctx, tx, 1, updateProduk)
```

### Testing with Mock DB
```go
db, mock, err := sqlmock.New()
defer db.Close()

// Mock expectations
mock.ExpectQuery("SELECT ...").
    WithArgs().
    WillReturnRows(rows)

// Execute and assert
repo := NewProdukRepository()
result, err := repo.GetAll(ctx, tx, 10, 0)
assert.NoError(t, err)
```

## 📋 Test Execution Checklist

- [ ] Run `go test ./...` - All tests pass
- [ ] Run `go test ./... -race` - No race conditions
- [ ] Check coverage: `go tool cover -func=coverage.out`
- [ ] Generate HTML report: `make test-coverage-html`
- [ ] Verify > 70% coverage
- [ ] Check linting: `go vet ./...`
- [ ] Format check: `go fmt ./...`

## 🚨 Troubleshooting

### Test Fails: "database error"
```bash
# Check mock expectations
# Verify SQL query format matches
# Ensure mock setup is correct
```

### Test Hangs/Timeout
```bash
# Increase timeout
go test -timeout=60s ./...

# Check for infinite loops
# Verify defer statements for cleanup
```

### "unmet expectations" Error
```bash
# Compare expected vs actual SQL
# Check query parameters
# Verify mock setup order
```

## 📚 File References

| File | Purpose | When to Update |
|------|---------|-----------------|
| `TEST_DOCUMENTATION.md` | Complete reference | Add new tests, update patterns |
| `TEST_SUMMARY.md` | Statistics & overview | Monthly, after major changes |
| `Makefile` | Test commands | Add new test types |
| `.github/workflows/test.yml` | CI/CD pipeline | Update Go version, add tools |

## 🔗 Related Documentation

- See `TEST_DOCUMENTATION.md` for detailed testing guide
- See `TEST_SUMMARY.md` for comprehensive overview
- See individual test files for code examples
- See `Makefile` for available commands

## 💡 Pro Tips

1. **Run tests frequently** during development
2. **Use `-race` flag** to catch concurrency issues
3. **Generate coverage reports** to identify untested code
4. **Keep mocks simple** - focus on what you're testing
5. **Name tests clearly** - test names should describe the scenario
6. **Test edge cases** - not just the happy path
7. **Use table-driven tests** - for testing multiple scenarios
8. **Clean up after tests** - use defer for cleanup

---

**Version**: 1.0  
**Last Updated**: March 2026
