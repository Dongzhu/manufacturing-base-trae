package finance

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/pkg/cache"
	"github.com/manufacturing-base/backend-go/internal/pkg/query"
	"github.com/manufacturing-base/backend-go/internal/service/ocr"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/testutil"
	"gorm.io/gorm"
)

// floatEq compares two floats with a small tolerance for currency math.
func floatEq(a, b float64) bool {
	const eps = 0.01
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff <= eps
}

// newTestService wires up a finance Service backed by an in-memory sqlite DB,
// a real trace service (writes into the same DB), and a nil cache so that the
// DB code paths are exercised directly. It also seeds a customer and a user
// to satisfy the foreign-key requirements of the invoice domain.
func newTestService(t *testing.T) (*Service, *gorm.DB, model.Customer, model.User) {
	t.Helper()
	db := testutil.NewTestDB(t)
	traceSvc := trace.NewService(db)
	svc := NewService(db, traceSvc, nil) // nil cache forces DB path
	cust := testutil.SeedCustomer(t, db, "C001", "测试客户")
	user := testutil.SeedUserWithRoles(t, db, "finance_user", "p", nil)
	return svc, db, cust, user
}

// newTestCache returns an in-process cache (no Redis dependency) so the cache
// GetJSON/InvalidatePrefixes code paths can be exercised end-to-end.
func newTestCache(t *testing.T) *cache.Cache {
	t.Helper()
	return cache.New("", "") // enabled=false → uses sync.Map L1 only
}

// mustCreateInvoice creates a draft sales invoice with sensible defaults.
func mustCreateInvoice(t *testing.T, svc *Service, custID model.ID, userID model.ID, total float64) *model.Invoice {
	t.Helper()
	inv, err := svc.CreateInvoice(context.Background(), CreateInvoiceInput{
		CustomerID:  &custID,
		TotalAmount: total,
		UserID:      userID,
	})
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}
	return inv
}

// =====================================================================
// Invoice CRUD
// =====================================================================

func TestCreateInvoice_Success_TaxCalculation(t *testing.T) {
	svc, _, cust, user := newTestService(t)

	inv, err := svc.CreateInvoice(context.Background(), CreateInvoiceInput{
		CustomerID:  &cust.ID,
		TotalAmount: 1130.00,
		TaxRate:     0.13,
		InvoiceType: "special",
		UserID:      user.ID,
	})
	if err != nil {
		t.Fatalf("CreateInvoice error: %v", err)
	}
	if inv.InvoiceNo == "" {
		t.Error("InvoiceNo should be generated")
	}
	if !strings.HasPrefix(inv.InvoiceNo, "SI") {
		t.Errorf("InvoiceNo = %q, want prefix SI", inv.InvoiceNo)
	}
	if inv.InvoiceType != "special" {
		t.Errorf("InvoiceType = %q, want special", inv.InvoiceType)
	}
	if inv.InvoiceDirection != InvoiceDirectionSales {
		t.Errorf("InvoiceDirection = %q, want sales", inv.InvoiceDirection)
	}
	if inv.Status != "draft" {
		t.Errorf("Status = %q, want draft", inv.Status)
	}
	if inv.ReferenceType != "manual" {
		t.Errorf("ReferenceType = %q, want manual", inv.ReferenceType)
	}
	// 1130 / 1.13 = 1000.00; tax = 130.00
	if !floatEq(inv.AmountExclTax, 1000.00) {
		t.Errorf("AmountExclTax = %v, want 1000", inv.AmountExclTax)
	}
	if !floatEq(inv.TaxAmount, 130.00) {
		t.Errorf("TaxAmount = %v, want 130", inv.TaxAmount)
	}
	if inv.Customer == nil || inv.Customer.ID != cust.ID {
		t.Errorf("Customer not preloaded: %+v", inv.Customer)
	}
	if inv.CorrelationID == nil || inv.CorrelationID.IsEmpty() {
		t.Error("CorrelationID should be auto-generated")
	}
	if inv.CreatedBy == nil || *inv.CreatedBy != user.ID {
		t.Error("CreatedBy should be set")
	}
}

func TestCreateInvoice_Defaults(t *testing.T) {
	svc, _, cust, user := newTestService(t)

	// TaxRate 0 → default 0.13; InvoiceType "" → default normal
	inv, err := svc.CreateInvoice(context.Background(), CreateInvoiceInput{
		CustomerID:  &cust.ID,
		TotalAmount: 226.00,
		UserID:      user.ID,
	})
	if err != nil {
		t.Fatalf("CreateInvoice error: %v", err)
	}
	if inv.TaxRate != 0.13 {
		t.Errorf("default TaxRate = %v, want 0.13", inv.TaxRate)
	}
	if inv.InvoiceType != "normal" {
		t.Errorf("default InvoiceType = %q, want normal", inv.InvoiceType)
	}
	// 226 / 1.13 = 200.00; tax = 26.00
	if !floatEq(inv.AmountExclTax, 200.00) {
		t.Errorf("AmountExclTax = %v, want 200", inv.AmountExclTax)
	}
}

func TestCreateInvoice_CustomTaxRates(t *testing.T) {
	svc, _, cust, user := newTestService(t)

	cases := []struct {
		rate      float64
		total     float64
		wantExcl  float64
		wantTax   float64
	}{
		{0.09, 1090.00, 1000.00, 90.00},
		{0.06, 1060.00, 1000.00, 60.00},
		{0.03, 1030.00, 1000.00, 30.00},
		{0.01, 1010.00, 1000.00, 10.00},
	}
	for _, tc := range cases {
		inv, err := svc.CreateInvoice(context.Background(), CreateInvoiceInput{
			CustomerID: &cust.ID, TotalAmount: tc.total, TaxRate: tc.rate, UserID: user.ID,
		})
		if err != nil {
			t.Fatalf("rate %v: %v", tc.rate, err)
		}
		if !floatEq(inv.AmountExclTax, tc.wantExcl) {
			t.Errorf("rate %v: AmountExclTax = %v, want %v", tc.rate, inv.AmountExclTax, tc.wantExcl)
		}
		if !floatEq(inv.TaxAmount, tc.wantTax) {
			t.Errorf("rate %v: TaxAmount = %v, want %v", tc.rate, inv.TaxAmount, tc.wantTax)
		}
	}
}

func TestCreateInvoice_NoCustomer(t *testing.T) {
	svc, _, _, user := newTestService(t)

	_, err := svc.CreateInvoice(context.Background(), CreateInvoiceInput{
		TotalAmount: 100,
		UserID:      user.ID,
	})
	if err == nil {
		t.Fatal("expected error when CustomerID is nil")
	}
	if !strings.Contains(err.Error(), "客户") {
		t.Errorf("error = %v, want mention of customer", err)
	}
}

func TestCreateInvoice_CustomCorrelationID(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	corr := model.NewUUID()
	inv, err := svc.CreateInvoice(context.Background(), CreateInvoiceInput{
		CustomerID:    &cust.ID,
		TotalAmount:   100,
		CorrelationID: &corr,
		UserID:        user.ID,
	})
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}
	if inv.CorrelationID == nil || *inv.CorrelationID != corr {
		t.Errorf("CorrelationID = %v, want %v", inv.CorrelationID, corr)
	}
}

func TestGetInvoice_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	got, err := svc.GetInvoice(context.Background(), inv.ID)
	if err != nil {
		t.Fatalf("GetInvoice: %v", err)
	}
	if got.ID != inv.ID {
		t.Errorf("ID = %v, want %v", got.ID, inv.ID)
	}
	if got.Customer == nil {
		t.Error("Customer should be preloaded")
	}
}

func TestGetInvoice_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)

	_, err := svc.GetInvoice(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListInvoices_PaginationAndFilter(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	// Create 3 sales invoices + 1 purchase invoice (via ReceivePurchaseInvoice)
	mustCreateInvoice(t, svc, cust.ID, user.ID, 100)
	mustCreateInvoice(t, svc, cust.ID, user.ID, 200)
	mustCreateInvoice(t, svc, cust.ID, user.ID, 300)

	_, err := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo:  "PUR001",
		SellerName: "供应商A",
		UserID:     user.ID,
	})
	if err != nil {
		t.Fatalf("ReceivePurchaseInvoice: %v", err)
	}

	// List all sales invoices (default direction filter via Page.Direction)
	res, err := svc.ListInvoices(context.Background(), query.Page{
		Page: 1, PageSize: 10, Direction: InvoiceDirectionSales,
	})
	if err != nil {
		t.Fatalf("ListInvoices sales: %v", err)
	}
	if res.Total != 3 {
		t.Errorf("sales Total = %d, want 3", res.Total)
	}
	if len(res.Items) != 3 {
		t.Errorf("sales items = %d, want 3", len(res.Items))
	}
	if res.Page != 1 || res.PageSize != 10 {
		t.Errorf("paging = %d/%d, want 1/10", res.Page, res.PageSize)
	}

	// List purchase direction
	resP, err := svc.ListInvoices(context.Background(), query.Page{
		Page: 1, PageSize: 10, Direction: InvoiceDirectionPurchase,
	})
	if err != nil {
		t.Fatalf("ListInvoices purchase: %v", err)
	}
	if resP.Total != 1 {
		t.Errorf("purchase Total = %d, want 1", resP.Total)
	}

	// Filter by status=draft (the 3 sales invoices are draft; purchase is issued)
	resDraft, err := svc.ListInvoices(context.Background(), query.Page{
		Page: 1, PageSize: 10, Status: "draft", Direction: InvoiceDirectionSales,
	})
	if err != nil {
		t.Fatalf("ListInvoices draft: %v", err)
	}
	if resDraft.Total != 3 {
		t.Errorf("draft Total = %d, want 3", resDraft.Total)
	}
}

func TestListInvoices_Empty(t *testing.T) {
	svc, _, _, _ := newTestService(t)

	res, err := svc.ListInvoices(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListInvoices: %v", err)
	}
	if res.Total != 0 {
		t.Errorf("Total = %d, want 0", res.Total)
	}
	if len(res.Items) != 0 {
		t.Errorf("items = %d, want 0", len(res.Items))
	}
}

func TestUpdateInvoice_TotalAmount_RecalculatesTax(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 1130.00) // excl 1000, tax 130

	newTotal := 2260.00
	updated, err := svc.UpdateInvoice(context.Background(), inv.ID, UpdateInvoiceInput{
		TotalAmount: &newTotal,
	})
	if err != nil {
		t.Fatalf("UpdateInvoice: %v", err)
	}
	if !floatEq(updated.TotalAmount, 2260.00) {
		t.Errorf("TotalAmount = %v, want 2260", updated.TotalAmount)
	}
	if !floatEq(updated.AmountExclTax, 2000.00) {
		t.Errorf("AmountExclTax = %v, want 2000", updated.AmountExclTax)
	}
	if !floatEq(updated.TaxAmount, 260.00) {
		t.Errorf("TaxAmount = %v, want 260", updated.TaxAmount)
	}
}

func TestUpdateInvoice_NoChanges(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	updated, err := svc.UpdateInvoice(context.Background(), inv.ID, UpdateInvoiceInput{})
	if err != nil {
		t.Fatalf("UpdateInvoice: %v", err)
	}
	if updated.TotalAmount != inv.TotalAmount {
		t.Errorf("TotalAmount changed: %v vs %v", updated.TotalAmount, inv.TotalAmount)
	}
}

func TestUpdateInvoice_NotDraft(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)
	// Move out of draft via SendInvoice
	if _, err := svc.SendInvoice(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("SendInvoice: %v", err)
	}

	newTotal := 200.00
	_, err := svc.UpdateInvoice(context.Background(), inv.ID, UpdateInvoiceInput{TotalAmount: &newTotal})
	if err == nil {
		t.Fatal("expected error updating non-draft invoice")
	}
	if !strings.Contains(err.Error(), "草稿") {
		t.Errorf("error = %v, want mention of draft", err)
	}
}

