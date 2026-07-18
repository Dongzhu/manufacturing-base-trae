# -*- coding: utf-8 -*-
"""Copy UTF-8 Vue sources from scripts/data into src (avoids editor mojibake on direct .vue edits)."""
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent / "src"
DATA = Path(__file__).resolve().parent / "data"

MAP = {
    "views/project/BatchDetailView.vue": "BatchDetailView.vue",
    "views/project/ProjectDetailView.vue": "ProjectDetailView.vue",
    "views/project/ProjectListView.vue": "ProjectListView.vue",
    "views/warehouse/OutboundView.vue": "OutboundView.vue",
    "views/warehouse/OutboundDetailView.vue": "OutboundDetailView.vue",
    "views/templates/CustomTemplateListView.vue": "CustomTemplateListView.vue",
    "views/quality/QualityTemplateListView.vue": "QualityTemplateListView.vue",
    "views/quality/InspectionListView.vue": "InspectionListView.vue",
    "views/production/ProductionOrderListView.vue": "ProductionOrderListView.vue",
    "views/logistics/ShipmentListView.vue": "ShipmentListView.vue",
    "views/logistics/SalesOrderListView.vue": "SalesOrderListView.vue",
    "views/logistics/SalesOrderDetailView.vue": "SalesOrderDetailView.vue",
    "views/purchase/SupplierListView.vue": "SupplierListView.vue",
    "views/purchase/PurchaseOrderListView.vue": "PurchaseOrderListView.vue",
    "views/finance/InvoiceListView.vue": "InvoiceListView.vue",
    "views/finance/PaymentListView.vue": "PaymentListView.vue",
}

def main() -> None:
    for rel, fname in MAP.items():
        src = DATA / fname
        if not src.is_file():
            raise SystemExit(f"missing data file: {src}")
        dst = ROOT / rel
        dst.parent.mkdir(parents=True, exist_ok=True)
        dst.write_text(src.read_text(encoding="utf-8"), encoding="utf-8", newline="\n")
        print(f"synced: {rel}")

if __name__ == "__main__":
    main()
