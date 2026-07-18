import os
import shutil

sync_root = r'd:\dev\manufacturing-base-trae\sync-work\manufacturing-base\frontend-vue\src'
target_root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

# 我修改过的文件列表（需要恢复）
files_to_restore = [
    # components - 我修改或重写的
    'components/PagePaginator.vue',
    'components/TableActions.vue',
    'components/WorkContextBar.vue',
    'components/ProcessFlowTracker.vue',
    'components/EntityLinkagePanel.vue',
    'components/ContractRelatedPanel.vue',
    'components/LayoutDesigner.vue',
    'components/HtmlCodeEditor.vue',
    'components/PresetTemplateGallery.vue',
    'components/TemplateEditorBridge.vue',
    'components/ReportTemplateSelector.vue',
    'components/WorkflowActions.vue',
    
    # views - 我修改的
    'views/project/ProjectListView.vue',
    'views/project/ProjectDetailView.vue',
    'views/project/BatchDetailView.vue',
    'views/purchase/PurchaseOrderListView.vue',
    'views/purchase/PurchaseOrderDetailView.vue',
    'views/purchase/SupplierListView.vue',
    'views/purchase/MaterialListView.vue',
    'views/production/ProductionOrderListView.vue',
    'views/production/ProductListView.vue',
    'views/production/ProductDetailView.vue',
    'views/quality/QualityTemplateListView.vue',
    'views/logistics/SalesOrderListView.vue',
    'views/logistics/ShipmentListView.vue',
    'views/logistics/CustomerListView.vue',
    'views/finance/InvoiceListView.vue',
    'views/finance/PaymentListView.vue',
    'views/finance/ProjectSettlementListView.vue',
    'views/finance/GoodsSettlementListView.vue',
    'views/finance/PurchaseInvoiceListView.vue',
    'views/finance/CashReceiptList.vue',
    'views/finance/InvoiceTemplateListView.vue',
    'views/finance/CustomsPaymentListView.vue',
    'views/field/FieldRecordListView.vue',
    'views/settings/UserListView.vue',
    'views/settings/SignatureManageView.vue',
    'views/templates/CustomTemplateListView.vue',
    'views/contracts/ContractHubView.vue',
    'views/contracts/ContractArchiveView.vue',
    'views/contracts/ContractEditorView.vue',
    'views/contracts/ContractScanView.vue',
]

restored_count = 0
for rel_path in files_to_restore:
    src_path = os.path.join(sync_root, rel_path)
    dst_path = os.path.join(target_root, rel_path)
    
    if not os.path.exists(src_path):
        print(f'SKIP (no backup): {rel_path}')
        continue
    
    # 复制文件
    shutil.copy2(src_path, dst_path)
    print(f'RESTORED: {rel_path}')
    restored_count += 1

print(f'\nTotal files restored: {restored_count}')