func TestUpdateInvoice_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	newTotal := 200.00
	_, err := svc.UpdateInvoice(context.Background(), model.NewUUID(), UpdateInvoiceInput{TotalAmount: &newTotal})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteInvoice_Success(t *testing.T) {
	svc, db, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	if err := svc.DeleteInvoice(context.Background(), inv.ID); err != nil {
		t.Fatalf("DeleteInvoice: %v", err)
	}
	// Verify gone
	var count int64
	db.Model(&model.Invoice{}).Where("id = ?", inv.ID).Count(&count)
	if count != 0 {
		t.Errorf("invoice still present: count=%d", count)
	}
}

func TestDeleteInvoice_NotDraft(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)
	if _, err := svc.SendInvoice(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("SendInvoice: %v", err)
	}

	err := svc.DeleteInvoice(context.Background(), inv.ID)
	if err == nil {
		t.Fatal("expected error deleting non-draft invoice")
	}
	if !strings.Contains(err.Error(), "草稿") {
		t.Errorf("error = %v, want mention of draft", err)
	}
}

func TestDeleteInvoice_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)

	err := svc.DeleteInvoice(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =====================================================================
// Send + Payment
// =====================================================================

func TestSendInvoice_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	sent, err := svc.SendInvoice(context.Background(), inv.ID, user.ID)
	if err != nil {
		t.Fatalf("SendInvoice: %v", err)
	}
	if sent.Status != "sent" {
		t.Errorf("Status = %q, want sent", sent.Status)
	}
}

func TestSendInvoice_NotDraft(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	if _, err := svc.SendInvoice(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("first SendInvoice: %v", err)
	}
	_, err := svc.SendInvoice(context.Background(), inv.ID, user.ID)
	if err == nil {
		t.Fatal("expected error sending already-sent invoice")
	}
	if !strings.Contains(err.Error(), "草稿") {
		t.Errorf("error = %v", err)
	}
}

func TestSendInvoice_NotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.SendInvoice(context.Background(), model.NewUUID(), user.ID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestRecordPayment_Partial(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 1000.00)

	pay, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 400, PaymentMethod: "bank_transfer", UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("RecordPayment: %v", err)
	}
	if pay.Amount != 400 {
		t.Errorf("payment amount = %v, want 400", pay.Amount)
	}
	if pay.PaymentNo == "" {
		t.Error("PaymentNo should be generated")
	}

	inv2, _ := svc.GetInvoice(context.Background(), inv.ID)
	if inv2.Status != "partial" {
		t.Errorf("invoice status = %q, want partial", inv2.Status)
	}
}

func TestRecordPayment_FullPaid(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 1000.00)

	// First partial then full
	if _, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 400, UserID: user.ID,
	}); err != nil {
		t.Fatalf("first payment: %v", err)
	}
	if _, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 600, UserID: user.ID,
	}); err != nil {
		t.Fatalf("second payment: %v", err)
	}
	inv2, _ := svc.GetInvoice(context.Background(), inv.ID)
	if inv2.Status != "paid" {
		t.Errorf("invoice status = %q, want paid", inv2.Status)
	}
}

func TestRecordPayment_AlreadyPaid(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100.00)
	if _, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 100, UserID: user.ID,
	}); err != nil {
		t.Fatalf("first payment: %v", err)
	}
	_, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 50, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error paying already-paid invoice")
	}
	if !strings.Contains(err.Error(), "已付清") {
		t.Errorf("error = %v", err)
	}
}

func TestRecordPayment_InvalidAmount(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100.00)

	_, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 0, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for zero amount")
	}
	if !strings.Contains(err.Error(), "大于0") {
		t.Errorf("error = %v", err)
	}

	_, err = svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: -10, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for negative amount")
	}
}

func TestRecordPayment_InvoiceNotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: model.NewUUID(), Amount: 10, UserID: user.ID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListPayments(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 1000.00)

	if _, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 300, UserID: user.ID,
	}); err != nil {
		t.Fatalf("payment 1: %v", err)
	}
	if _, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 700, UserID: user.ID,
	}); err != nil {
		t.Fatalf("payment 2: %v", err)
	}

	res, err := svc.ListPayments(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListPayments: %v", err)
	}
	if res.Total != 2 {
		t.Errorf("Total = %d, want 2", res.Total)
	}
	if len(res.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(res.Items))
	}
	if res.Items[0].Invoice == nil {
		t.Error("Invoice should be preloaded")
	}
}

func TestListPayments_FilterByCorrelationID(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 1000.00)
	if _, err := svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 300, UserID: user.ID,
	}); err != nil {
		t.Fatalf("payment: %v", err)
	}

	// Filter by the invoice's correlation id
	res, err := svc.ListPayments(context.Background(), query.Page{
		Page: 1, PageSize: 10, CorrelationID: inv.CorrelationID.String(),
	})
	if err != nil {
		t.Fatalf("ListPayments: %v", err)
	}
	if res.Total != 1 {
		t.Errorf("Total = %d, want 1", res.Total)
	}
}

// =====================================================================
// Invoice items (detail lines)
// =====================================================================

func TestAddInvoiceItem_RecalculatesInvoice(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)

	item1, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "钢材", Unit: "kg", Quantity: 100, UnitPrice: 10, TaxRate: 0.13,
	})
	if err != nil {
		t.Fatalf("AddInvoiceItem 1: %v", err)
	}
	if item1.LineNo != 1 {
		t.Errorf("LineNo = %d, want 1", item1.LineNo)
	}
	// amount = 100*10 = 1000; tax = 1000*0.13 = 130
	if !floatEq(item1.Amount, 1000) {
		t.Errorf("amount = %v, want 1000", item1.Amount)
	}
	if !floatEq(item1.TaxAmount, 130) {
		t.Errorf("tax = %v, want 130", item1.TaxAmount)
	}

	// Add second line: qty 2 * price 50 = 100; tax 13
	item2, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "螺丝", Unit: "个", Quantity: 2, UnitPrice: 50, TaxRate: 0.13,
	})
	if err != nil {
		t.Fatalf("AddInvoiceItem 2: %v", err)
	}
	if item2.LineNo != 2 {
		t.Errorf("LineNo = %d, want 2", item2.LineNo)
	}

	// Invoice totals should be recalculated: excl = 1100, tax = 143, total = 1243
	inv2, _ := svc.GetInvoice(context.Background(), inv.ID)
	if !floatEq(inv2.AmountExclTax, 1100) {
		t.Errorf("AmountExclTax = %v, want 1100", inv2.AmountExclTax)
	}
	if !floatEq(inv2.TaxAmount, 143) {
		t.Errorf("TaxAmount = %v, want 143", inv2.TaxAmount)
	}
	if !floatEq(inv2.TotalAmount, 1243) {
		t.Errorf("TotalAmount = %v, want 1243", inv2.TotalAmount)
	}
}

func TestAddInvoiceItem_ZeroTaxFlag(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)

	item, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "免税商品", Quantity: 5, UnitPrice: 100, TaxRate: 0.13, ZeroTaxFlag: "exempt",
	})
	if err != nil {
		t.Fatalf("AddInvoiceItem: %v", err)
	}
	if !floatEq(item.Amount, 500) {
		t.Errorf("amount = %v, want 500", item.Amount)
	}
	if !floatEq(item.TaxAmount, 0) {
		t.Errorf("tax = %v, want 0 (zero-tax flag)", item.TaxAmount)
	}
}

func TestAddInvoiceItem_NotDraft(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)
	if _, err := svc.SendInvoice(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("SendInvoice: %v", err)
	}

	_, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "x", Quantity: 1, UnitPrice: 1, TaxRate: 0.13,
	})
	if err == nil {
		t.Fatal("expected error adding item to non-draft invoice")
	}
	if !strings.Contains(err.Error(), "草稿") {
		t.Errorf("error = %v", err)
	}
}

func TestAddInvoiceItem_InvoiceNotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	_, err := svc.AddInvoiceItem(context.Background(), model.NewUUID(), InvoiceItemInput{
		GoodsName: "x", Quantity: 1, UnitPrice: 1, TaxRate: 0.13,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateInvoiceItem_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)
	item, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "钢材", Quantity: 100, UnitPrice: 10, TaxRate: 0.13,
	})
	if err != nil {
		t.Fatalf("AddInvoiceItem: %v", err)
	}

	updated, err := svc.UpdateInvoiceItem(context.Background(), inv.ID, item.ID, InvoiceItemInput{
		GoodsName: "钢材(改)", Unit: "kg", Quantity: 200, UnitPrice: 10, TaxRate: 0.13,
	})
	if err != nil {
		t.Fatalf("UpdateInvoiceItem: %v", err)
	}
	if updated.GoodsName != "钢材(改)" {
		t.Errorf("GoodsName = %q", updated.GoodsName)
	}
	if !floatEq(updated.Amount, 2000) {
		t.Errorf("amount = %v, want 2000", updated.Amount)
	}
	// Invoice total should reflect the change
	inv2, _ := svc.GetInvoice(context.Background(), inv.ID)
	if !floatEq(inv2.AmountExclTax, 2000) {
		t.Errorf("invoice AmountExclTax = %v, want 2000", inv2.AmountExclTax)
	}
}

func TestUpdateInvoiceItem_NotFound(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)

	_, err := svc.UpdateInvoiceItem(context.Background(), inv.ID, model.NewUUID(), InvoiceItemInput{
		GoodsName: "x", Quantity: 1, UnitPrice: 1, TaxRate: 0.13,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateInvoiceItem_NotDraft(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)
	item, _ := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "x", Quantity: 1, UnitPrice: 1, TaxRate: 0.13,
	})
	if _, err := svc.SendInvoice(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("SendInvoice: %v", err)
	}

	_, err := svc.UpdateInvoiceItem(context.Background(), inv.ID, item.ID, InvoiceItemInput{
		GoodsName: "y", Quantity: 2, UnitPrice: 1, TaxRate: 0.13,
	})
	if err == nil {
		t.Fatal("expected error updating item on non-draft invoice")
	}
}

func TestDeleteInvoiceItem_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)
	item1, _ := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "a", Quantity: 100, UnitPrice: 10, TaxRate: 0.13,
	})
	item2, _ := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "b", Quantity: 50, UnitPrice: 10, TaxRate: 0.13,
	})

	if err := svc.DeleteInvoiceItem(context.Background(), inv.ID, item1.ID); err != nil {
		t.Fatalf("DeleteInvoiceItem: %v", err)
	}

	items, err := svc.ListInvoiceItems(context.Background(), inv.ID)
	if err != nil {
		t.Fatalf("ListInvoiceItems: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].ID != item2.ID {
		t.Errorf("remaining item = %v, want %v", items[0].ID, item2.ID)
	}
	// Invoice total should reflect only item2 (500 excl, 65 tax, 565 total)
	inv2, _ := svc.GetInvoice(context.Background(), inv.ID)
	if !floatEq(inv2.AmountExclTax, 500) {
		t.Errorf("AmountExclTax = %v, want 500", inv2.AmountExclTax)
	}
}

func TestDeleteInvoiceItem_NotFound(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)

	err := svc.DeleteInvoiceItem(context.Background(), inv.ID, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteInvoiceItem_NotDraft(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)
	item, _ := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "a", Quantity: 1, UnitPrice: 1, TaxRate: 0.13,
	})
	if _, err := svc.SendInvoice(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("SendInvoice: %v", err)
	}

	err := svc.DeleteInvoiceItem(context.Background(), inv.ID, item.ID)
	if err == nil {
		t.Fatal("expected error deleting item from non-draft invoice")
	}
}

func TestGetInvoiceDetail_Preloads(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)
	if _, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "a", Quantity: 1, UnitPrice: 100, TaxRate: 0.13,
	}); err != nil {
		t.Fatalf("AddInvoiceItem: %v", err)
	}

	detail, err := svc.GetInvoiceDetail(context.Background(), inv.ID)
	if err != nil {
		t.Fatalf("GetInvoiceDetail: %v", err)
	}
	if len(detail.Items) != 1 {
		t.Errorf("items = %d, want 1", len(detail.Items))
	}
	if detail.Customer == nil {
		t.Error("Customer should be preloaded")
	}
}

