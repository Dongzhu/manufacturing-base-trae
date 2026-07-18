package signature

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/testutil"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewService(db)
}

// makePNG creates a valid PNG image as bytes.
func makePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

// makeFileV2 creates a multipart.File using a bytes.Reader directly.
// multipart.File implements Read, ReadAt, Seek - bytes.Reader implements Read/Seek
// but not ReadAt. We use a wrapper.
type fileReader struct {
	*bytes.Reader
}

func (f *fileReader) ReadAt(p []byte, off int64) (int, error) {
	return f.Reader.ReadAt(p, off)
}

func (f *fileReader) Close() error { return nil }

func makeFileV2(data []byte) multipart.File {
	return &fileReader{Reader: bytes.NewReader(data)}
}

// ============================ Seals ============================

func TestListSeals_Empty(t *testing.T) {
	svc := newTestService(t)
	seals, err := svc.ListSeals(context.Background())
	if err != nil {
		t.Fatalf("ListSeals: %v", err)
	}
	if len(seals) != 0 {
		t.Errorf("len = %d, want 0", len(seals))
	}
}

func TestCreateSeal_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 10, 10)

	seal, err := svc.CreateSeal(ctx, SealInput{
		SealName: "Company Seal",
		SealType: "company",
		Width:    100,
		Height:   100,
	}, makeFileV2(pngData))
	if err != nil {
		t.Fatalf("CreateSeal: %v", err)
	}
	if seal.ID == "" {
		t.Error("ID empty")
	}
	if seal.SealName != "Company Seal" {
		t.Errorf("SealName = %q", seal.SealName)
	}
	if seal.SealType != "company" {
		t.Errorf("SealType = %q", seal.SealType)
	}
	if seal.MimeType != "image/png" {
		t.Errorf("MimeType = %q", seal.MimeType)
	}
	if seal.FileSize != int64(len(pngData)) {
		t.Errorf("FileSize = %d, want %d", seal.FileSize, len(pngData))
	}
	if seal.Width != 100 {
		t.Errorf("Width = %d, want 100", seal.Width)
	}
	if seal.Height != 100 {
		t.Errorf("Height = %d, want 100", seal.Height)
	}
	if !seal.IsActive {
		t.Error("IsActive = false, want true")
	}
}

func TestCreateSeal_AutoDimensions(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 20, 15)

	seal, err := svc.CreateSeal(ctx, SealInput{
		SealName: "Auto",
		SealType: "personal",
	}, makeFileV2(pngData))
	if err != nil {
		t.Fatalf("CreateSeal: %v", err)
	}
	if seal.Width != 20 {
		t.Errorf("Width = %d, want 20 (auto)", seal.Width)
	}
	if seal.Height != 15 {
		t.Errorf("Height = %d, want 15 (auto)", seal.Height)
	}
}

func TestCreateSeal_DefaultClearsOthers(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 5, 5)

	// Create first default seal
	first, err := svc.CreateSeal(ctx, SealInput{
		SealName: "First", SealType: "company", IsDefault: true,
	}, makeFileV2(pngData))
	if err != nil {
		t.Fatalf("CreateSeal first: %v", err)
	}
	if !first.IsDefault {
		t.Error("first IsDefault = false")
	}
	// Create second default - should clear first
	second, err := svc.CreateSeal(ctx, SealInput{
		SealName: "Second", SealType: "company", IsDefault: true,
	}, makeFileV2(pngData))
	if err != nil {
		t.Fatalf("CreateSeal second: %v", err)
	}
	if !second.IsDefault {
		t.Error("second IsDefault = false")
	}
	// Verify first is no longer default
	seals, _ := svc.ListSeals(ctx)
	defaultCount := 0
	for _, s := range seals {
		if s.IsDefault {
			defaultCount++
		}
	}
	if defaultCount != 1 {
		t.Errorf("defaultCount = %d, want 1", defaultCount)
	}
}

func TestCreateSeal_InvalidImage(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	_, err := svc.CreateSeal(ctx, SealInput{
		SealName: "Bad", SealType: "company",
	}, makeFileV2([]byte("not an image")))
	if err != ErrInvalidImage {
		t.Errorf("err = %v, want ErrInvalidImage", err)
	}
}

func TestCreateSeal_EmptyFile(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	_, err := svc.CreateSeal(ctx, SealInput{
		SealName: "Empty", SealType: "company",
	}, makeFileV2([]byte{}))
	if err != ErrInvalidImage {
		t.Errorf("err = %v, want ErrInvalidImage", err)
	}
}

