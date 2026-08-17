package testutil

import (
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/manufacturing-base/backend-go/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var dbCounter uint64

// NewTestDB creates a sqlite in-memory database with core models migrated.
// Uses pure-Go sqlite (glebarez/sqlite → modernc.org/sqlite) so it works
// under CGO_ENABLED=0. Each test gets a UNIQUE DSN so connections don't
// contend; we set _busy_timeout to wait for locks and limit pool to 1
// connection to avoid multi-connection issues with in-memory databases.
func NewTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	seq := atomic.AddUint64(&dbCounter, 1)
	// Unique DSN per test (no cache=shared) so each test owns its DB.
	dsn := fmt.Sprintf("file:memdb_%d?mode=memory&_busy_timeout=10000", seq)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	// Each test gets a small connection pool to allow concurrent queries
	// within the test (transactions, audits, etc.) without deadlocking.
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(0)
	if err := db.AutoMigrate(
		&model.User{},
		&model.Role{},
		&model.Permission{},
		&model.Organization{},
		&model.Supplier{},
		&model.Material{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderItem{},
		&model.TraceabilityEvent{},
		// finance / logistics-finance models
		&model.Customer{},
		&model.Invoice{},
		&model.InvoiceItem{},
		&model.InvoiceRedLetter{},
		&model.InvoiceVerification{},
		&model.InvoiceAttachment{},
		&model.InvoiceCertification{},
		&model.InvoiceOCRResult{},
		&model.CustomsPaymentCertificate{},
		&model.Payment{},
		&model.CashReceipt{},
		&model.CashReceiptWriteOff{},
		&model.GoodsSettlement{},
		&model.ProjectSettlement{},
		&model.SystemSetting{},
		// warehouse service models
		&model.Warehouse{},
		&model.Inventory{},
		&model.InventoryTransaction{},
		&model.ProductionOrder{},
		// quality service models
		&model.QualityTemplate{},
		&model.QualityInspection{},
		// approval service models
		&model.ApprovalRecord{},
		// template service models
		&model.CustomTemplate{},
		&model.TemplateVersion{},
		&model.EntityType{},
		&model.TemplateBinding{},
		&model.TemplateRequiredField{},
		&model.BusinessObjectReport{},
		&model.DocumentFile{},
		&model.DataOperation{},
		&model.TemplateFieldMapping{},
		// sample service models
		&model.ReportTemplateSample{},
		&model.ReportTemplateField{},
		&model.ReportFieldDataSource{},
		&model.ReportFieldBinding{},
		&model.ReportSampleRevision{},
		// contract service models
		&model.Contract{},
		&model.ContractParty{},
		&model.ContractItem{},
		&model.ContractSignature{},
		&model.ContractArchive{},
		&model.ContractArchiveFile{},
		&model.ContractTemplate{},
		&model.ContractTemplateVar{},
		&model.ContractOCRResult{},
		// contract extension service models
		&model.ContractVersion{},
		&model.ContractChangeTrack{},
		&model.ContractOriginal{},
		&model.ContractClauseLibrary{},
		&model.ContractApprovalFlow{},
		&model.ContractApprovalStep{},
		// project / production service models
		&model.Project{},
		&model.ProjectRelation{},
		&model.GoodsBatch{},
		&model.BatchLineageEvent{},
		&model.SalesOrder{},
		&model.FieldDocument{},
		&model.OutboundOrder{},
		&model.Shipment{},
		&model.ShipmentTrack{},
		&model.DeliveryReceipt{},
		&model.SalesOrderItem{},
		&model.Product{},
		// signature service models
		&model.Seal{},
		&model.Signature{},
		&model.SignaturePosition{},
		// production service models (BOM & work reports)
		&model.BOM{},
		&model.BOMItem{},
		&model.BOMSubsystem{},
		&model.BOMItemSubstitute{},
		&model.BOMItemProcess{},
		&model.BOMVersion{},
		&model.BOMRoute{},
		&model.BOMRouteOperation{},
		&model.BOMOperationMaterial{},
		&model.BOMChange{},
		&model.BOMChangeItem{},
		&model.BOMInstallationPoint{},
		&model.BOMPointDevice{},
		&model.BOMCostBreakdown{},
		&model.BOMWhereUsed{},
		&model.BOMAuditLog{},
		&model.BOMConfigTemplate{},
		&model.WorkReport{},
		// invoice design service models
		&model.InvoiceTemplate{},
		&model.InvoiceDesign{},
		&model.InvoiceFieldMapping{},
		&model.InvoicePrintHistory{},
		&model.InvoiceComplianceCheck{},
		// model library service models
		&model.ModelAsset{},
		&model.ModelFile{},
		&model.ModelVersion{},
		&model.ModelTag{},
		&model.BOMItemModel{},
		// v4.7+: equipment / process / oauth / sso (覆盖率提升)
		&model.Equipment{},
		&model.EquipmentMaintenanceLog{},
		&model.EquipmentStatusHistory{},
		&model.Process{},
		&model.ProcessStep{},
		&model.OAuthProvider{},
		&model.OAuthBinding{},
		&model.SSOConfig{},
	); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return db
}

// SeedUserWithRoles creates a user with the given password and role codes,
// returning the user model. Roles must already exist in the DB.
func SeedUserWithRoles(t *testing.T, db *gorm.DB, username, password string, roleCodes []string) model.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	user := model.User{
		ID:           model.NewUUID(),
		Username:     username,
		PasswordHash: string(hash),
		DisplayName:  "Test " + username,
		Email:        username + "@test.com",
		IsActive:     true,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	for _, code := range roleCodes {
		var role model.Role
		if err := db.Where("code = ?", code).First(&role).Error; err != nil {
			t.Fatalf("find role %s: %v", code, err)
		}
		if err := db.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", user.ID, role.ID).Error; err != nil {
			t.Fatalf("link role %s: %v", code, err)
		}
	}
	return user
}

// SeedRoles creates role records from code/name pairs.
func SeedRoles(t *testing.T, db *gorm.DB, roles ...[2]string) []model.Role {
	t.Helper()
	result := make([]model.Role, 0, len(roles))
	for _, r := range roles {
		role := model.Role{ID: model.NewUUID(), Code: r[0], Name: r[1]}
		if err := db.Create(&role).Error; err != nil {
			t.Fatalf("create role %s: %v", r[0], err)
		}
		result = append(result, role)
	}
	return result
}

// SeedPermissions creates permission records and links them to a role.
func SeedPermissions(t *testing.T, db *gorm.DB, roleCode string, perms ...[3]string) {
	t.Helper()
	var role model.Role
	if err := db.Where("code = ?", roleCode).First(&role).Error; err != nil {
		t.Fatalf("find role %s: %v", roleCode, err)
	}
	for _, p := range perms {
		perm := model.Permission{ID: model.NewUUID(), Code: p[0], Name: p[1], Module: p[2]}
		if err := db.Create(&perm).Error; err != nil {
			t.Fatalf("create perm %s: %v", p[0], err)
		}
		if err := db.Exec("INSERT INTO role_permissions (role_id, permission_id) VALUES (?, ?)", role.ID, perm.ID).Error; err != nil {
			t.Fatalf("link perm %s: %v", p[0], err)
		}
	}
}

// SeedCustomer creates a customer record and returns it.
func SeedCustomer(t *testing.T, db *gorm.DB, code, name string) model.Customer {
	t.Helper()
	c := model.Customer{
		ID:   model.NewUUID(),
		Code: code,
		Name: name,
	}
	if err := db.Create(&c).Error; err != nil {
		t.Fatalf("create customer: %v", err)
	}
	return c
}