func TestGetInvoiceDetail_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	_, err := svc.GetInvoiceDetail(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =====================================================================
// Issue invoice (draft → issued)
// =====================================================================

func TestIssueInvoice_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)
	if _, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "a", Quantity: 10, UnitPrice: 100, TaxRate: 0.13,
	}); err != nil {
		t.Fatalf("AddInvoiceItem: %v", err)
	}

	issued, err := svc.IssueInvoice(context.Background(), IssueInvoiceInput{
		InvoiceID:   inv.ID,
		InvoiceKind: InvoiceKindDigitalNormal,
		BuyerName:   "购买方",
		BuyerTaxNo:  "91110000XXXXXXXXXX",
		Payee:       "收款人",
		Reviewer:    "复核人",
		Drawer:      "开票人",
		UserID:      user.ID,
	})
	if err != nil {
		t.Fatalf("IssueInvoice: %v", err)
	}
	if issued.Status != InvoiceStatusIssued {
		t.Errorf("Status = %q, want issued", issued.Status)
	}
	if issued.InvoiceKind != InvoiceKindDigitalNormal {
		t.Errorf("InvoiceKind = %q", issued.InvoiceKind)
	}
	if issued.BuyerName != "购买方" {
		t.Errorf("BuyerName = %q", issued.BuyerName)
	}
	if issued.IssueDate == nil {
		t.Error("IssueDate should be set")
	}
	if issued.VerifyStatus != VerifyStatusUnverified {
		t.Errorf("VerifyStatus = %q", issued.VerifyStatus)
	}
}

func TestIssueInvoice_DigitalSpecialRequiresTaxNo(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)
	if _, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "a", Quantity: 1, UnitPrice: 100, TaxRate: 0.13,
	}); err != nil {
		t.Fatalf("AddInvoiceItem: %v", err)
	}

	_, err := svc.IssueInvoice(context.Background(), IssueInvoiceInput{
		InvoiceID:   inv.ID,
		InvoiceKind: InvoiceKindDigitalSpecial,
		BuyerName:   "购买方",
		// no BuyerTaxNo
		UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for digital_special without BuyerTaxNo")
	}
	if !strings.Contains(err.Error(), "统一社会信用代码") {
		t.Errorf("error = %v", err)
	}
}

func TestIssueInvoice_NoItems(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	_, err := svc.IssueInvoice(context.Background(), IssueInvoiceInput{
		InvoiceID:   inv.ID,
		InvoiceKind: InvoiceKindDigitalNormal,
		UserID:      user.ID,
	})
	if err == nil {
		t.Fatal("expected error issuing invoice without items")
	}
	if !strings.Contains(err.Error(), "明细不能为空") {
		t.Errorf("error = %v", err)
	}
}

func TestIssueInvoice_NotDraft(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 0)
	if _, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "a", Quantity: 1, UnitPrice: 100, TaxRate: 0.13,
	}); err != nil {
		t.Fatalf("AddInvoiceItem: %v", err)
	}
	if _, err := svc.IssueInvoice(context.Background(), IssueInvoiceInput{
		InvoiceID: inv.ID, InvoiceKind: InvoiceKindDigitalNormal, UserID: user.ID,
	}); err != nil {
		t.Fatalf("first IssueInvoice: %v", err)
	}

	_, err := svc.IssueInvoice(context.Background(), IssueInvoiceInput{
		InvoiceID: inv.ID, InvoiceKind: InvoiceKindDigitalNormal, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error re-issuing")
	}
}

func TestIssueInvoice_NotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.IssueInvoice(context.Background(), IssueInvoiceInput{
		InvoiceID: model.NewUUID(), UserID: user.ID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =====================================================================
// Red letter invoices
// =====================================================================

func mustIssueInvoice(t *testing.T, svc *Service, custID, userID model.ID) *model.Invoice {
	t.Helper()
	inv := mustCreateInvoice(t, svc, custID, userID, 0)
	if _, err := svc.AddInvoiceItem(context.Background(), inv.ID, InvoiceItemInput{
		GoodsName: "a", Quantity: 10, UnitPrice: 100, TaxRate: 0.13,
	}); err != nil {
		t.Fatalf("AddInvoiceItem: %v", err)
	}
	issued, err := svc.IssueInvoice(context.Background(), IssueInvoiceInput{
		InvoiceID: inv.ID, InvoiceKind: InvoiceKindDigitalNormal,
		BuyerName: "买方", BuyerTaxNo: "91110000000000000X", UserID: userID,
	})
	if err != nil {
		t.Fatalf("IssueInvoice: %v", err)
	}
	return issued
}

func TestCreateRedLetter_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	issued := mustIssueInvoice(t, svc, cust.ID, user.ID)

	rl, err := svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: issued.ID,
		Reason:            RedReasonSalesReturn,
		ApplyType:         "seller_apply",
		UserID:            user.ID,
	})
	if err != nil {
		t.Fatalf("CreateRedLetter: %v", err)
	}
	if rl.InfoNo == "" {
		t.Error("InfoNo should be generated")
	}
	if !strings.HasPrefix(rl.InfoNo, "RL") {
		t.Errorf("InfoNo = %q, want prefix RL", rl.InfoNo)
	}
	if rl.Status != RedLetterStatusDraft {
		t.Errorf("Status = %q, want draft", rl.Status)
	}
	if rl.Reason != RedReasonSalesReturn {
		t.Errorf("Reason = %q", rl.Reason)
	}
}

func TestCreateRedLetter_OnRedInvoice(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	issued := mustIssueInvoice(t, svc, cust.ID, user.ID)
	rl, err := svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: issued.ID, Reason: RedReasonSalesReturn, UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("CreateRedLetter: %v", err)
	}

	// IssueRedInvoice 要求红字信息表为 submitted/confirmed，先提交。
	if _, err := svc.SubmitRedLetter(context.Background(), rl.ID, user.ID); err != nil {
		t.Fatalf("SubmitRedLetter: %v", err)
	}
	// Try to red-letter the red invoice (need to issue it first). IssueRedInvoice
	// produces a red invoice; attempting another red letter on it should fail.
	red, err := svc.IssueRedInvoice(context.Background(), rl.ID, user.ID)
	if err != nil {
		t.Fatalf("IssueRedInvoice: %v", err)
	}
	_, err = svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: red.ID, Reason: RedReasonInvoiceError, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error red-lettering a red invoice")
	}
	if !strings.Contains(err.Error(), "红冲") {
		t.Errorf("error = %v", err)
	}
}

func TestCreateRedLetter_InvalidStatus(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100) // draft, not issued

	_, err := svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: inv.ID, Reason: RedReasonSalesReturn, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error red-lettering a draft invoice")
	}
	if !strings.Contains(err.Error(), "状态不允许") {
		t.Errorf("error = %v", err)
	}
}

func TestCreateRedLetter_OriginalNotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: model.NewUUID(), Reason: RedReasonSalesReturn, UserID: user.ID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestSubmitRedLetter_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	issued := mustIssueInvoice(t, svc, cust.ID, user.ID)
	rl, _ := svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: issued.ID, Reason: RedReasonSalesReturn, UserID: user.ID,
	})

	submitted, err := svc.SubmitRedLetter(context.Background(), rl.ID, user.ID)
	if err != nil {
		t.Fatalf("SubmitRedLetter: %v", err)
	}
	if submitted.Status != RedLetterStatusSubmitted {
		t.Errorf("Status = %q, want submitted", submitted.Status)
	}
}

func TestSubmitRedLetter_NotDraft(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	issued := mustIssueInvoice(t, svc, cust.ID, user.ID)
	rl, _ := svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: issued.ID, Reason: RedReasonSalesReturn, UserID: user.ID,
	})
	if _, err := svc.SubmitRedLetter(context.Background(), rl.ID, user.ID); err != nil {
		t.Fatalf("first SubmitRedLetter: %v", err)
	}
	_, err := svc.SubmitRedLetter(context.Background(), rl.ID, user.ID)
	if err == nil {
		t.Fatal("expected error re-submitting")
	}
}

func TestSubmitRedLetter_NotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.SubmitRedLetter(context.Background(), model.NewUUID(), user.ID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestIssueRedInvoice_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	issued := mustIssueInvoice(t, svc, cust.ID, user.ID)
	rl, _ := svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: issued.ID, Reason: RedReasonSalesReturn, UserID: user.ID,
	})
	if _, err := svc.SubmitRedLetter(context.Background(), rl.ID, user.ID); err != nil {
		t.Fatalf("SubmitRedLetter: %v", err)
	}

	red, err := svc.IssueRedInvoice(context.Background(), rl.ID, user.ID)
	if err != nil {
		t.Fatalf("IssueRedInvoice: %v", err)
	}
	if red.IsRed != 1 {
		t.Errorf("IsRed = %d, want 1", red.IsRed)
	}
	if red.Status != InvoiceStatusIssued {
		t.Errorf("Status = %q, want issued", red.Status)
	}
	// Negative amounts
	if red.TotalAmount >= 0 {
		t.Errorf("TotalAmount = %v, want negative", red.TotalAmount)
	}
	if red.AmountExclTax >= 0 {
		t.Errorf("AmountExclTax = %v, want negative", red.AmountExclTax)
	}
	if red.OriginalInvoiceID == nil || *red.OriginalInvoiceID != issued.ID {
		t.Errorf("OriginalInvoiceID = %v, want %v", red.OriginalInvoiceID, issued.ID)
	}
	if len(red.Items) != 1 {
		t.Errorf("red items = %d, want 1 (copied)", len(red.Items))
	}
	if len(red.Items) > 0 && red.Items[0].Quantity >= 0 {
		t.Errorf("red item quantity = %v, want negative", red.Items[0].Quantity)
	}

	// Red letter status updated
	rl2, _ := svc.GetRedLetterByID(rl.ID)
	if rl2.Status != RedLetterStatusRedIssued {
		t.Errorf("red letter status = %q, want red_issued", rl2.Status)
	}
}

func TestIssueRedLetter_NotConfirmed(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	issued := mustIssueInvoice(t, svc, cust.ID, user.ID)
	rl, _ := svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: issued.ID, Reason: RedReasonSalesReturn, UserID: user.ID,
	})
	// rl still in draft state
	_, err := svc.IssueRedInvoice(context.Background(), rl.ID, user.ID)
	if err == nil {
		t.Fatal("expected error issuing red invoice on draft red letter")
	}
}

func TestListRedLetters(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	issued := mustIssueInvoice(t, svc, cust.ID, user.ID)
	rl, _ := svc.CreateRedLetter(context.Background(), RedLetterInput{
		OriginalInvoiceID: issued.ID, Reason: RedReasonSalesReturn, UserID: user.ID,
	})

	all, err := svc.ListRedLetters(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListRedLetters: %v", err)
	}
	if len(all) != 1 {
		t.Errorf("len = %d, want 1", len(all))
	}

	filtered, err := svc.ListRedLetters(context.Background(), &issued.ID)
	if err != nil {
		t.Fatalf("ListRedLetters filtered: %v", err)
	}
	if len(filtered) != 1 || filtered[0].ID != rl.ID {
		t.Errorf("filtered = %v", filtered)
	}

	none, _ := svc.ListRedLetters(context.Background(), ptrID(model.NewUUID()))
	if len(none) != 0 {
		t.Errorf("none = %d, want 0", len(none))
	}
}