func TestGetSeal_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 5, 5)
	created, err := svc.CreateSeal(ctx, SealInput{
		SealName: "Get", SealType: "company",
	}, makeFileV2(pngData))
	if err != nil {
		t.Fatalf("CreateSeal: %v", err)
	}
	seal, err := svc.GetSeal(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetSeal: %v", err)
	}
	if seal.SealName != "Get" {
		t.Errorf("SealName = %q", seal.SealName)
	}
}

func TestGetSeal_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetSeal(context.Background(), model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetDefaultSeal_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 5, 5)
	_, err := svc.CreateSeal(ctx, SealInput{
		SealName: "Default", SealType: "company", IsDefault: true,
	}, makeFileV2(pngData))
	if err != nil {
		t.Fatalf("CreateSeal: %v", err)
	}
	seal, err := svc.GetDefaultSeal(ctx)
	if err != nil {
		t.Fatalf("GetDefaultSeal: %v", err)
	}
	if seal.SealName != "Default" {
		t.Errorf("SealName = %q", seal.SealName)
	}
}

func TestGetDefaultSeal_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetDefaultSeal(context.Background())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdateSeal_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 5, 5)
	created, err := svc.CreateSeal(ctx, SealInput{
		SealName: "Old", SealType: "company",
	}, makeFileV2(pngData))
	if err != nil {
		t.Fatalf("CreateSeal: %v", err)
	}
	updated, err := svc.UpdateSeal(ctx, created.ID, SealInput{
		SealName: "New", SealType: "personal", Width: 50, Height: 50,
	}, nil)
	if err != nil {
		t.Fatalf("UpdateSeal: %v", err)
	}
	if updated.SealName != "New" {
		t.Errorf("SealName = %q, want New", updated.SealName)
	}
	if updated.SealType != "personal" {
		t.Errorf("SealType = %q", updated.SealType)
	}
	if updated.Width != 50 {
		t.Errorf("Width = %d", updated.Width)
	}
}

func TestUpdateSeal_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.UpdateSeal(context.Background(), model.NewUUID(), SealInput{
		SealName: "X", SealType: "company",
	}, nil)
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdateSeal_WithNewImage(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	created, err := svc.CreateSeal(ctx, SealInput{
		SealName: "Img", SealType: "company",
	}, makeFileV2(makePNG(t, 5, 5)))
	if err != nil {
		t.Fatalf("CreateSeal: %v", err)
	}
	newImg := makePNG(t, 10, 10)
	updated, err := svc.UpdateSeal(ctx, created.ID, SealInput{
		SealName: "Img", SealType: "company",
	}, makeFileV2(newImg))
	if err != nil {
		t.Fatalf("UpdateSeal: %v", err)
	}
	if updated.FileSize != int64(len(newImg)) {
		t.Errorf("FileSize = %d, want %d", updated.FileSize, len(newImg))
	}
}

func TestDeleteSeal_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	created, _ := svc.CreateSeal(ctx, SealInput{
		SealName: "Del", SealType: "company",
	}, makeFileV2(makePNG(t, 5, 5)))
	if err := svc.DeleteSeal(ctx, created.ID); err != nil {
		t.Fatalf("DeleteSeal: %v", err)
	}
	_, err := svc.GetSeal(ctx, created.ID)
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestDeleteSeal_NotFound(t *testing.T) {
	svc := newTestService(t)
	err := svc.DeleteSeal(context.Background(), model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestSetDefaultSeal_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 5, 5)
	first, _ := svc.CreateSeal(ctx, SealInput{SealName: "F", SealType: "c", IsDefault: true}, makeFileV2(pngData))
	second, _ := svc.CreateSeal(ctx, SealInput{SealName: "S", SealType: "c"}, makeFileV2(pngData))

	if err := svc.SetDefaultSeal(ctx, second.ID); err != nil {
		t.Fatalf("SetDefaultSeal: %v", err)
	}
	// First should no longer be default
	firstSeal, _ := svc.GetSeal(ctx, first.ID)
	if firstSeal.IsDefault {
		t.Error("first still default")
	}
	// Second should be default
	secondSeal, _ := svc.GetSeal(ctx, second.ID)
	if !secondSeal.IsDefault {
		t.Error("second not default")
	}
}

