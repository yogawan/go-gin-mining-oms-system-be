# **PRD — Mining OMS: GORM Data Layer Implementation**

**Project**

Implementation specification

# **Mining Operations Management System**

Backend: go-gin-mining-oms-system-be

Frontend: go-gin-mining-oms-system-fe

| Informasi    | Detail             |
| ------------ | ------------------ |
| Architecture | Modular Monolith   |
| Language     | Go                 |
| Framework    | Gin                |
| ORM          | GORM               |
| Database     | PostgreSQL         |
| Primary key  | UUID               |
| Frontend     | Vue 3 + TypeScript |
| Data layer   | Domain-oriented    |

## **1. Product Overview**

Mining OMS merupakan sistem enterprise untuk mengelola aktivitas operasional perusahaan pertambangan, khususnya bisnis pertambangan pasir.

Sistem dirancang untuk mendukung pengelolaan:

- Organisasi dan struktur perusahaan.
- User, role, dan permission.
- Gudang dan persediaan material.
- Supplier dan proses procurement.
- Produksi pertambangan.
- Alat berat dan pemeliharaan.
- Pengeluaran dan pendapatan.
- Approval workflow.
- Audit aktivitas sistem.

Implementasi tahap ini berfokus pada **database schema, GORM models, dan relasi antar-model**. Belum mencakup implementasi keseluruhan business logic dan API.

## **2. Goals**

1. Membangun struktur database yang konsisten dan scalable.
2. Mengimplementasikan seluruh domain model menggunakan GORM.
3. Menentukan relasi One-to-One, One-to-Many, dan Many-to-Many.
4. Menerapkan UUID sebagai primary key.
5. Menerapkan indexing dan foreign key constraints.
6. Mendukung multi-organization data isolation.
7. Menyediakan migration strategy.
8. Memastikan model dapat digunakan oleh service layer pada implementasi berikutnya.

## **3. Architecture & Folder Structure**

Gunakan struktur direktori berikut sebagai target implementasi:

```plaintext
internal/
├── domain/
│   ├── identity/
│   │   ├── organization.go
│   │   ├── branch.go
│   │   ├── user.go
│   │   ├── role.go
│   │   ├── user_role.go
│   │   ├── permission.go
│   │   └── role_permission.go
│   ├── inventory/
│   │   ├── warehouse.go
│   │   ├── product.go
│   │   ├── stock_balance.go
│   │   └── stock_movement.go
│   ├── procurement/
│   │   ├── supplier.go
│   │   ├── purchase_order.go
│   │   └── purchase_receipt.go
│   ├── operations/
│   │   └── production.go
│   ├── asset/
│   │   ├── equipment.go
│   │   └── maintenance.go
│   ├── finance/
│   │   ├── expense.go
│   │   └── revenue.go
│   ├── workflow/
│   │   └── approval.go
│   └── audit/
│       └── audit_log.go
└── platform/
    └── database/
        └── model.go
```

**Catatan:** `user_role.go` dan `role_permission.go` merupakan file tambahan untuk mengelola relasi many-to-many secara eksplisit. Keduanya perlu dibuat sebelum implementasi identity selesai.

## **4. Database Design & Entity Specification**

Semua entity harus memiliki definisi field, tipe data, constraints, dan relasi yang jelas.

### **4.1. Platform — Base Model**

File: `internal/platform/database/model.go`

Buat reusable base model yang digunakan seluruh entity.

| Field     | Type           | Constraint        |
| --------- | -------------- | ----------------- |
| ID        | uuid.UUID      | Primary Key       |
| CreatedAt | time.Time      | Not Null          |
| UpdatedAt | time.Time      | Not Null          |
| DeletedAt | gorm.DeletedAt | Indexed, Nullable |

Requirements:

- Gunakan UUID sebagai primary key.
- Generate UUID secara otomatis ketika record dibuat.
- Mendukung GORM soft delete.
- Timestamp dikelola secara otomatis oleh GORM.
- Gunakan reusable struct melalui embedding.
- Jangan menggunakan `gorm.Model` karena primary key default-nya integer.

Contoh target:

```go
type BaseModel struct {
    ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index"`
}
```

Tambahkan UUID generation melalui GORM hook atau mekanisme lain yang konsisten.

### **4.2. Identity Domain**

Folder: `internal/domain/identity/`

Bertanggung jawab terhadap identitas perusahaan, organisasi, pengguna, dan otorisasi.

**Organization**

| Field     | Type    |
| --------- | ------- |
| ID        | UUID    |
| Code      | String  |
| Name      | String  |
| LegalName | String  |
| Email     | String  |
| Phone     | String  |
| Address   | Text    |
| IsActive  | Boolean |

**Branch**

| Field          | Type      |
| -------------- | --------- |
| ID             | UUID      |
| OrganizationID | UUID (FK) |
| Code           | String    |
| Name           | String    |
| Address        | Text      |
| IsActive       | Boolean   |

**User**

| Field          | Type                 |
| -------------- | -------------------- |
| ID             | UUID                 |
| OrganizationID | UUID (FK)            |
| BranchID       | UUID (FK, Nullable)  |
| Name           | String               |
| Email          | String               |
| PasswordHash   | String               |
| Phone          | String               |
| IsActive       | Boolean              |
| LastLoginAt    | Timestamp (Nullable) |

**Role**

| Field          | Type                |
| -------------- | ------------------- |
| ID             | UUID                |
| OrganizationID | UUID (FK, Nullable) |
| Name           | String              |
| Code           | String              |
| Description    | Text                |
| IsSystem       | Boolean             |

**Permission**

| Field       | Type   |
| ----------- | ------ |
| ID          | UUID   |
| Code        | String |
| Name        | String |
| Description | Text   |
| Module      | String |

**UserRole**

| Field    | Type                |
| -------- | ------------------- |
| UserID   | UUID (FK)           |
| RoleID   | UUID (FK)           |
| BranchID | UUID (FK, Nullable) |

**RolePermission**

| Field        | Type      |
| ------------ | --------- |
| RoleID       | UUID (FK) |
| PermissionID | UUID (FK) |

Relasi:

```plaintext
Organization
 ├── Branch
 ├── User
 └── Role

User
 └── UserRole
      └── Role
           └── RolePermission
                └── Permission