// helper to fetch a red letter by id (reuses GetCustomsPayment pattern by direct query)
func (s *Service) GetRedLetterByID(id model.ID) (*model.InvoiceRedLetter, error) {
	var rl model.InvoiceRedLetter
	if err := s.db.First(&rl, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &rl, nil
}

func ptrID(id model.ID) *model.ID { return &id }

// =====================================================================
// Verification
// =====================================================================

func TestVerifyInvoice_Consistent(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	v, err := svc.VerifyInvoice(context.Background(), VerifyInput{
		InvoiceID:     inv.ID,
		VerifyChannel: "platform",
		VerifyResult:  VerifyResultConsistent,
		PlatformData:  `{"ok":true}`,
		UserID:        user.ID,
	})
	if err != nil {
		t.Fatalf("VerifyInvoice: %v", err)
	}
	if v.VerifyResult != VerifyResultConsistent {
		t.Errorf("VerifyResult = %q", v.VerifyResult)
	}

	inv2, _ := svc.GetInvoice(context.Background(), inv.ID)
	if inv2.VerifyStatus != VerifyStatusVerified {
		t.Errorf("invoice VerifyStatus = %q, want verified", inv2.VerifyStatus)
	}
}

func TestVerifyInvoice_Inconsistent(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	_, err := svc.VerifyInvoice(context.Background(), VerifyInput{
		InvoiceID:    inv.ID,
		VerifyResult: VerifyResultInconsistent,
		UserID:       user.ID,
	})
	if err != nil {
		t.Fatalf("VerifyInvoice: %v", err)
	}
	inv2, _ := svc.GetInvoice(context.Background(), inv.ID)
	if inv2.VerifyStatus != VerifyStatusInconsistent {
		t.Errorf("VerifyStatus = %q, want inconsistent", inv2.VerifyStatus)
	}
}

func TestVerifyInvoice_NotFoundResult(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	_, err := svc.VerifyInvoice(context.Background(), VerifyInput{
		InvoiceID:    inv.ID,
		VerifyResult: VerifyResultNotFound,
		UserID:       user.ID,
	})
	if err != nil {
		t.Fatalf("VerifyInvoice: %v", err)
	}
	inv2, _ := svc.GetInvoice(context.Background(), inv.ID)
	if inv2.VerifyStatus != VerifyStatusInconsistent {
		t.Errorf("VerifyStatus = %q, want inconsistent (not_found maps to inconsistent)", inv2.VerifyStatus)
	}
}

func TestVerifyInvoice_UnknownResult(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	_, err := svc.VerifyInvoice(context.Background(), VerifyInput{
		InvoiceID:    inv.ID,
		VerifyResult: "bogus",
		UserID:       user.ID,
	})
	if err == nil {
		t.Fatal("expected error for unknown verify result")
	}
	if !strings.Contains(err.Error(), "未知验真结果") {
		t.Errorf("error = %v", err)
	}
}

func TestVerifyInvoice_InvoiceNotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.VerifyInvoice(context.Background(), VerifyInput{
		InvoiceID: model.NewUUID(), VerifyResult: VerifyResultConsistent, UserID: user.ID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListVerifications(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)
	_, _ = svc.VerifyInvoice(context.Background(), VerifyInput{
		InvoiceID: inv.ID, VerifyResult: VerifyResultConsistent, UserID: user.ID,
	})
	_, _ = svc.VerifyInvoice(context.Background(), VerifyInput{
		InvoiceID: inv.ID, VerifyResult: VerifyResultInconsistent, UserID: user.ID,
	})

	list, err := svc.ListVerifications(context.Background(), inv.ID)
	if err != nil {
		t.Fatalf("ListVerifications: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
}

// =====================================================================
// Attachments
// =====================================================================

func TestAddAttachment_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	att, err := svc.AddAttachment(context.Background(), AttachmentInput{
		InvoiceID: inv.ID,
		FileKind:  "pdf",
		FileURL:   "https://example.com/a.pdf",
		FileHash:  "sha256:abc",
		UserID:    user.ID,
	})
	if err != nil {
		t.Fatalf("AddAttachment: %v", err)
	}
	if att.FileKind != "pdf" {
		t.Errorf("FileKind = %q", att.FileKind)
	}
	if att.FileHash != "sha256:abc" {
		t.Errorf("FileHash = %q", att.FileHash)
	}
}

func TestAddAttachment_NoHash(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	_, err := svc.AddAttachment(context.Background(), AttachmentInput{
		InvoiceID: inv.ID, FileKind: "pdf", FileURL: "x",
		UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for missing hash")
	}
	if !strings.Contains(err.Error(), "校验值") {
		t.Errorf("error = %v", err)
	}
}

func TestAddAttachment_InvoiceNotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.AddAttachment(context.Background(), AttachmentInput{
		InvoiceID: model.NewUUID(), FileHash: "h", UserID: user.ID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListAttachments(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)
	_, _ = svc.AddAttachment(context.Background(), AttachmentInput{
		InvoiceID: inv.ID, FileKind: "pdf", FileHash: "h1", UserID: user.ID,
	})
	_, _ = svc.AddAttachment(context.Background(), AttachmentInput{
		InvoiceID: inv.ID, FileKind: "ofd", FileHash: "h2", UserID: user.ID,
	})

	list, err := svc.ListAttachments(context.Background(), inv.ID)
	if err != nil {
		t.Fatalf("ListAttachments: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
}

func TestDeleteAttachment_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)
	att, _ := svc.AddAttachment(context.Background(), AttachmentInput{
		InvoiceID: inv.ID, FileHash: "h1", UserID: user.ID,
	})

	if err := svc.DeleteAttachment(context.Background(), inv.ID, att.ID); err != nil {
		t.Fatalf("DeleteAttachment: %v", err)
	}
	list, _ := svc.ListAttachments(context.Background(), inv.ID)
	if len(list) != 0 {
		t.Errorf("len = %d, want 0 after delete", len(list))
	}
}

func TestDeleteAttachment_NotFound(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	err := svc.DeleteAttachment(context.Background(), inv.ID, model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestArchiveAttachment_Success(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)
	att, _ := svc.AddAttachment(context.Background(), AttachmentInput{
		InvoiceID: inv.ID, FileHash: "h1", UserID: user.ID,
	})

	if err := svc.ArchiveAttachment(context.Background(), att.ID); err != nil {
		t.Fatalf("ArchiveAttachment: %v", err)
	}
	list, _ := svc.ListAttachments(context.Background(), inv.ID)
	if list[0].IsLongTermArchive != 1 {
		t.Errorf("IsLongTermArchive = %d, want 1", list[0].IsLongTermArchive)
	}
	if list[0].ArchiveAt == nil {
		t.Error("ArchiveAt should be set")
	}
}

func TestArchiveAttachment_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	err := svc.ArchiveAttachment(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =====================================================================
// Purchase (input) invoices
// =====================================================================

func TestReceivePurchaseInvoice_Success(t *testing.T) {
	svc, db, _, user := newTestService(t)

	inv, err := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo:     "PI0001",
		InvoiceKind:   InvoiceKindDigitalSpecial,
		SellerName:    "供应商甲",
		SellerTaxNo:   "91110000000000001A",
		BuyerName:     "本公司",
		BuyerTaxNo:    "91110000000000000X",
		TotalAmount:   1130,
		TaxAmount:     130,
		AmountExclTax: 1000,
		UserID:        user.ID,
	})
	if err != nil {
		t.Fatalf("ReceivePurchaseInvoice: %v", err)
	}
	if inv.InvoiceDirection != InvoiceDirectionPurchase {
		t.Errorf("direction = %q, want purchase", inv.InvoiceDirection)
	}
	if inv.Status != InvoiceStatusIssued {
		t.Errorf("Status = %q, want issued", inv.Status)
	}
	if inv.VerifyStatus != VerifyStatusUnverified {
		t.Errorf("VerifyStatus = %q", inv.VerifyStatus)
	}
	if inv.InvoiceKind != InvoiceKindDigitalSpecial {
		t.Errorf("InvoiceKind = %q", inv.InvoiceKind)
	}
	if inv.Currency != "CNY" {
		t.Errorf("Currency = %q, want CNY", inv.Currency)
	}
	// A pending certification record should be auto-created.
	var cert model.InvoiceCertification
	if err := db.Where("invoice_id = ?", inv.ID).First(&cert).Error; err != nil {
		t.Fatalf("certification not created: %v", err)
	}
	if cert.SelectStatus != CertStatusPending {
		t.Errorf("cert SelectStatus = %q, want pending", cert.SelectStatus)
	}
	if !strings.HasPrefix(cert.CertNo, "CERT") {
		t.Errorf("CertNo = %q", cert.CertNo)
	}
}

func TestReceivePurchaseInvoice_DefaultKind(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv, err := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI0002", SellerName: "供应商乙", UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("ReceivePurchaseInvoice: %v", err)
	}
	if inv.InvoiceKind != InvoiceKindDigitalNormal {
		t.Errorf("default InvoiceKind = %q, want digital_normal", inv.InvoiceKind)
	}
}

func TestReceivePurchaseInvoice_NoInvoiceNo(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		SellerName: "供应商乙", UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for missing invoice no")
	}
	if !strings.Contains(err.Error(), "发票号码") {
		t.Errorf("error = %v", err)
	}
}

func TestReceivePurchaseInvoice_NoSellerName(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI0003", UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for missing seller name")
	}
	if !strings.Contains(err.Error(), "销售方") {
		t.Errorf("error = %v", err)
	}
}

func TestReceivePurchaseInvoice_DuplicateInvoiceNo(t *testing.T) {
	svc, _, _, user := newTestService(t)
	in := ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI0004", SellerName: "供应商乙", UserID: user.ID,
	}
	if _, err := svc.ReceivePurchaseInvoice(context.Background(), in); err != nil {
		t.Fatalf("first receive: %v", err)
	}
	_, err := svc.ReceivePurchaseInvoice(context.Background(), in)
	if err == nil {
		t.Fatal("expected error for duplicate invoice no")
	}
	if !strings.Contains(err.Error(), "已存在") {
		t.Errorf("error = %v", err)
	}
}

func TestReceivePurchaseInvoice_WithPurchaseOrderRef(t *testing.T) {
	svc, _, _, user := newTestService(t)
	poID := model.NewUUID()
	inv, err := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI0005", SellerName: "供应商乙", UserID: user.ID,
		PurchaseOrderID: &poID,
	})
	if err != nil {
		t.Fatalf("ReceivePurchaseInvoice: %v", err)
	}
	if inv.ReferenceID != poID {
		t.Errorf("ReferenceID = %v, want %v", inv.ReferenceID, poID)
	}
	if inv.ReferenceType != "purchase" {
		t.Errorf("ReferenceType = %q", inv.ReferenceType)
	}
}

func TestListPurchaseInvoices(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, _ = svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-L-1", SellerName: "供应商甲", UserID: user.ID,
	})
	_, _ = svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-L-2", SellerName: "供应商乙", UserID: user.ID,
	})

	res, err := svc.ListPurchaseInvoices(context.Background(), PurchaseInvoiceQuery{
		Page: query.Page{Page: 1, PageSize: 10},
	})
	if err != nil {
		t.Fatalf("ListPurchaseInvoices: %v", err)
	}
	if res.Total != 2 {
		t.Errorf("Total = %d, want 2", res.Total)
	}
	if len(res.Items) != 2 {
		t.Errorf("items = %d, want 2", len(res.Items))
	}
}

func TestListPurchaseInvoices_FilterBySellerName(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, _ = svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-F-1", SellerName: "供应商甲", UserID: user.ID,
	})
	_, _ = svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-F-2", SellerName: "供应商乙", UserID: user.ID,
	})

	res, err := svc.ListPurchaseInvoices(context.Background(), PurchaseInvoiceQuery{
		Page:       query.Page{Page: 1, PageSize: 10},
		SellerName: "甲",
	})
	if err != nil {
		t.Fatalf("ListPurchaseInvoices: %v", err)
	}
	if res.Total != 1 {
		t.Errorf("Total = %d, want 1", res.Total)
	}
}

// =====================================================================
// Certification (select / certify / revoke)
// =====================================================================