func TestSetDefaultSeal_NotFound(t *testing.T) {
	svc := newTestService(t)
	err := svc.SetDefaultSeal(context.Background(), model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetSealImageBase64_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 5, 5)
	created, _ := svc.CreateSeal(ctx, SealInput{SealName: "B64", SealType: "c"}, makeFileV2(pngData))
	b64, err := svc.GetSealImageBase64(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetSealImageBase64: %v", err)
	}
	if b64 == "" {
		t.Error("b64 empty")
	}
}

func TestGetSealImageBase64_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetSealImageBase64(context.Background(), model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// ============================ Signatures ============================

func TestListSignatures_Empty(t *testing.T) {
	svc := newTestService(t)
	sigs, err := svc.ListSignatures(context.Background())
	if err != nil {
		t.Fatalf("ListSignatures: %v", err)
	}
	if len(sigs) != 0 {
		t.Errorf("len = %d, want 0", len(sigs))
	}
}

func TestCreateSignature_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 10, 5)

	sig, err := svc.CreateSignature(ctx, SignatureInput{
		SignatureName: "John Sig",
		SignerName:    "John Doe",
		SignerTitle:   "Manager",
		SignerID:      "EMP001",
		Width:         150,
		Height:        60,
	}, makeFileV2(pngData))
	if err != nil {
		t.Fatalf("CreateSignature: %v", err)
	}
	if sig.ID == "" {
		t.Error("ID empty")
	}
	if sig.SignatureName != "John Sig" {
		t.Errorf("SignatureName = %q", sig.SignatureName)
	}
	if sig.SignerName != "John Doe" {
		t.Errorf("SignerName = %q", sig.SignerName)
	}
	if sig.SignerTitle != "Manager" {
		t.Errorf("SignerTitle = %q", sig.SignerTitle)
	}
	if sig.SignerID != "EMP001" {
		t.Errorf("SignerID = %q", sig.SignerID)
	}
	if sig.MimeType != "image/png" {
		t.Errorf("MimeType = %q", sig.MimeType)
	}
}

func TestCreateSignature_InvalidImage(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.CreateSignature(context.Background(), SignatureInput{
		SignatureName: "Bad", SignerName: "X",
	}, makeFileV2([]byte("not png")))
	if err != ErrInvalidImage {
		t.Errorf("err = %v, want ErrInvalidImage", err)
	}
}

func TestGetSignature_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	created, _ := svc.CreateSignature(ctx, SignatureInput{
		SignatureName: "S", SignerName: "N",
	}, makeFileV2(makePNG(t, 5, 5)))
	sig, err := svc.GetSignature(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetSignature: %v", err)
	}
	if sig.SignatureName != "S" {
		t.Errorf("SignatureName = %q", sig.SignatureName)
	}
}

func TestGetSignature_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetSignature(context.Background(), model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetDefaultSignature_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetDefaultSignature(context.Background())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetDefaultSignature_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	_, err := svc.CreateSignature(ctx, SignatureInput{
		SignatureName: "Def", SignerName: "N", IsDefault: true,
	}, makeFileV2(makePNG(t, 5, 5)))
	if err != nil {
		t.Fatalf("CreateSignature: %v", err)
	}
	sig, err := svc.GetDefaultSignature(ctx)
	if err != nil {
		t.Fatalf("GetDefaultSignature: %v", err)
	}
	if sig.SignatureName != "Def" {
		t.Errorf("SignatureName = %q", sig.SignatureName)
	}
}

func TestDeleteSignature_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	created, _ := svc.CreateSignature(ctx, SignatureInput{
		SignatureName: "Del", SignerName: "N",
	}, makeFileV2(makePNG(t, 5, 5)))
	if err := svc.DeleteSignature(ctx, created.ID); err != nil {
		t.Fatalf("DeleteSignature: %v", err)
	}
	_, err := svc.GetSignature(ctx, created.ID)
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestDeleteSignature_NotFound(t *testing.T) {
	svc := newTestService(t)
	err := svc.DeleteSignature(context.Background(), model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestSetDefaultSignature_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 5, 5)
	first, _ := svc.CreateSignature(ctx, SignatureInput{SignatureName: "F", SignerName: "N", IsDefault: true}, makeFileV2(pngData))
	second, _ := svc.CreateSignature(ctx, SignatureInput{SignatureName: "S", SignerName: "N"}, makeFileV2(pngData))

	if err := svc.SetDefaultSignature(ctx, second.ID); err != nil {
		t.Fatalf("SetDefaultSignature: %v", err)
	}
	firstSig, _ := svc.GetSignature(ctx, first.ID)
	if firstSig.IsDefault {
		t.Error("first still default")
	}
	secondSig, _ := svc.GetSignature(ctx, second.ID)
	if !secondSig.IsDefault {
		t.Error("second not default")
	}
}