```

Business rules:

- Satu organization dapat memiliki banyak branch.
- Satu organization dapat memiliki banyak user.
- User dapat memiliki beberapa role.
- Role dapat memiliki beberapa permission.
- Permission merupakan master data sistem.
- Role system tidak boleh sembarangan dihapus.
- Email user harus unik dalam organization.
- Code role harus unik dalam organization, dengan memperhatikan role global.

### **4.3. Inventory Domain**

Folder: `internal/domain/inventory/`

Mengelola persediaan material, gudang, dan pergerakan stok.

**Warehouse**

| Field          | Type      |
| -------------- | --------- |
| ID             | UUID      |
| OrganizationID | UUID (FK) |
| BranchID       | UUID (FK) |
| Code           | String    |
| Name           | String    |
| Location       | String    |
| IsActive       | Boolean   |

**Product**

| Field          | Type      |
| -------------- | --------- |
| ID             | UUID      |
| OrganizationID | UUID (FK) |
| Code           | String    |
| Name           | String    |
| Description    | Text      |
| Category       | String    |
| Unit           | String    |
| IsActive       | Boolean   |

**StockBalance**

| Field            | Type      |
| ---------------- | --------- |
| ID               | UUID      |
| OrganizationID   | UUID (FK) |
| WarehouseID      | UUID (FK) |
| ProductID        | UUID (FK) |
| Quantity         | Decimal   |
| ReservedQuantity | Decimal   |

**StockMovement**

| Field          | Type            |
| -------------- | --------------- |
| ID             | UUID            |
| OrganizationID | UUID (FK)       |
| WarehouseID    | UUID (FK)       |
| ProductID      | UUID (FK)       |
| MovementType   | Enum/String     |
| Quantity       | Decimal         |
| ReferenceType  | String          |
| ReferenceID    | UUID (Nullable) |
| Notes          | Text            |
| CreatedBy      | UUID (FK User)  |

Business rules:

- StockBalance menyimpan saldo terkini.
- StockMovement menyimpan histori pergerakan stok.
- Quantity harus menggunakan decimal, bukan float.
- StockMovement tidak boleh dihapus sembarangan.
- Satu kombinasi WarehouseID + ProductID hanya boleh memiliki satu StockBalance.
- Stock tidak boleh berkurang melewati batas yang diizinkan.

### **4.4. Procurement Domain**

Folder: `internal/domain/procurement/`

Mengelola pengadaan barang dan hubungan dengan supplier.

**Supplier**

| Field          | Type      |
| -------------- | --------- |
| ID             | UUID      |
| OrganizationID | UUID (FK) |
| Code           | String    |
| Name           | String    |
| Email          | String    |
| Phone          | String    |
| Address        | Text      |
| IsActive       | Boolean   |

**PurchaseOrder**

| Field          | Type            |
| -------------- | --------------- |
| ID             | UUID            |
| OrganizationID | UUID (FK)       |
| BranchID       | UUID (FK)       |
| SupplierID     | UUID (FK)       |
| PONumber       | String          |
| OrderDate      | Date            |
| ExpectedDate   | Date (Nullable) |
| Status         | String          |
| Subtotal       | Integer64       |
| TaxAmount      | Integer64       |
| TotalAmount    | Integer64       |
| Notes          | Text            |
| CreatedBy      | UUID (FK User)  |

**PurchaseReceipt**

| Field           | Type           |
| --------------- | -------------- |
| ID              | UUID           |
| OrganizationID  | UUID (FK)      |
| PurchaseOrderID | UUID (FK)      |
| WarehouseID     | UUID (FK)      |
| ReceiptNumber   | String         |
| ReceiptDate     | Date           |
| Status          | String         |
| ReceivedBy      | UUID (FK User) |
| Notes           | Text           |

Catatan desain: PurchaseOrder membutuhkan detail item. PurchaseReceipt juga membutuhkan detail penerimaan per item.

Karena itu, tambahkan dua model:

- `PurchaseOrderItem`
- `PurchaseReceiptItem`

Keduanya dapat ditempatkan di file masing-masing model atau file terpisah jika struktur berkembang.

Business rules:

- Satu supplier dapat memiliki banyak PurchaseOrder.
- Satu PurchaseOrder dapat memiliki banyak item.
- Satu PurchaseOrder dapat memiliki beberapa PurchaseReceipt.
- Penerimaan barang harus mengacu pada item PurchaseOrder.
- Total transaksi dihitung dari item, pajak, dan komponen biaya yang relevan.
- PurchaseOrder yang sudah disetujui tidak boleh diedit tanpa mekanisme revisi.

### **4.5. Operations Domain**

Folder: `internal/domain/operations/`

**Production**

| Field            | Type           |
| ---------------- | -------------- |
| ID               | UUID           |
| OrganizationID   | UUID (FK)      |
| BranchID         | UUID (FK)      |
| ProductionNumber | String         |
| ProductID        | UUID (FK)      |
| ProductionDate   | Date           |
| TargetQuantity   | Decimal        |
| ActualQuantity   | Decimal        |
| Unit             | String         |
| Status           | String         |
| Notes            | Text           |
| CreatedBy        | UUID (FK User) |

Business rules:

- Produksi memiliki target dan hasil aktual.
- Hasil produksi dapat memengaruhi StockBalance.
- Produksi harus memiliki status.
- Setiap perubahan produksi yang memengaruhi stok harus menghasilkan StockMovement.

### **4.6. Asset Domain**

Folder: `internal/domain/asset/`

**Equipment**

| Field          | Type            |
| -------------- | --------------- |
| ID             | UUID            |
| OrganizationID | UUID (FK)       |
| BranchID       | UUID (FK)       |
| Code           | String          |
| Name           | String          |
| Category       | String          |
| Brand          | String          |
| Model          | String          |
| SerialNumber   | String          |
| PurchaseDate   | Date (Nullable) |
| PurchasePrice  | Integer64       |
| Status         | String          |

**Maintenance**

| Field             | Type            |
| ----------------- | --------------- |
| ID                | UUID            |
| OrganizationID    | UUID (FK)       |
| EquipmentID       | UUID (FK)       |
| MaintenanceNumber | String          |
| MaintenanceType   | String          |
| ScheduledDate     | Date            |
| CompletedDate     | Date (Nullable) |
| Cost              | Integer64       |
| Status            | String          |
| Description       | Text            |
| Notes             | Text            |

Business rules:

- Satu equipment dapat memiliki banyak maintenance record.
- Maintenance harus memiliki jenis dan status.
- Equipment yang sedang tidak aktif tidak dapat dijadwalkan untuk pekerjaan operasional normal.

### **4.7. Finance Domain**

Folder: `internal/domain/finance/`

**Expense**

| Field          | Type           |
| -------------- | -------------- |
| ID             | UUID           |
| OrganizationID | UUID (FK)      |
| BranchID       | UUID (FK)      |
| ExpenseNumber  | String         |
| Category       | String         |
| Amount         | Integer64      |
| ExpenseDate    | Date           |
| Description    | Text           |
| Status         | String         |
| CreatedBy      | UUID (FK User) |

**Revenue**

| Field          | Type           |
| -------------- | -------------- |
| ID             | UUID           |
| OrganizationID | UUID (FK)      |
| BranchID       | UUID (FK)      |
| RevenueNumber  | String         |
| Category       | String         |
| Amount         | Integer64      |
| RevenueDate    | Date           |
| Description    | Text           |
| Status         | String         |
| CreatedBy      | UUID (FK User) |

Business rules:

- Nilai uang disimpan sebagai integer dalam satuan terkecil mata uang (misalnya Rupiah).
- Jangan menggunakan float untuk nominal transaksi.
- Expense dan Revenue memiliki status transaksi.
- Setiap transaksi harus terikat pada organization.
- Data transaksi yang sudah final harus memiliki mekanisme koreksi, bukan diubah sembarangan.

### **4.8. Workflow Domain**

Folder: `internal/domain/workflow/`

**Approval**

| Field          | Type                     |
| -------------- | ------------------------ |
| ID             | UUID                     |
| OrganizationID | UUID (FK)                |
| ReferenceType  | String                   |
| ReferenceID    | UUID                     |
| RequestedBy    | UUID (FK User)           |
| ApprovedBy     | UUID (FK User, Nullable) |
| Status         | String                   |
| RequestedAt    | Timestamp                |
| ApprovedAt     | Timestamp (Nullable)     |
| Notes          | Text                     |

Business rules:

- Approval dapat digunakan oleh berbagai modul.
- ReferenceType menentukan jenis dokumen.
- ReferenceID menunjuk pada dokumen terkait.
- Approval memiliki status pending, approved, rejected, atau cancelled.
- Approval tidak boleh disetujui oleh pihak yang tidak memiliki otorisasi.

### **4.9. Audit Domain**

Folder: `internal/domain/audit/`

**AuditLog**

| Field          | Type                |
| -------------- | ------------------- |
| ID             | UUID                |
| OrganizationID | UUID (FK)           |
| UserID         | UUID (FK, Nullable) |
| Action         | String              |
| Module         | String              |
| EntityType     | String              |
| EntityID       | UUID                |
| OldValues      | JSONB               |
| NewValues      | JSONB               |
| IPAddress      | String              |
| UserAgent      | Text                |
| CreatedAt      | Timestamp           |

Business rules:

- AuditLog bersifat append-only.
- Tidak menggunakan soft delete.
- Tidak boleh diedit melalui CRUD biasa.
- Menyimpan perubahan penting pada entity.
- Data sensitif seperti password hash tidak boleh disimpan dalam snapshot audit.

## **5. Technical Requirements**

### **5.1. Data Types**

Standarisasi tipe data:

| Kebutuhan   | Go Type         | PostgreSQL  |
| ----------- | --------------- | ----------- |
| Primary Key | uuid.UUID       | UUID        |
| Foreign Key | uuid.UUID       | UUID        |
| Timestamp   | time.Time       | TIMESTAMPTZ |
| Date        | time.Time       | DATE        |
| Monetary    | int64           | BIGINT      |
| Quantity    | decimal.Decimal | NUMERIC     |
| Boolean     | bool            | BOOLEAN     |
| JSON data   | datatypes.JSON  | JSONB       |
| Soft delete | gorm.DeletedAt  | TIMESTAMPTZ |

Gunakan library `github.com/shopspring/decimal` untuk quantity dan nilai desimal.

### **5.2. GORM Conventions**

- Seluruh model harus memiliki explicit GORM tags.
- Gunakan `TableName()` jika membutuhkan nama tabel yang eksplisit.
- Definisikan foreign key dan referensi secara jelas.
- Definisikan index untuk kolom yang sering digunakan dalam filtering.
- Gunakan unique composite index untuk business key.
- Gunakan constraint untuk menjaga integritas relasi.
- Hindari penggunaan `AutoMigrate` sebagai satu-satunya strategi migration production.

### **5.3. Multi-Tenancy**

Gunakan pendekatan shared database, shared schema, shared tables.

Artinya seluruh organization menggunakan database dan tabel yang sama, tetapi data bisnis dipisahkan menggunakan `organization_id`.

Contoh:

```plaintext
organizations
    ├── organization_id: A
    │   ├── users
    │   ├── branches
    │   ├── products
    │   └── warehouses
    │
    └── organization_id: B
        ├── users
        ├── branches
        ├── products
        └── warehouses