func TestSelectForCertification_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-SEL-1", SellerName: "供应商甲", UserID: user.ID,
	})

	cert, err := svc.SelectForCertification(context.Background(), inv.ID, user.ID)
	if err != nil {
		t.Fatalf("SelectForCertification: %v", err)
	}
	if cert.SelectStatus != CertStatusSelected {
		t.Errorf("SelectStatus = %q, want selected", cert.SelectStatus)
	}
	if cert.SelectedBy == nil || *cert.SelectedBy != user.ID {
		t.Error("SelectedBy not set")
	}
}

func TestSelectForCertification_AlreadySelected(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-SEL-2", SellerName: "供应商甲", UserID: user.ID,
	})
	if _, err := svc.SelectForCertification(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("first select: %v", err)
	}
	_, err := svc.SelectForCertification(context.Background(), inv.ID, user.ID)
	if err == nil {
		t.Fatal("expected error selecting already-selected invoice")
	}
}

func TestSelectForCertification_NoCertRecord(t *testing.T) {
	svc, _, cust, user := newTestService(t)
	// A sales invoice has no certification record
	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	_, err := svc.SelectForCertification(context.Background(), inv.ID, user.ID)
	if err == nil {
		t.Fatal("expected error when no certification record exists")
	}
}

func TestSelectForCertification_OverDeadline(t *testing.T) {
	svc, db, _, user := newTestService(t)
	inv, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-OLD-1", SellerName: "供应商甲", UserID: user.ID,
	})
	// Backdate the issue date beyond 360 days
	old := time.Now().AddDate(0, 0, -(DeductionDeadlineDays + 5))
	db.Model(&model.Invoice{}).Where("id = ?", inv.ID).Update("issue_date", old)

	_, err := svc.SelectForCertification(context.Background(), inv.ID, user.ID)
	if err == nil {
		t.Fatal("expected error for over-deadline invoice")
	}
	if !strings.Contains(err.Error(), "抵扣期限") {
		t.Errorf("error = %v", err)
	}
}

func TestCertifyInvoice_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-CERT-1", SellerName: "供应商甲",
		TotalAmount: 113, TaxAmount: 13, AmountExclTax: 100, UserID: user.ID,
	})
	if _, err := svc.SelectForCertification(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("select: %v", err)
	}

	cert, err := svc.CertifyInvoice(context.Background(), CertifyInvoiceInput{
		InvoiceID:      inv.ID,
		CertifyPeriod:  "2025-07",
		PlatformSerial: "PSN001",
		UserID:         user.ID,
	})
	if err != nil {
		t.Fatalf("CertifyInvoice: %v", err)
	}
	if cert.SelectStatus != CertStatusCertified {
		t.Errorf("SelectStatus = %q, want certified", cert.SelectStatus)
	}
	if !floatEq(cert.DeductibleAmount, 13) {
		t.Errorf("DeductibleAmount = %v, want 13", cert.DeductibleAmount)
	}
	if cert.CertifyPeriod != "2025-07" {
		t.Errorf("CertifyPeriod = %q", cert.CertifyPeriod)
	}
	if cert.CertifyResult != CertifyResultSuccess {
		t.Errorf("CertifyResult = %q", cert.CertifyResult)
	}
}

func TestCertifyInvoice_NotSelected(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-CERT-2", SellerName: "供应商甲", UserID: user.ID,
	})
	// still pending
	_, err := svc.CertifyInvoice(context.Background(), CertifyInvoiceInput{
		InvoiceID: inv.ID, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error certifying non-selected invoice")
	}
}

func TestRevokeCertification_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-REV-1", SellerName: "供应商甲", UserID: user.ID,
	})
	if _, err := svc.SelectForCertification(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("select: %v", err)
	}

	cert, err := svc.RevokeCertification(context.Background(), inv.ID, user.ID, "录入错误")
	if err != nil {
		t.Fatalf("RevokeCertification: %v", err)
	}
	if cert.SelectStatus != CertStatusRevoked {
		t.Errorf("SelectStatus = %q, want revoked", cert.SelectStatus)
	}
}

func TestRevokeCertification_AlreadyRevoked(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-REV-2", SellerName: "供应商甲", UserID: user.ID,
	})
	if _, err := svc.SelectForCertification(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("select: %v", err)
	}
	if _, err := svc.RevokeCertification(context.Background(), inv.ID, user.ID, "x"); err != nil {
		t.Fatalf("first revoke: %v", err)
	}
	_, err := svc.RevokeCertification(context.Background(), inv.ID, user.ID, "again")
	if err == nil {
		t.Fatal("expected error revoking already-revoked cert")
	}
}

func TestListCertifications(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-LIST-1", SellerName: "供应商甲", UserID: user.ID,
	})
	if _, err := svc.SelectForCertification(context.Background(), inv.ID, user.ID); err != nil {
		t.Fatalf("select: %v", err)
	}

	// filter by selected status
	list, err := svc.ListCertifications(context.Background(), CertStatusSelected, "")
	if err != nil {
		t.Fatalf("ListCertifications: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d, want 1", len(list))
	}

	// filter by period (none match)
	listP, _ := svc.ListCertifications(context.Background(), "", "2025-01")
	if len(listP) != 0 {
		t.Errorf("len by period = %d, want 0", len(listP))
	}
}

func TestGetCertification_Success(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	inv, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-GET-1", SellerName: "供应商甲",
	})
	cert, err := svc.GetCertification(context.Background(), inv.ID)
	if err != nil {
		t.Fatalf("GetCertification: %v", err)
	}
	if cert.SelectStatus != CertStatusPending {
		t.Errorf("SelectStatus = %q, want pending", cert.SelectStatus)
	}
}

func TestGetCertification_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	_, err := svc.GetCertification(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestGetCertificationStats(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv1, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-STAT-1", SellerName: "x", TaxAmount: 13, UserID: user.ID,
	})
	inv2, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PI-STAT-2", SellerName: "y", TaxAmount: 26, UserID: user.ID,
	})
	if _, err := svc.SelectForCertification(context.Background(), inv1.ID, user.ID); err != nil {
		t.Fatalf("select 1: %v", err)
	}
	if _, err := svc.CertifyInvoice(context.Background(), CertifyInvoiceInput{
		InvoiceID: inv1.ID, CertifyPeriod: "2025-07", UserID: user.ID,
	}); err != nil {
		t.Fatalf("certify 1: %v", err)
	}

	stats, err := svc.GetCertificationStats(context.Background(), "")
	if err != nil {
		t.Fatalf("GetCertificationStats: %v", err)
	}
	if stats.TotalInvoices != 2 {
		t.Errorf("TotalInvoices = %d, want 2", stats.TotalInvoices)
	}
	if stats.PendingCount != 1 {
		t.Errorf("PendingCount = %d, want 1", stats.PendingCount)
	}
	if stats.CertifiedCount != 1 {
		t.Errorf("CertifiedCount = %d, want 1", stats.CertifiedCount)
	}
	if !floatEq(stats.TotalDeductible, 13) {
		t.Errorf("TotalDeductible = %v, want 13", stats.TotalDeductible)
	}
	// inv2 certification record was auto-created in pending
	_ = inv2
}

// =====================================================================
// Customs payments
// =====================================================================

func TestCreateCustomsPayment_Success(t *testing.T) {
	svc, db, _, user := newTestService(t)
	issueDate := time.Now()

	cert, err := svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo:            "CUS001",
		CustomsDeclarationNo: "DECL001",
		IssueDate:            &issueDate,
		ImportPort:           "上海海关",
		CustomsCode:          "2200",
		GoodsName:            "进口设备",
		GoodsCode:            "8471.30",
		OriginCountry:        "JP",
		DutiableValue:        10000,
		OriginalCurrency:     "USD",
		OriginalAmount:       1400,
		ExchangeRate:         7.14,
		CustomsDuty:          500,
		ImportVAT:            1430,
		UserID:               user.ID,
	})
	if err != nil {
		t.Fatalf("CreateCustomsPayment: %v", err)
	}
	if cert.PaymentNo != "CUS001" {
		t.Errorf("PaymentNo = %q", cert.PaymentNo)
	}
	if cert.DeductibleStatus != CustomsDeductiblePending {
		t.Errorf("DeductibleStatus = %q, want pending", cert.DeductibleStatus)
	}
	// A linked invoice (customs_vat) should be created.
	var inv model.Invoice
	if err := db.Where("id = ?", cert.InvoiceID).First(&inv).Error; err != nil {
		t.Fatalf("linked invoice not found: %v", err)
	}
	if inv.InvoiceKind != InvoiceKindCustomsVAT {
		t.Errorf("invoice kind = %q, want customs_vat", inv.InvoiceKind)
	}
	if inv.InvoiceDirection != InvoiceDirectionPurchase {
		t.Errorf("invoice direction = %q, want purchase", inv.InvoiceDirection)
	}
	// total = 10000 + 500 + 1430 + 0 = 11930; tax = 1430; excl = 10500
	if !floatEq(inv.TotalAmount, 11930) {
		t.Errorf("invoice TotalAmount = %v, want 11930", inv.TotalAmount)
	}
	if !floatEq(inv.TaxAmount, 1430) {
		t.Errorf("invoice TaxAmount = %v, want 1430", inv.TaxAmount)
	}
}

func TestCreateCustomsPayment_NoPaymentNo(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		ImportVAT: 100, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for missing payment no")
	}
	if !strings.Contains(err.Error(), "号码") {
		t.Errorf("error = %v", err)
	}
}

func TestCreateCustomsPayment_NoImportVAT(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS002", UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for missing import VAT")
	}
	if !strings.Contains(err.Error(), "增值税") {
		t.Errorf("error = %v", err)
	}
}

func TestCreateCustomsPayment_Duplicate(t *testing.T) {
	svc, _, _, user := newTestService(t)
	in := CustomsPaymentInput{
		PaymentNo: "CUS003", ImportVAT: 100, UserID: user.ID,
	}
	if _, err := svc.CreateCustomsPayment(context.Background(), in); err != nil {
		t.Fatalf("first create: %v", err)
	}
	_, err := svc.CreateCustomsPayment(context.Background(), in)
	if err == nil {
		t.Fatal("expected error for duplicate payment no")
	}
	if !strings.Contains(err.Error(), "已存在") {
		t.Errorf("error = %v", err)
	}
}

func TestGetCustomsPayment_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	cert, _ := svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS004", ImportVAT: 100, UserID: user.ID,
	})

	got, err := svc.GetCustomsPayment(context.Background(), cert.ID)
	if err != nil {
		t.Fatalf("GetCustomsPayment: %v", err)
	}
	if got.ID != cert.ID {
		t.Errorf("ID = %v, want %v", got.ID, cert.ID)
	}
}

func TestGetCustomsPayment_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	_, err := svc.GetCustomsPayment(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListCustomsPayments(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, _ = svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS-L-1", ImportVAT: 100, UserID: user.ID,
	})
	_, _ = svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS-L-2", ImportVAT: 200, UserID: user.ID,
	})

	all, err := svc.ListCustomsPayments(context.Background(), "", query.Scope{})
	if err != nil {
		t.Fatalf("ListCustomsPayments: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("len = %d, want 2", len(all))
	}

	pending, _ := svc.ListCustomsPayments(context.Background(), CustomsDeductiblePending, query.Scope{})
	if len(pending) != 2 {
		t.Errorf("pending len = %d, want 2", len(pending))
	}
}

func TestCertifyCustomsPayment_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	cert, _ := svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS-C-1", ImportVAT: 1430, UserID: user.ID,
	})

	certified, err := svc.CertifyCustomsPayment(context.Background(), cert.ID, "2025-07", user.ID)
	if err != nil {
		t.Fatalf("CertifyCustomsPayment: %v", err)
	}
	if certified.DeductibleStatus != CustomsDeductibleCertified {
		t.Errorf("DeductibleStatus = %q, want certified", certified.DeductibleStatus)
	}
	if !floatEq(certified.DeductibleAmount, 1430) {
		t.Errorf("DeductibleAmount = %v, want 1430", certified.DeductibleAmount)
	}
	if certified.CertifiedPeriod != "2025-07" {
		t.Errorf("CertifiedPeriod = %q", certified.CertifiedPeriod)
	}
}