func TestSetDefaultSignature_NotFound(t *testing.T) {
	svc := newTestService(t)
	err := svc.SetDefaultSignature(context.Background(), model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGetSignatureImageBase64_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pngData := makePNG(t, 5, 5)
	created, _ := svc.CreateSignature(ctx, SignatureInput{SignatureName: "B", SignerName: "N"}, makeFileV2(pngData))
	b64, err := svc.GetSignatureImageBase64(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetSignatureImageBase64: %v", err)
	}
	if b64 == "" {
		t.Error("b64 empty")
	}
}

func TestGetSignatureImageBase64_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetSignatureImageBase64(context.Background(), model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// ============================ SignaturePosition ============================

func TestListPositions_Empty(t *testing.T) {
	svc := newTestService(t)
	positions, err := svc.ListPositions(context.Background(), "quality_report")
	if err != nil {
		t.Fatalf("ListPositions: %v", err)
	}
	if len(positions) != 0 {
		t.Errorf("len = %d, want 0", len(positions))
	}
}

func TestListPositions_AllEntityType(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	// Create positions for different entity types
	svc.UpsertPosition(ctx, PositionInput{
		EntityType: "quality_report", DocumentType: "report",
		PositionX: 100, PositionY: 200, Sequence: 1, IsEnabled: true,
	})
	svc.UpsertPosition(ctx, PositionInput{
		EntityType: "shipment", DocumentType: "certificate",
		PositionX: 50, PositionY: 60, Sequence: 1, IsEnabled: true,
	})
	// Empty entityType should return all
	all, err := svc.ListPositions(ctx, "")
	if err != nil {
		t.Fatalf("ListPositions: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("len(all) = %d, want 2", len(all))
	}
	// Filter by quality_report
	qr, err := svc.ListPositions(ctx, "quality_report")
	if err != nil {
		t.Fatalf("ListPositions: %v", err)
	}
	if len(qr) != 1 {
		t.Errorf("len(qr) = %d, want 1", len(qr))
	}
}

func TestUpsertPosition_Create(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pos, err := svc.UpsertPosition(ctx, PositionInput{
		EntityType: "quality_report", DocumentType: "report",
		PositionX: 100, PositionY: 200, PageNumber: 1,
		Sequence: 1, IsEnabled: true,
	})
	if err != nil {
		t.Fatalf("UpsertPosition: %v", err)
	}
	if pos.ID == "" {
		t.Error("ID empty")
	}
	if pos.EntityType != "quality_report" {
		t.Errorf("EntityType = %q", pos.EntityType)
	}
	if pos.PositionX != 100 {
		t.Errorf("PositionX = %d", pos.PositionX)
	}
}

func TestUpsertPosition_Update(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	// First call - create
	first, err := svc.UpsertPosition(ctx, PositionInput{
		EntityType: "shipment", DocumentType: "cert",
		PositionX: 10, PositionY: 20, Sequence: 1, IsEnabled: true,
	})
	if err != nil {
		t.Fatalf("first UpsertPosition: %v", err)
	}
	// Second call with same entity_type+document_type+sequence - update
	second, err := svc.UpsertPosition(ctx, PositionInput{
		EntityType: "shipment", DocumentType: "cert",
		PositionX: 999, PositionY: 888, Sequence: 1, IsEnabled: false,
	})
	if err != nil {
		t.Fatalf("second UpsertPosition: %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("ID changed: first=%q, second=%q", first.ID, second.ID)
	}
	if second.PositionX != 999 {
		t.Errorf("PositionX = %d, want 999", second.PositionX)
	}
	if second.IsEnabled {
		t.Error("IsEnabled = true, want false")
	}
}

func TestDeletePosition_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	pos, _ := svc.UpsertPosition(ctx, PositionInput{
		EntityType: "x", DocumentType: "y", Sequence: 1, IsEnabled: true,
	})
	if err := svc.DeletePosition(ctx, pos.ID); err != nil {
		t.Fatalf("DeletePosition: %v", err)
	}
	positions, _ := svc.ListPositions(ctx, "x")
	if len(positions) != 0 {
		t.Errorf("len = %d, want 0", len(positions))
	}
}

func TestDeletePosition_NotFound(t *testing.T) {
	svc := newTestService(t)
	err := svc.DeletePosition(context.Background(), model.NewUUID())
	if err != ErrNotFound {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