```

Requirements:

- Entity bisnis harus memiliki `organization_id`.
- Query bisnis wajib menggunakan tenant scope.
- Foreign key antar-entity harus menjaga konsistensi organization.
- User tidak boleh mengakses data organization lain.
- Jangan mengandalkan frontend untuk melakukan isolasi tenant.

**Penting:** Foreign key biasa belum cukup menjamin bahwa dua record berasal dari organization yang sama. Untuk relasi kritis, pertimbangkan composite unique index dan composite foreign key.

### **5.4. Relationship & Referential Integrity**

Gunakan aturan berikut:

| Relationship             | On Delete                         |
| ------------------------ | --------------------------------- |
| Organization → Branch    | Restrict                          |
| Organization → User      | Restrict                          |
| Branch → User            | Set Null / Restrict sesuai aturan |
| Supplier → PurchaseOrder | Restrict                          |
| Warehouse → StockBalance | Restrict                          |
| Product → StockBalance   | Restrict                          |
| Equipment → Maintenance  | Restrict                          |
| User → AuditLog          | Set Null                          |

Jangan menggunakan cascade delete secara sembarangan pada transaksi dan data historis.

## **6. Database Migration**

Migration harus terpusat pada database package.

Target struktur:

```plaintext
internal/platform/database/
├── model.go
├── database.go
└── migrations/
    ├── 000001_create_identity_tables.up.sql
    ├── 000001_create_identity_tables.down.sql
    ├── 000002_create_inventory_tables.up.sql
    ├── 000002_create_inventory_tables.down.sql
    └── ...