func TestCertifyCustomsPayment_InvalidStatus(t *testing.T) {
	svc, _, _, user := newTestService(t)
	cert, _ := svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS-C-2", ImportVAT: 100, UserID: user.ID,
	})
	if _, err := svc.CertifyCustomsPayment(context.Background(), cert.ID, "2025-07", user.ID); err != nil {
		t.Fatalf("first certify: %v", err)
	}
	_, err := svc.CertifyCustomsPayment(context.Background(), cert.ID, "2025-08", user.ID)
	if err == nil {
		t.Fatal("expected error re-certifying")
	}
}

func TestRevokeCustomsPayment_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	cert, _ := svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS-R-1", ImportVAT: 100, UserID: user.ID,
	})
	if _, err := svc.CertifyCustomsPayment(context.Background(), cert.ID, "2025-07", user.ID); err != nil {
		t.Fatalf("certify: %v", err)
	}

	revoked, err := svc.RevokeCustomsPayment(context.Background(), cert.ID, user.ID)
	if err != nil {
		t.Fatalf("RevokeCustomsPayment: %v", err)
	}
	if revoked.DeductibleStatus != CustomsDeductibleRevoked {
		t.Errorf("DeductibleStatus = %q, want revoked", revoked.DeductibleStatus)
	}
}

func TestRevokeCustomsPayment_InvalidStatus(t *testing.T) {
	svc, _, _, user := newTestService(t)
	cert, _ := svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS-R-2", ImportVAT: 100, UserID: user.ID,
	})
	// pending cannot be revoked (only certified/selected)
	_, err := svc.RevokeCustomsPayment(context.Background(), cert.ID, user.ID)
	if err == nil {
		t.Fatal("expected error revoking pending cert")
	}
}

func TestGetCustomsPaymentStats(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, _ = svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS-S-1", ImportVAT: 100, UserID: user.ID,
	})
	cert2, _ := svc.CreateCustomsPayment(context.Background(), CustomsPaymentInput{
		PaymentNo: "CUS-S-2", ImportVAT: 200, UserID: user.ID,
	})
	if _, err := svc.CertifyCustomsPayment(context.Background(), cert2.ID, "2025-07", user.ID); err != nil {
		t.Fatalf("certify: %v", err)
	}

	stats, err := svc.GetCustomsPaymentStats(context.Background())
	if err != nil {
		t.Fatalf("GetCustomsPaymentStats: %v", err)
	}
	if stats.TotalCount != 2 {
		t.Errorf("TotalCount = %d, want 2", stats.TotalCount)
	}
	if stats.PendingCount != 1 {
		t.Errorf("PendingCount = %d, want 1", stats.PendingCount)
	}
	if stats.CertifiedCount != 1 {
		t.Errorf("CertifiedCount = %d, want 1", stats.CertifiedCount)
	}
	if !floatEq(stats.TotalImportVAT, 300) {
		t.Errorf("TotalImportVAT = %v, want 300", stats.TotalImportVAT)
	}
	if !floatEq(stats.TotalDeductible, 200) {
		t.Errorf("TotalDeductible = %v, want 200", stats.TotalDeductible)
	}
}

// =====================================================================
// Foreign invoices
// =====================================================================

func TestCreateForeignInvoice_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	issueDate := time.Now()

	inv, err := svc.CreateForeignInvoice(context.Background(), ForeignInvoiceInput{
		InvoiceNo:        "USD001",
		InvoiceKind:      InvoiceKindForeignCommercial,
		SellerName:       "Foreign Supplier Co.",
		SellerCountry:    "USA",
		BuyerName:        "本公司",
		OriginalAmount:   1000,
		OriginalCurrency: "USD",
		ExchangeRate:     7.2,
		IssueDate:        &issueDate,
		UserID:           user.ID,
	})
	if err != nil {
		t.Fatalf("CreateForeignInvoice: %v", err)
	}
	if inv.InvoiceDirection != InvoiceDirectionPurchase {
		t.Errorf("direction = %q, want purchase", inv.InvoiceDirection)
	}
	if inv.Currency != "USD" {
		t.Errorf("Currency = %q, want USD", inv.Currency)
	}
	// CNY amount = 1000 * 7.2 = 7200
	if !floatEq(inv.TotalAmount, 7200) {
		t.Errorf("TotalAmount = %v, want 7200", inv.TotalAmount)
	}
	if inv.Status != InvoiceStatusIssued {
		t.Errorf("Status = %q, want issued", inv.Status)
	}
	if inv.InvoiceKind != InvoiceKindForeignCommercial {
		t.Errorf("InvoiceKind = %q", inv.InvoiceKind)
	}
}

func TestCreateForeignInvoice_DefaultKind(t *testing.T) {
	svc, _, _, user := newTestService(t)
	inv, err := svc.CreateForeignInvoice(context.Background(), ForeignInvoiceInput{
		InvoiceNo: "USD002", OriginalCurrency: "USD", ExchangeRate: 7, UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("CreateForeignInvoice: %v", err)
	}
	if inv.InvoiceKind != InvoiceKindForeignCommercial {
		t.Errorf("default InvoiceKind = %q", inv.InvoiceKind)
	}
}

func TestCreateForeignInvoice_NoInvoiceNo(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CreateForeignInvoice(context.Background(), ForeignInvoiceInput{
		OriginalCurrency: "USD", ExchangeRate: 7, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for missing invoice no")
	}
}

func TestCreateForeignInvoice_CurrencyCNY(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CreateForeignInvoice(context.Background(), ForeignInvoiceInput{
		InvoiceNo: "USD003", OriginalCurrency: "CNY", ExchangeRate: 1, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for CNY currency")
	}
	if !strings.Contains(err.Error(), "CNY") {
		t.Errorf("error = %v", err)
	}
}

func TestCreateForeignInvoice_NoCurrency(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CreateForeignInvoice(context.Background(), ForeignInvoiceInput{
		InvoiceNo: "USD004", ExchangeRate: 7, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for missing currency")
	}
}

func TestCreateForeignInvoice_InvalidExchangeRate(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CreateForeignInvoice(context.Background(), ForeignInvoiceInput{
		InvoiceNo: "USD005", OriginalCurrency: "USD", ExchangeRate: 0, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for zero exchange rate")
	}
	if !strings.Contains(err.Error(), "汇率") {
		t.Errorf("error = %v", err)
	}
}

// =====================================================================
// Cash receipts
// =====================================================================

func TestCreateCashReceipt_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)

	r, err := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction:        model.CashReceivable,
		FundType:         model.FundGoods,
		CounterpartyName: "客户甲",
		Amount:           5000,
		Summary:          "货款收款",
		UserID:           user.ID,
	})
	if err != nil {
		t.Fatalf("CreateCashReceipt: %v", err)
	}
	if r.ReceiptNo == "" {
		t.Error("ReceiptNo should be generated")
	}
	if !strings.HasPrefix(r.ReceiptNo, "CR") {
		t.Errorf("ReceiptNo = %q, want prefix CR (receivable)", r.ReceiptNo)
	}
	if r.Status != model.CashDraft {
		t.Errorf("Status = %q, want draft", r.Status)
	}
	if r.Currency != "CNY" {
		t.Errorf("Currency = %q, want CNY", r.Currency)
	}
	if r.PaymentMethod != "bank_transfer" {
		t.Errorf("PaymentMethod = %q", r.PaymentMethod)
	}
	if r.ReceiptDate == "" {
		t.Error("ReceiptDate should default to today")
	}
}

func TestCreateCashReceipt_PayableUsesCPPrefix(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, err := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction:        model.CashPayable,
		FundType:         model.FundGoods,
		CounterpartyName: "供应商乙",
		Amount:           1000,
		UserID:           user.ID,
	})
	if err != nil {
		t.Fatalf("CreateCashReceipt: %v", err)
	}
	if !strings.HasPrefix(r.ReceiptNo, "CP") {
		t.Errorf("ReceiptNo = %q, want prefix CP (payable)", r.ReceiptNo)
	}
}

func TestCreateCashReceipt_ForeignCurrencyAmountBase(t *testing.T) {
	svc, _, _, user := newTestService(t)
	rate := 7.2
	r, err := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction:        model.CashReceivable,
		FundType:         model.FundGoods,
		CounterpartyName: "Foreign Customer",
		Amount:           1000,
		Currency:         "USD",
		ExchangeRate:     &rate,
		UserID:           user.ID,
	})
	if err != nil {
		t.Fatalf("CreateCashReceipt: %v", err)
	}
	if r.AmountBase == nil {
		t.Fatal("AmountBase should be set for foreign currency")
	}
	if !floatEq(*r.AmountBase, 7200) {
		t.Errorf("AmountBase = %v, want 7200", *r.AmountBase)
	}
}

func TestCreateCashReceipt_InvalidAmount(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 0, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for zero amount")
	}
	if !strings.Contains(err.Error(), "大于 0") {
		t.Errorf("error = %v", err)
	}
}

func TestGetCashReceipt_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})

	got, err := svc.GetCashReceipt(context.Background(), r.ID)
	if err != nil {
		t.Fatalf("GetCashReceipt: %v", err)
	}
	if got.ID != r.ID {
		t.Errorf("ID = %v", got.ID)
	}
}

func TestGetCashReceipt_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	_, err := svc.GetCashReceipt(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListCashReceipts_Filters(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, _ = svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "客户甲", Amount: 100, UserID: user.ID,
	})
	_, _ = svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashPayable, FundType: model.FundImprest,
		CounterpartyName: "供应商乙", Summary: "付供应商乙货款", Amount: 200, UserID: user.ID,
	})

	// filter by direction
	res, err := svc.ListCashReceipts(context.Background(), CashReceiptQuery{
		Page: 1, PageSize: 10, Direction: "receivable",
	})
	if err != nil {
		t.Fatalf("ListCashReceipts: %v", err)
	}
	if res.Total != 1 {
		t.Errorf("receivable Total = %d, want 1", res.Total)
	}

	// filter by fund type
	resF, _ := svc.ListCashReceipts(context.Background(), CashReceiptQuery{
		Page: 1, PageSize: 10, FundType: "imprest",
	})
	if resF.Total != 1 {
		t.Errorf("imprest Total = %d, want 1", resF.Total)
	}

	// filter by counterparty name (LIKE)
	resC, _ := svc.ListCashReceipts(context.Background(), CashReceiptQuery{
		Page: 1, PageSize: 10, CounterpartyName: "客户",
	})
	if resC.Total != 1 {
		t.Errorf("counterparty Total = %d, want 1", resC.Total)
	}

	// search
	resS, _ := svc.ListCashReceipts(context.Background(), CashReceiptQuery{
		Page: 1, PageSize: 10, Search: "乙",
	})
	if resS.Total != 1 {
		t.Errorf("search Total = %d, want 1", resS.Total)
	}
}

func TestUpdateCashReceipt_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})

	newAmount := 999.00
	newSummary := "更新摘要"
	updated, err := svc.UpdateCashReceipt(context.Background(), r.ID, UpdateCashReceiptInput{
		Amount: &newAmount, Summary: &newSummary,
	})
	if err != nil {
		t.Fatalf("UpdateCashReceipt: %v", err)
	}
	if updated.Amount != 999 {
		t.Errorf("Amount = %v, want 999", updated.Amount)
	}
	if updated.Summary != "更新摘要" {
		t.Errorf("Summary = %q", updated.Summary)
	}
}

func TestUpdateCashReceipt_NoChanges(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})

	updated, err := svc.UpdateCashReceipt(context.Background(), r.ID, UpdateCashReceiptInput{})
	if err != nil {
		t.Fatalf("UpdateCashReceipt: %v", err)
	}
	if updated.Amount != 100 {
		t.Errorf("Amount = %v, want unchanged 100", updated.Amount)
	}
}

