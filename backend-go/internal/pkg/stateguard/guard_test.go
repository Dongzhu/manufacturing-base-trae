package stateguard

import (
	"context"
	"testing"

	"github.com/manufacturing-base/backend-go/internal/domain/purchase"
	"github.com/manufacturing-base/backend-go/internal/domain/production"
)

func TestCanTransitionFallback(t *testing.T) {
	g := New(nil)
	if !g.CanTransition(context.Background(), "purchase_order", "draft", "submitted", purchase.CanTransition) {
		t.Fatal("expected draft->submitted allowed via fallback")
	}
	if g.CanTransition(context.Background(), "purchase_order", "draft", "approved", purchase.CanTransition) {
		t.Fatal("expected draft->approved denied")
	}
}

func TestNew(t *testing.T) {
	g := New(nil)
	if g == nil {
		t.Fatal("New should return non-nil Guard")
	}
}

func TestCanTransition_NilFallback(t *testing.T) {
	g := New(nil)
	
	result := g.CanTransition(context.Background(), "purchase_order", "draft", "submitted", nil)
	if result {
		t.Error("CanTransition with nil fallback should return false")
	}
}

func TestCanTransition_ProductionFallback(t *testing.T) {
	g := New(nil)
	
	if !g.CanTransition(context.Background(), "production_order", "planned", "released", production.CanTransition) {
		t.Error("expected planned->released allowed via production fallback")
	}
	
	if g.CanTransition(context.Background(), "production_order", "planned", "in_progress", production.CanTransition) {
		t.Error("expected planned->in_progress denied via production fallback")
	}
}

func TestGuard_ZeroValue(t *testing.T) {
	g := &Guard{}
	if g == nil {
		t.Fatal("zero Guard should not be nil")
	}
}

func TestGuard_WithNilConfig(t *testing.T) {
	g := New(nil)
	if g.cfg != nil {
		t.Error("New(nil) should have nil config")
	}
}
