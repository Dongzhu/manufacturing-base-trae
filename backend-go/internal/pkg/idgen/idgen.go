package idgen

import (
	"crypto/rand"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func generateShortID(prefix string) string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		now := time.Now().UnixNano()
		b[0] = byte(now)
		b[1] = byte(now >> 8)
		b[2] = byte(now >> 16)
		b[3] = byte(now >> 24)
		b[4] = byte(now >> 32)
		b[5] = byte(now >> 40)
	}
	full := fmt.Sprintf("%s%s%x", prefix, time.Now().Format("060102"), b)
	if len(full) > 20 {
		return full[:20]
	}
	return full
}

func ShortUUID() string {
	return uuid.New().String()
}

func GenerateByModule(module string) string {
	switch module {
	case "project":
		return ProjectID()
	case "batch", "goods_batch":
		return BatchID()
	case "field_document", "field_doc":
		return FieldDocID()
	case "production_order":
		return ProductionOrderID()
	case "outbound_order":
		return OutboundOrderID()
	case "material":
		return MaterialID()
	case "product":
		return ProductID()
	case "supplier":
		return SupplierID()
	case "customer":
		return CustomerID()
	case "warehouse":
		return WarehouseID()
	case "purchase_order":
		return PurchaseOrderID()
	case "sales_order":
		return SalesOrderID()
	case "quality_inspection", "quality":
		return QualityInspectionID()
	case "contract":
		return ContractID()
	case "invoice":
		return InvoiceID()
	case "shipment":
		return ShipmentID()
	case "cash_receipt":
		return CashReceiptID()
	case "customs_payment":
		return CustomsPaymentID()
case "delivery_receipt":
			return DeliveryReceiptID()
		case "process":
			return ProcessID()
		case "process_step":
			return ProcessStepID()
		case "equipment_maintenance_log":
			return EquipmentMaintenanceLogID()
		case "oauth_provider":
			return OAuthProviderID()
		case "oauth_binding":
			return OAuthBindingID()
		case "sso_config":
			return SSOConfigID()
	case "equipment":
		return EquipmentID()
	case "user":
		return UserID()
	case "batch_lineage_event", "lineage_event":
		return LineageEventID()
	case "project_relation", "relation":
		return RelationID()
	default:
		return ShortUUID()
	}
}

func ProjectID() string {
	return generateShortID("PRJ")
}

func BatchID() string {
	return generateShortID("BAT")
}

func FieldDocID() string {
	return generateShortID("FD")
}

func ProductionOrderID() string {
	return generateShortID("PO")
}

func OutboundOrderID() string {
	return generateShortID("OO")
}

func MaterialID() string {
	return generateShortID("MAT")
}

func ProductID() string {
	return generateShortID("PRD")
}

func SupplierID() string {
	return generateShortID("SUP")
}

func CustomerID() string {
	return generateShortID("CUS")
}

func WarehouseID() string {
	return generateShortID("WH")
}

func PurchaseOrderID() string {
	return generateShortID("PUO")
}

func SalesOrderID() string {
	return generateShortID("SO")
}

func QualityInspectionID() string {
	return generateShortID("QI")
}

func ContractID() string {
	return generateShortID("CT")
}

func InvoiceID() string {
	return generateShortID("INV")
}

func EquipmentID() string {
	return generateShortID("EQ")
}

func UserID() string {
	return generateShortID("USR")
}

func LineageEventID() string {
	return generateShortID("LE")
}

func RelationID() string {
	return generateShortID("REL")
}

func ShipmentID() string {
	return generateShortID("SH")
}

func CashReceiptID() string {
	return generateShortID("CR")
}

func CustomsPaymentID() string {
	return generateShortID("CP")
}

func DeliveryReceiptID() string {
	return generateShortID("DR")
}

func ProcessID() string {
	return generateShortID("PRC")
}

func ProcessStepID() string {
	return generateShortID("PS")
}

func EquipmentMaintenanceLogID() string {
	return generateShortID("EML")
}

func OAuthProviderID() string {
	return generateShortID("OAP")
}

func OAuthBindingID() string {
	return generateShortID("OAB")
}

func SSOConfigID() string {
	return generateShortID("SSO")
}