func TestUpdateCashReceipt_NotDraft(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("Submit: %v", err)
	}

	newAmount := 999.00
	_, err := svc.UpdateCashReceipt(context.Background(), r.ID, UpdateCashReceiptInput{Amount: &newAmount})
	if err == nil {
		t.Fatal("expected error updating submitted receipt")
	}
}

func TestUpdateCashReceipt_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	newAmount := 999.00
	_, err := svc.UpdateCashReceipt(context.Background(), model.NewUUID(), UpdateCashReceiptInput{Amount: &newAmount})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestCashReceipt_FullWorkflow(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 1000, UserID: user.ID,
	})

	// draft → submitted
	submitted, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if submitted.Status != model.CashSubmitted {
		t.Errorf("Status = %q, want submitted", submitted.Status)
	}

	// submitted → approved
	approved, err := svc.ApproveCashReceipt(context.Background(), r.ID, user.ID, "通过")
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if approved.Status != model.CashApproved {
		t.Errorf("Status = %q, want approved", approved.Status)
	}
	if approved.ApproverID == nil || *approved.ApproverID != user.ID {
		t.Error("ApproverID not set")
	}
	if approved.ApprovalRemark != "通过" {
		t.Errorf("ApprovalRemark = %q", approved.ApprovalRemark)
	}

	// approved → posted
	posted, err := svc.PostCashReceipt(context.Background(), r.ID, user.ID, "Voucher001")
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if posted.Status != model.CashPosted {
		t.Errorf("Status = %q, want posted", posted.Status)
	}
	if posted.VoucherNo != "Voucher001" {
		t.Errorf("VoucherNo = %q", posted.VoucherNo)
	}
}

func TestSubmitCashReceipt_NotDraft(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("first submit: %v", err)
	}
	_, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID)
	if err == nil {
		t.Fatal("expected error re-submitting")
	}
}

func TestApproveCashReceipt_NotSubmitted(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	_, err := svc.ApproveCashReceipt(context.Background(), r.ID, user.ID, "")
	if err == nil {
		t.Fatal("expected error approving draft receipt")
	}
}

func TestRejectCashReceipt_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	rejected, err := svc.RejectCashReceipt(context.Background(), r.ID, user.ID, "单据错误")
	if err != nil {
		t.Fatalf("Reject: %v", err)
	}
	if rejected.Status != model.CashRejected {
		t.Errorf("Status = %q, want rejected", rejected.Status)
	}
	// rejected can be re-edited
	newAmount := 200.00
	if _, err := svc.UpdateCashReceipt(context.Background(), r.ID, UpdateCashReceiptInput{Amount: &newAmount}); err != nil {
		t.Fatalf("update after reject: %v", err)
	}
}

func TestRejectCashReceipt_NotSubmitted(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	_, err := svc.RejectCashReceipt(context.Background(), r.ID, user.ID, "")
	if err == nil {
		t.Fatal("expected error rejecting draft receipt")
	}
}

func TestPostCashReceipt_NoVoucherNo(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := svc.ApproveCashReceipt(context.Background(), r.ID, user.ID, ""); err != nil {
		t.Fatalf("approve: %v", err)
	}
	_, err := svc.PostCashReceipt(context.Background(), r.ID, user.ID, "")
	if err == nil {
		t.Fatal("expected error for empty voucher no")
	}
}

func TestPostCashReceipt_NotApproved(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	_, err := svc.PostCashReceipt(context.Background(), r.ID, user.ID, "V1")
	if err == nil {
		t.Fatal("expected error posting non-approved receipt")
	}
}

func TestVoidCashReceipt_Success(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	voided, err := svc.VoidCashReceipt(context.Background(), r.ID, user.ID, "作废")
	if err != nil {
		t.Fatalf("Void: %v", err)
	}
	if voided.Status != model.CashVoid {
		t.Errorf("Status = %q, want void", voided.Status)
	}
}

func TestVoidCashReceipt_PostedNotAllowed(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	// advance to posted
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := svc.ApproveCashReceipt(context.Background(), r.ID, user.ID, ""); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if _, err := svc.PostCashReceipt(context.Background(), r.ID, user.ID, "V1"); err != nil {
		t.Fatalf("post: %v", err)
	}
	_, err := svc.VoidCashReceipt(context.Background(), r.ID, user.ID, "x")
	if err == nil {
		t.Fatal("expected error voiding posted receipt")
	}
}

func TestDeleteCashReceipt_Success(t *testing.T) {
	svc, db, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	if err := svc.DeleteCashReceipt(context.Background(), r.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	var count int64
	db.Model(&model.CashReceipt{}).Where("id = ?", r.ID).Count(&count)
	if count != 0 {
		t.Errorf("receipt still present: %d", count)
	}
}

func TestDeleteCashReceipt_NotDraft(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 100, UserID: user.ID,
	})
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	err := svc.DeleteCashReceipt(context.Background(), r.ID)
	if err == nil {
		t.Fatal("expected error deleting submitted receipt")
	}
}

func TestDeleteCashReceipt_NotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	err := svc.DeleteCashReceipt(context.Background(), model.NewUUID())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// =====================================================================
// Cash receipt write-offs (reconciliation)
// =====================================================================

func TestCreateCashReceiptWriteOff_Partial(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 1000, UserID: user.ID,
	})
	// advance to approved (write-off allowed on approved/posted)
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := svc.ApproveCashReceipt(context.Background(), r.ID, user.ID, ""); err != nil {
		t.Fatalf("approve: %v", err)
	}

	wo, err := svc.CreateCashReceiptWriteOff(context.Background(), CreateCashReceiptWriteOffInput{
		ReceiptID: r.ID, WriteOffAmount: 400, UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("CreateCashReceiptWriteOff: %v", err)
	}
	if wo.WriteOffAmount != 400 {
		t.Errorf("WriteOffAmount = %v, want 400", wo.WriteOffAmount)
	}
	// status should remain approved (not fully reconciled)
	got, _ := svc.GetCashReceipt(context.Background(), r.ID)
	if got.Status == model.CashReconciled {
		t.Errorf("Status = %q, should not be reconciled yet", got.Status)
	}
}

func TestCreateCashReceiptWriteOff_FullReconciled(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 1000, UserID: user.ID,
	})
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := svc.ApproveCashReceipt(context.Background(), r.ID, user.ID, ""); err != nil {
		t.Fatalf("approve: %v", err)
	}

	if _, err := svc.CreateCashReceiptWriteOff(context.Background(), CreateCashReceiptWriteOffInput{
		ReceiptID: r.ID, WriteOffAmount: 1000, UserID: user.ID,
	}); err != nil {
		t.Fatalf("write-off: %v", err)
	}
	got, _ := svc.GetCashReceipt(context.Background(), r.ID)
	if got.Status != model.CashReconciled {
		t.Errorf("Status = %q, want reconciled", got.Status)
	}
}

func TestCreateCashReceiptWriteOff_OverAmount(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 1000, UserID: user.ID,
	})
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := svc.ApproveCashReceipt(context.Background(), r.ID, user.ID, ""); err != nil {
		t.Fatalf("approve: %v", err)
	}

	_, err := svc.CreateCashReceiptWriteOff(context.Background(), CreateCashReceiptWriteOffInput{
		ReceiptID: r.ID, WriteOffAmount: 1500, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for write-off exceeding amount")
	}
	if !strings.Contains(err.Error(), "超出") {
		t.Errorf("error = %v", err)
	}
}

func TestCreateCashReceiptWriteOff_InvalidAmount(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 1000, UserID: user.ID,
	})
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := svc.ApproveCashReceipt(context.Background(), r.ID, user.ID, ""); err != nil {
		t.Fatalf("approve: %v", err)
	}

	_, err := svc.CreateCashReceiptWriteOff(context.Background(), CreateCashReceiptWriteOffInput{
		ReceiptID: r.ID, WriteOffAmount: 0, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for zero write-off amount")
	}
}

func TestCreateCashReceiptWriteOff_WrongStatus(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 1000, UserID: user.ID,
	})
	// still draft
	_, err := svc.CreateCashReceiptWriteOff(context.Background(), CreateCashReceiptWriteOffInput{
		ReceiptID: r.ID, WriteOffAmount: 100, UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error write-off on draft receipt")
	}
}