```

Requirements:

1. Database connection menggunakan GORM PostgreSQL driver.
2. Menggunakan environment variable untuk konfigurasi database.
3. Migration dijalankan secara terkontrol.
4. Mendukung up dan down migration.
5. Migration memiliki urutan berdasarkan dependency.
6. Migration tidak boleh menghapus data production secara tidak sengaja.

Untuk tahap development, `AutoMigrate` boleh digunakan untuk eksperimen awal. Namun, gunakan versioned migration untuk schema yang akan dikelola secara serius.

Urutan dependency yang disarankan:

```plaintext
1. Identity
2. Inventory
3. Procurement
4. Operations
5. Asset
6. Finance
7. Workflow
8. Audit
```

Pastikan dependency lintas domain, khususnya Inventory dan Procurement, diperiksa sebelum menentukan urutan final.

## **7. Implementation Scope**

Pekerjaan dibagi menjadi beberapa fase agar implementasi tidak berantakan.

1. [x] **Phase 1 — Database Foundation**
   - [x] Implementasikan `BaseModel`.
   - [x] Setup PostgreSQL GORM connection.
   - [x] Setup UUID generation.
   - [x] Setup database configuration.
   - [x] Setup migration tooling.
   - [x] Setup database connection testing.
2. [x] **Phase 2 — Identity Models**
   - [x] Organization
   - [x] Branch
   - [x] User
   - [x] Role
   - [x] Permission
   - [x] UserRole
   - [x] RolePermission

   Prioritaskan relasi dan multi-tenancy.
3. [x] **Phase 3 — Inventory Models**
   - [x] Warehouse
   - [x] Product
   - [x] StockBalance
   - [x] StockMovement

   Pastikan decimal precision dan stock integrity benar.
4. [x] **Phase 4 — Procurement Models**
   - [x] Supplier
   - [x] PurchaseOrder
   - [x] PurchaseOrderItem
   - [x] PurchaseReceipt
   - [x] PurchaseReceiptItem
5. [x] **Phase 5 — Operations & Asset Models**
   - [x] Production
   - [x] Equipment
   - [x] Maintenance
6. [x] **Phase 6 — Finance, Workflow & Audit**
   - [x] Expense
   - [x] Revenue
   - [x] Approval
   - [x] AuditLog
7. [x] **Phase 7 — Integration & Validation**
   - [x] Register seluruh model.
   - [x] Jalankan migration.
   - [x] Verifikasi database schema.
   - [x] Test foreign key dan constraints.
   - [x] Test soft delete.
   - [x] Test tenant isolation.

## **8. Testing Requirements**

Gunakan Go testing dan PostgreSQL untuk integration testing.

| Test              | Expected Result                       |
| ----------------- | ------------------------------------- |
| UUID generation   | UUID otomatis dibuat                  |
| Create model      | Record berhasil disimpan              |
| Update model      | UpdatedAt berubah                     |
| Soft delete       | Record tidak muncul pada query normal |
| Foreign key       | Relasi valid                          |
| Unique constraint | Duplikasi ditolak                     |
| Decimal precision | Nilai desimal akurat                  |
| Tenant isolation  | Data tenant lain tidak terbaca        |
| Migration up      | Seluruh tabel terbentuk               |
| Migration down    | Rollback sesuai migration             |
| Many-to-many      | Relasi berhasil disimpan              |

Jangan hanya mengandalkan SQLite untuk integration testing karena behavior PostgreSQL, UUID, JSONB, NUMERIC, dan constraints bisa berbeda.

## **9. Definition of Done**

Implementasi dianggap selesai jika:

- Semua domain model sudah dibuat.
- Semua model memiliki UUID primary key.
- BaseModel sudah reusable.
- Semua foreign key terdefinisi.
- Semua relasi GORM terdefinisi.
- Unique index dan composite index sudah ditentukan.
- Multi-tenancy sudah didukung pada schema.
- Quantity menggunakan decimal.
- Monetary menggunakan integer.
- JSONB menggunakan tipe yang sesuai.
- AuditLog bersifat append-only.
- Migration berhasil dijalankan.
- Migration rollback berhasil diuji.
- Integration test berhasil.
- Tidak ada circular dependency antar-package domain.
- Seluruh model terdaftar pada migration entry point.

## **10. Out of Scope**

Agar pengerjaan GORM tidak melebar, hal berikut belum dikerjakan:

- REST API endpoints.
- Gin controllers dan handlers.
- Service layer dan business logic.
- JWT authentication.
- RBAC middleware.
- Frontend Vue 3.
- Dashboard dan reporting.
- Redis caching.
- Message queue.
- Background workers.
- CI/CD deployment.

Hal-hal tersebut masuk tahap implementasi berikutnya.

## **11. Expected Deliverables**

Setelah pengerjaan selesai, repository harus memiliki:

1. Seluruh GORM models.
2. Reusable BaseModel.
3. Database connection package.
4. Versioned SQL migrations.
5. Relasi antar-model yang tervalidasi.
6. Integration tests.
7. Database ERD.
8. Dokumentasi model dan relasi.
9. Dokumentasi cara menjalankan migration.

## **12. Catatan Arsitektur Penting**

Ada beberapa keputusan yang perlu dijaga selama implementasi:

| Area               | Keputusan                   |
| ------------------ | --------------------------- |
| Architecture       | Modular Monolith            |
| Domain dependency  | Hindari circular dependency |
| Primary key        | UUID                        |
| Database           | PostgreSQL                  |
| ORM                | GORM                        |
| Tenant strategy    | Shared schema               |
| Quantity           | Decimal                     |
| Money              | Integer64                   |
| Historical records | Preserve data               |
| Migration          | Versioned SQL               |
| Audit              | Append-only                 |

Satu hal penting: jangan membuat semua model menjadi satu package `models`. Tetap pisahkan berdasarkan domain seperti struktur yang sudah dibuat.

Untuk relasi lintas domain, gunakan UUID sebagai foreign key dan hindari import package domain lain jika tidak diperlukan. Ini akan membantu menjaga modularitas.

## **13. Recommended Next Workflow**

Urutan pengerjaan yang gw sarankan:

01

**BaseModel & Database Infrastructure**

`model.go` → `database.go` → PostgreSQL connection → migration tooling.

02

**Identity Domain**

Selesaikan model dan relasi identity terlebih dahulu.

03

**Inventory & Procurement**

Implementasikan transaksi persediaan dan pengadaan.

04

**Remaining Domains**

Operations, Asset, Finance, Workflow, Audit.

05

**Migration & Integration Testing**

Validasi seluruh schema dan relasi.
