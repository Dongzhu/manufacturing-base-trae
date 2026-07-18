#!/usr/bin/env python3
"""Assemble demo store.ts from recovered fragments."""
from pathlib import Path
import shutil

ROOT = Path(__file__).resolve().parents[1]
DEMO = ROOT / "frontend-vue" / "src" / "api" / "demo"
RECOV = ROOT / "_transcript_recovery" / "src" / "api" / "demo"
EXT = ROOT / "_transcript_recovery" / "extracted"

for name in ["chain-sync.ts", "field-handlers.ts", "projects-store.ts", "store-types.ts", "preview.ts"]:
    shutil.copy2(RECOV / name, DEMO / name)

shutil.copy2(EXT / "mode.ts", DEMO / "mode.ts")
shutil.copy2(EXT / "adapter.ts", DEMO / "adapter.ts")

field_seed = (RECOV / "field-seed.ts").read_text(encoding="utf-8")
field_seed = field_seed.replace(
    "import { DEMO_BATCH_IDS, DEMO_CORR1A, DEMO_CORR20, DEMO_PROJECT_IDS } from './seed-data'",
    "import { DEMO_BATCH_IDS, DEMO_CORR1A, DEMO_CORR20, DEMO_CORR_E2E, DEMO_PROJECT_IDS, DEMO_PRODUCTS } from './seed-data'",
)
field_seed = field_seed.replace(
    "export const DEMO_DELIVERY_RECEIPTS: DemoDeliveryReceipt[] = []",
    """export const DEMO_DELIVERY_RECEIPTS: DemoDeliveryReceipt[] = [
  {
    id: 'dr-e2e-001',
    doc_no: 'DR202601',
    correlation_id: DEMO_CORR_E2E,
    status: 'draft',
    received_qty: 0,
    remark: 'E2E 签收演示',
    created_at: '2026-01-20T08:00:00Z',
  },
]""",
)
field_seed = field_seed.replace(
    "export const DEMO_ACCEPTANCES: DemoAcceptance[] = []",
    """export const DEMO_ACCEPTANCES: DemoAcceptance[] = [
  {
    id: 'acc-e2e-001',
    doc_no: 'ACC202601',
    correlation_id: DEMO_CORR_E2E,
    status: 'draft',
    remark: 'E2E 验收演示',
    signoff_by: '演示',
    acceptance_score: 90,
    created_at: '2026-01-20T08:00:00Z',
  },
]""",
)
(DEMO / "field-seed.ts").write_text(field_seed, encoding="utf-8")

preamble = (EXT / "store-preamble.ts")
if not preamble.exists():
    preamble.write_text("", encoding="utf-8")

# Read preamble from this script's embedded content file
preamble_path = Path(__file__).with_name("store-preamble.ts")
preamble = preamble_path.read_text(encoding="utf-8")

handlers = (EXT / "store.ts").read_text(encoding="utf-8")
handlers = handlers.replace("insp.result = 'pass'", "insp.result = 'passed'")
handlers = handlers.replace("(s as { id: string }).id", "s.id")

store_content = preamble + "\n" + handlers
(DEMO / "store.ts").write_text(store_content, encoding="utf-8")

(DEMO / "seed.ts").write_text(
    """export { DEMO_USER, DEMO_PROJECTS, DEMO_BATCHES } from './seed-data'
export {
  handleDemoGet,
  handleDemoPost,
  handleDemoPut,
  handleDemoDelete,
  buildDashboardSummary,
  buildTraceGraph,
  buildDemoExportCSV,
} from './store'
""",
    encoding="utf-8",
)

print("store.ts lines", store_content.count("\n") + 1, "bytes", len(store_content))