func TestCreateCashReceiptWriteOff_ReceiptNotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CreateCashReceiptWriteOff(context.Background(), CreateCashReceiptWriteOffInput{
		ReceiptID: model.NewUUID(), WriteOffAmount: 100, UserID: user.ID,
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListCashReceiptWriteOffs(t *testing.T) {
	svc, _, _, user := newTestService(t)
	r, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 1000, UserID: user.ID,
	})
	if _, err := svc.SubmitCashReceipt(context.Background(), r.ID, user.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := svc.ApproveCashReceipt(context.Background(), r.ID, user.ID, ""); err != nil {
		t.Fatalf("approve: %v", err)
	}
	_, _ = svc.CreateCashReceiptWriteOff(context.Background(), CreateCashReceiptWriteOffInput{
		ReceiptID: r.ID, WriteOffAmount: 300, UserID: user.ID,
	})
	_, _ = svc.CreateCashReceiptWriteOff(context.Background(), CreateCashReceiptWriteOffInput{
		ReceiptID: r.ID, WriteOffAmount: 700, UserID: user.ID,
	})

	list, err := svc.ListCashReceiptWriteOffs(context.Background(), r.ID)
	if err != nil {
		t.Fatalf("ListCashReceiptWriteOffs: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
}

func TestGetCashReceiptStats(t *testing.T) {
	svc, _, _, user := newTestService(t)
	// Create receivable receipts in various statuses
	r1, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundGoods,
		CounterpartyName: "x", Amount: 1000, UserID: user.ID,
	})
	r2, _ := svc.CreateCashReceipt(context.Background(), CreateCashReceiptInput{
		Direction: model.CashReceivable, FundType: model.FundImprest,
		CounterpartyName: "y", Amount: 500, UserID: user.ID,
	})
	// advance r1 to submitted (counts toward stats)
	_, _ = svc.SubmitCashReceipt(context.Background(), r1.ID, user.ID)
	_ = r2

	stats, err := svc.GetCashReceiptStats(context.Background(), model.CashReceivable, "", "", "")
	if err != nil {
		t.Fatalf("GetCashReceiptStats: %v", err)
	}
	// r1 is submitted, r2 is draft (excluded since only submitted/approved/posted/reconciled count)
	totalCount := int64(0)
	totalAmount := 0.0
	for _, s := range stats {
		totalCount += s.Count
		totalAmount += s.Amount
	}
	if totalCount != 1 {
		t.Errorf("totalCount = %d, want 1", totalCount)
	}
	if !floatEq(totalAmount, 1000) {
		t.Errorf("totalAmount = %v, want 1000", totalAmount)
	}
}

// =====================================================================
// List OCR results (no OCR service needed)
// =====================================================================

func TestListOCRResults_Empty(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	list, err := svc.ListOCRResults(context.Background(), model.NewUUID())
	if err != nil {
		t.Fatalf("ListOCRResults: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("len = %d, want 0", len(list))
	}
}

// =====================================================================
// Cache path (when cache is non-nil but backed by an in-memory store the
// invalidate path is exercised). We use a nil-trace service here to also
// exercise the cache code path which the DB-only helper above skips.
// =====================================================================

func TestListInvoices_WithCache(t *testing.T) {
	// Build a service with a real cache to cover the cache GetJSON path.
	db := testutil.NewTestDB(t)
	traceSvc := trace.NewService(db)
	c := newTestCache(t)
	svc := NewService(db, traceSvc, c)
	cust := testutil.SeedCustomer(t, db, "C001", "客户")
	user := testutil.SeedUserWithRoles(t, db, "u", "p", nil)

	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 100)

	// First call populates cache, second reads from cache.
	res1, err := svc.ListInvoices(context.Background(), query.Page{
		Page: 1, PageSize: 10, Direction: InvoiceDirectionSales,
	})
	if err != nil {
		t.Fatalf("ListInvoices 1: %v", err)
	}
	if res1.Total != 1 {
		t.Errorf("Total = %d, want 1", res1.Total)
	}
	res2, err := svc.ListInvoices(context.Background(), query.Page{
		Page: 1, PageSize: 10, Direction: InvoiceDirectionSales,
	})
	if err != nil {
		t.Fatalf("ListInvoices 2: %v", err)
	}
	if res2.Total != 1 {
		t.Errorf("Total = %d, want 1", res2.Total)
	}
	if res2.Items[0].ID != inv.ID {
		t.Errorf("cached item ID = %v", res2.Items[0].ID)
	}

	// Invalidating via a write (DeleteInvoice) should make a fresh DB read.
	if err := svc.DeleteInvoice(context.Background(), inv.ID); err != nil {
		t.Fatalf("DeleteInvoice: %v", err)
	}
	res3, _ := svc.ListInvoices(context.Background(), query.Page{
		Page: 1, PageSize: 10, Direction: InvoiceDirectionSales,
	})
	if res3.Total != 0 {
		t.Errorf("after delete Total = %d, want 0", res3.Total)
	}
}

func TestListPayments_WithCache(t *testing.T) {
	db := testutil.NewTestDB(t)
	traceSvc := trace.NewService(db)
	c := newTestCache(t)
	svc := NewService(db, traceSvc, c)
	cust := testutil.SeedCustomer(t, db, "C001", "客户")
	user := testutil.SeedUserWithRoles(t, db, "u", "p", nil)

	inv := mustCreateInvoice(t, svc, cust.ID, user.ID, 1000)
	_, _ = svc.RecordPayment(context.Background(), PaymentInput{
		InvoiceID: inv.ID, Amount: 100, UserID: user.ID,
	})

	res, err := svc.ListPayments(context.Background(), query.Page{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListPayments: %v", err)
	}
	if res.Total != 1 {
		t.Errorf("Total = %d, want 1", res.Total)
	}
	// second call hits cache
	res2, _ := svc.ListPayments(context.Background(), query.Page{Page: 1, PageSize: 10})
	if res2.Total != 1 {
		t.Errorf("cached Total = %d, want 1", res2.Total)
	}
}

// =====================================================================
// OCR parsing helpers (pure functions, no external OCR service needed)
// =====================================================================

func TestNormalizeLabel(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"发票号码", "发票号码"},
		{"发票 号码", "发票号码"},
		{"发票：号码", "发票:号码"},
		{" 价税合计 ", "价税合计"},
	}
	for _, c := range cases {
		if got := normalizeLabel(c.in); got != c.want {
			t.Errorf("normalizeLabel(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFirstNonEmpty(t *testing.T) {
	if got := firstNonEmpty("", "", "third"); got != "third" {
		t.Errorf("firstNonEmpty = %q, want third", got)
	}
	if got := firstNonEmpty("first", "second"); got != "first" {
		t.Errorf("firstNonEmpty = %q, want first", got)
	}
	if got := firstNonEmpty("", ""); got != "" {
		t.Errorf("firstNonEmpty = %q, want empty", got)
	}
}

func TestParseAmount(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"", 0},
		{"1,234.56", 1234.56},
		{"¥99.90", 99.90},
		{"￥100", 100},
		{"  50.5  ", 50.5},
		{"abc", 0},
		{"1000", 1000},
	}
	for _, c := range cases {
		if got := parseAmount(c.in); !floatEq(got, c.want) {
			t.Errorf("parseAmount(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestParseDate(t *testing.T) {
	cases := []string{"2024-01-15", "2024/01/15", "2024年01月15日", "20240115"}
	for _, s := range cases {
		tm, err := parseDate(s)
		if err != nil {
			t.Errorf("parseDate(%q) error: %v", s, err)
			continue
		}
		if tm.Year() != 2024 || tm.Month() != 1 || tm.Day() != 15 {
			t.Errorf("parseDate(%q) = %v, want 2024-01-15", s, tm)
		}
	}
	if _, err := parseDate("invalid"); err == nil {
		t.Error("parseDate(invalid) should error")
	}
}

func TestExtractByRegex(t *testing.T) {
	text := "发票号码：12345678901234567890 税额：¥56.78"
	if got := extractByRegex(text, `发票号码[：:]\s*(\d{20})`); got != "12345678901234567890" {
		t.Errorf("extractByRegex invoice no = %q", got)
	}
	if got := extractByRegex(text, `税\s*额[：:]\s*¥?([\d,]+\.?\d*)`); got != "56.78" {
		t.Errorf("extractByRegex tax = %q", got)
	}
	if got := extractByRegex("no match", `发票号码[：:]\s*(\d{20})`); got != "" {
		t.Errorf("extractByRegex no-match = %q, want empty", got)
	}
}

func TestParseInvoiceFromOCR_LayoutHints(t *testing.T) {
	result := &ocr.ExtractResult{
		RawText: "增值税普通发票",
		LayoutHints: []ocr.LayoutBlock{
			{Label: "发票号码", Value: "09900000000012345678"},
			{Label: "购买方名称", Value: "测试购买方"},
			{Label: "购买方税号", Value: "91110000XXXXXXXXXX"},
			{Label: "销售方名称", Value: "测试销售方"},
			{Label: "销售方税号", Value: "91330000YYYYYYYYYY"},
			{Label: "价税合计", Value: "¥1,130.00"},
			{Label: "税额", Value: "130.00"},
			{Label: "不含税金额", Value: "1,000.00"},
			{Label: "开票日期", Value: "2024-06-01"},
		},
	}
	p := parseInvoiceFromOCR(result)
	if p.InvoiceNo != "09900000000012345678" {
		t.Errorf("InvoiceNo = %q", p.InvoiceNo)
	}
	if p.BuyerName != "测试购买方" {
		t.Errorf("BuyerName = %q", p.BuyerName)
	}
	if p.SellerTaxNo != "91330000YYYYYYYYYY" {
		t.Errorf("SellerTaxNo = %q", p.SellerTaxNo)
	}
	if !floatEq(p.TotalAmount, 1130) {
		t.Errorf("TotalAmount = %v, want 1130", p.TotalAmount)
	}
	if !floatEq(p.TaxAmount, 130) {
		t.Errorf("TaxAmount = %v, want 130", p.TaxAmount)
	}
	if !floatEq(p.AmountExclTax, 1000) {
		t.Errorf("AmountExclTax = %v, want 1000", p.AmountExclTax)
	}
	if p.InvoiceKind != InvoiceKindDigitalNormal {
		t.Errorf("InvoiceKind = %q, want digital_normal", p.InvoiceKind)
	}
	if p.IssueDate == nil || p.IssueDate.Year() != 2024 {
		t.Errorf("IssueDate = %v, want 2024", p.IssueDate)
	}
}

func TestParseInvoiceFromOCR_SpecialInvoice(t *testing.T) {
	result := &ocr.ExtractResult{
		RawText: "增值税专用发票",
	}
	p := parseInvoiceFromOCR(result)
	if p.InvoiceKind != InvoiceKindDigitalSpecial {
		t.Errorf("InvoiceKind = %q, want digital_special", p.InvoiceKind)
	}
}

func TestParseInvoiceFromOCR_RawTextFallback(t *testing.T) {
	// No LayoutHints; rely on regex extraction from RawText.
	result := &ocr.ExtractResult{
		RawText: "发票号码：12345678901234567890 价税合计（小写）：¥2,260.00 税额：¥260.00",
	}
	p := parseInvoiceFromOCR(result)
	if p.InvoiceNo != "12345678901234567890" {
		t.Errorf("InvoiceNo = %q", p.InvoiceNo)
	}
	if !floatEq(p.TotalAmount, 2260) {
		t.Errorf("TotalAmount = %v, want 2260", p.TotalAmount)
	}
	if !floatEq(p.TaxAmount, 260) {
		t.Errorf("TaxAmount = %v, want 260", p.TaxAmount)
	}
	// AmountExclTax should be backfilled: 2260 - 260 = 2000
	if !floatEq(p.AmountExclTax, 2000) {
		t.Errorf("AmountExclTax = %v, want 2000 (backfilled)", p.AmountExclTax)
	}
}

func TestParseInvoiceFromOCR_Empty(t *testing.T) {
	p := parseInvoiceFromOCR(&ocr.ExtractResult{})
	if p.InvoiceNo != "" {
		t.Errorf("InvoiceNo = %q, want empty", p.InvoiceNo)
	}
	if p.InvoiceKind != InvoiceKindDigitalNormal {
		t.Errorf("InvoiceKind = %q, want digital_normal", p.InvoiceKind)
	}
	if p.TotalAmount != 0 {
		t.Errorf("TotalAmount = %v, want 0", p.TotalAmount)
	}
}

func TestSetContractService(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	// Should not panic; the setter simply stores the pointer.
	svc.SetContractService(nil)
}

// =====================================================================
// Additional certification edge cases
// =====================================================================

func TestRevokeCertification_FromCertified(t *testing.T) {
	svc, _, _, user := newTestService(t)
	// Receive a purchase invoice then select + certify, then revoke from certified.
	pi, err := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PUR-REV-001", SellerName: "供应商", BuyerName: "本公司",
		AmountExclTax: 1000, TaxAmount: 130, TotalAmount: 1130,
		UserID: user.ID,
	})
	if err != nil {
		t.Fatalf("ReceivePurchaseInvoice: %v", err)
	}
	if _, err := svc.SelectForCertification(context.Background(), pi.ID, user.ID); err != nil {
		t.Fatalf("SelectForCertification: %v", err)
	}
	if _, err := svc.CertifyInvoice(context.Background(), CertifyInvoiceInput{
		InvoiceID: pi.ID, CertifyPeriod: "2024-06", UserID: user.ID,
	}); err != nil {
		t.Fatalf("CertifyInvoice: %v", err)
	}
	revoked, err := svc.RevokeCertification(context.Background(), pi.ID, user.ID, "申报前撤销")
	if err != nil {
		t.Fatalf("RevokeCertification: %v", err)
	}
	if revoked.SelectStatus != CertStatusRevoked {
		// Note: RevokeCertification returns the in-memory cert before refetch;
		// verify via DB if needed.
		var fresh model.InvoiceCertification
		svc.db.Where("invoice_id = ?", pi.ID).First(&fresh)
		if fresh.SelectStatus != CertStatusRevoked {
			t.Errorf("SelectStatus = %q, want revoked", fresh.SelectStatus)
		}
	}
}

func TestRevokeCertification_WrongStatus(t *testing.T) {
	svc, _, _, user := newTestService(t)
	pi, _ := svc.ReceivePurchaseInvoice(context.Background(), ReceivePurchaseInvoiceInput{
		InvoiceNo: "PUR-REV-002", SellerName: "供应商", BuyerName: "本公司",
		AmountExclTax: 1000, TaxAmount: 130, TotalAmount: 1130,
		UserID: user.ID,
	})
	// cert is pending (not selected/certified) → cannot revoke
	_, err := svc.RevokeCertification(context.Background(), pi.ID, user.ID, "")
	if err == nil {
		t.Fatal("expected error revoking pending cert")
	}
	if !strings.Contains(err.Error(), "不可撤销") {
		t.Errorf("error = %v", err)
	}
}

func TestRevokeCertification_NotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.RevokeCertification(context.Background(), model.NewUUID(), user.ID, "")
	if err == nil {
		t.Fatal("expected error for non-existent cert")
	}
	if !strings.Contains(err.Error(), "认证记录") {
		t.Errorf("error = %v", err)
	}
}

func TestCertifyInvoice_NotFound(t *testing.T) {
	svc, _, _, user := newTestService(t)
	_, err := svc.CertifyInvoice(context.Background(), CertifyInvoiceInput{
		InvoiceID: model.NewUUID(), CertifyPeriod: "2024-06", UserID: user.ID,
	})
	if err == nil {
		t.Fatal("expected error for non-existent cert")
	}
	if !strings.Contains(err.Error(), "认证记录") {
		t.Errorf("error = %v", err)
	}
}
