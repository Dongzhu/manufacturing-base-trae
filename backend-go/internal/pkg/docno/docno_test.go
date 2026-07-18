package docno

import (
	"testing"
)

func TestSequentialFormat(t *testing.T) {
	prefix := "PO"
	date := "20260116"
	no := prefix + date + "0001"
	if len(no) != len(prefix)+len(date)+4 {
		t.Fatalf("unexpected length %d for %s", len(no), no)
	}
}

func TestIsCanonical(t *testing.T) {
	cases := []struct {
		prefix string
		no     string
		want   bool
	}{
		{"PO", "PO202606170001", true},
		{"PO", "PO-CHAIN-001", false},
		{"PO", "PO202601200003", true},
		{"DR", "DR202606170001", true},
		{"MO", "MO1730000000000", false},
		{"SH", "SH202606170001", true},
	}
	for _, c := range cases {
		if got := IsCanonical(c.prefix, c.no); got != c.want {
			t.Errorf("IsCanonical(%q, %q) = %v, want %v", c.prefix, c.no, got, c.want)
		}
	}
}

func TestFieldModulePrefix(t *testing.T) {
	if FieldModulePrefix("delivery_receipt") != "DR" {
		t.Fatal("delivery_receipt prefix")
	}
	if FieldModulePrefix("unknown") != "FD" {
		t.Fatal("unknown prefix")
	}
}

func TestContractPrefixInMigrate(t *testing.T) {
	if contractPrefix("purchase") != "PC" {
		t.Fatal("purchase contract")
	}
	if contractPrefix("") != "CT" {
		t.Fatal("default contract")
	}
}
