#!/usr/bin/env python3
"""Cross-platform API E2E smoke / full chain (mirrors e2e-chain.ps1)."""
from __future__ import annotations

import argparse
import json
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

CHAIN_CORR = "c1000001-0000-0000-0000-000000000011"
CHAIN_BATCH = "b0000001-0000-0000-0000-000000000002"
CHAIN_PO_ID = "e0000001-0000-0000-0000-000000000001"
CHAIN_MO_ID = "e0000001-0000-0000-0000-000000000002"
PASS_MEASUREMENTS = {"dimension": 10.0, "appearance": "良好"}


class E2EError(Exception):
    pass


def api(
    base: str,
    method: str,
    path: str,
    *,
    token: str | None = None,
    query: dict | None = None,
    body: dict | None = None,
) -> object:
    url = f"{base.rstrip('/')}/{path.lstrip('/')}"
    if query:
        url += "?" + urllib.parse.urlencode({k: str(v) for k, v in query.items()})
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=60) as resp:
            payload = json.loads(resp.read().decode())
    except urllib.error.HTTPError as e:
        detail = e.read().decode(errors="replace")
        raise E2EError(f"{method} {path} HTTP {e.code}: {detail}") from e
    if payload.get("code") != 0:
        raise E2EError(f"{method} {path} failed: {payload.get('message')}")
    return payload.get("data")


def ok(msg: str) -> None:
    print(f"  OK {msg}")


def step(msg: str) -> None:
    print(f"-> {msg}")


def assert_true(cond: bool, msg: str) -> None:
    if not cond:
        raise E2EError(msg)
    ok(msg)


def submit_inspection_pass(base: str, insp_id: str, token: str) -> dict:
    return api(
        base,
        "POST",
        f"quality/inspections/{insp_id}/submit",
        token=token,
        body={"measurements": PASS_MEASUREMENTS, "remark": "E2E auto submit"},
    )


def confirm_field(base: str, module: str, doc_id: str, token: str) -> dict:
    return api(base, "POST", f"field/{module}/{doc_id}/confirm", token=token)


def get_field_draft(base: str, module: str, token: str, statuses: list[str]) -> dict | None:
    data = api(
        base,
        "GET",
        f"field/{module}",
        token=token,
        query={"correlation_id": CHAIN_CORR, "page_size": 20},
    )
    items = data.get("items") or []
    for st in statuses:
        for item in items:
            if item.get("status") == st:
                return item
    return None


def run_smoke_tail(base: str, token: str) -> None:
    step("purchase receive (PO-CHAIN-001)")
    po = api(base, "GET", f"purchase/orders/{CHAIN_PO_ID}", token=token)
    status = po.get("status")
    if status == "approved":
        po = api(base, "POST", f"purchase/orders/{CHAIN_PO_ID}/ship", token=token)
        po = api(base, "POST", f"purchase/orders/{CHAIN_PO_ID}/receive", token=token)
        ok(f"receive status={po.get('status')}")
    elif status == "shipped":
        po = api(base, "POST", f"purchase/orders/{CHAIN_PO_ID}/receive", token=token)
        ok(f"receive status={po.get('status')}")
    else:
        ok(f"skip receive (status={status})")

    step("IQC")
    insps = api(
        base,
        "GET",
        "quality/inspections",
        token=token,
        query={"correlation_id": CHAIN_CORR, "page_size": 10},
    )
    pending = [
        i
        for i in insps.get("items") or []
        if i.get("result") == "pending" and i.get("inspection_type") == "IQC"
    ]
    if pending:
        iq = submit_inspection_pass(base, pending[0]["id"], token)
        ok(f"IQC {iq.get('inspection_no')} result={iq.get('result')}")
    else:
        ok("no pending IQC")

    step("field modules")
    for mod in ("delivery-receipts", "installations", "acceptances", "assets"):
        lst = api(
            base,
            "GET",
            f"field/{mod}",
            token=token,
            query={"page_size": 5, "correlation_id": CHAIN_CORR},
        )
        ok(f"{mod} total={lst.get('total')}")


def run_full_chain(base: str, token: str) -> None:
    step("[1/9] purchase receive")
    po = api(base, "GET", f"purchase/orders/{CHAIN_PO_ID}", token=token)
    status = po.get("status")
    if status == "approved":
        po = api(base, "POST", f"purchase/orders/{CHAIN_PO_ID}/ship", token=token)
        po = api(base, "POST", f"purchase/orders/{CHAIN_PO_ID}/receive", token=token)
    elif status == "shipped":
        po = api(base, "POST", f"purchase/orders/{CHAIN_PO_ID}/receive", token=token)
    assert_true(po.get("status") in ("received", "closed"), f"PO status={po.get('status')}")

    step("[2/9] IQC pass")
    insps = api(
        base,
        "GET",
        "quality/inspections",
        token=token,
        query={"correlation_id": CHAIN_CORR, "page_size": 20},
    )
    pending = [
        i
        for i in insps.get("items") or []
        if i.get("result") == "pending" and i.get("inspection_type") == "IQC"
    ]
    if pending:
        iq = submit_inspection_pass(base, pending[0]["id"], token)
        assert_true(iq.get("result") == "pass", f"IQC result={iq.get('result')}")
    else:
        done = [
            i
            for i in insps.get("items") or []
            if i.get("result") == "pass" and i.get("inspection_type") == "IQC"
        ]
        assert_true(len(done) >= 1, "IQC already passed")

    step("[3/9] production complete")
    mo = api(base, "GET", f"production/orders/{CHAIN_MO_ID}", token=token)
    st = mo.get("status")
    if st == "in_progress":
        mo = api(base, "POST", f"production/orders/{CHAIN_MO_ID}/inspect", token=token)
        mo = api(base, "POST", f"production/orders/{CHAIN_MO_ID}/complete", token=token)
    elif st == "quality_check":
        mo = api(base, "POST", f"production/orders/{CHAIN_MO_ID}/complete", token=token)
    elif st in ("planned", "released"):
        mo = api(base, "POST", f"production/orders/{CHAIN_MO_ID}/start", token=token)
        mo = api(base, "POST", f"production/orders/{CHAIN_MO_ID}/inspect", token=token)
        mo = api(base, "POST", f"production/orders/{CHAIN_MO_ID}/complete", token=token)
    assert_true(mo.get("status") == "completed", f"MO status={mo.get('status')}")

    step("[4/9] FQC pass")
    time.sleep(0.3)
    insps = api(
        base,
        "GET",
        "quality/inspections",
        token=token,
        query={"correlation_id": CHAIN_CORR, "page_size": 20},
    )
    fqc_pending = [
        i
        for i in insps.get("items") or []
        if i.get("result") == "pending" and i.get("inspection_type") == "FQC"
    ]
    if fqc_pending:
        fqc = submit_inspection_pass(base, fqc_pending[0]["id"], token)
        assert_true(fqc.get("result") == "pass", f"FQC result={fqc.get('result')}")
    else:
        fqc_done = [
            i
            for i in insps.get("items") or []
            if i.get("result") == "pass" and i.get("inspection_type") == "FQC"
        ]
        assert_true(len(fqc_done) >= 1, "no pending or passed FQC")

    step("[5/9] outbound confirm")
    time.sleep(0.3)
    outbound = api(
        base,
        "GET",
        "warehouse/outbound",
        token=token,
        query={"correlation_id": CHAIN_CORR, "batch_id": CHAIN_BATCH},
    )
    assert_true((outbound.get("total") or 0) >= 1, f"outbound count={outbound.get('total')}")
    drafts = [i for i in outbound.get("items") or [] if i.get("status") == "draft"]
    ob = drafts[0] if drafts else None
    if not ob:
        confirmed = [
            i
            for i in outbound.get("items") or []
            if i.get("status") in ("confirmed", "shipped", "picked")
        ]
        assert_true(len(confirmed) >= 1, "outbound exists")
        ok(f"outbound already status={confirmed[0].get('status')}")
    elif ob.get("status") == "draft":
        ob = api(base, "POST", f"warehouse/outbound/{ob['id']}/confirm", token=token)
        assert_true(ob.get("status") == "confirmed", f"outbound status={ob.get('status')}")

    step("[6/9] shipment deliver")
    time.sleep(0.3)
    ships = api(
        base,
        "GET",
        "logistics/shipments",
        token=token,
        query={"correlation_id": CHAIN_CORR},
    )
    assert_true((ships.get("total") or 0) >= 1, f"shipments={ships.get('total')}")
    sh = (ships.get("items") or [None])[0]
    assert_true(sh is not None, "shipment exists")
    if sh.get("status") == "created":
        sh = api(base, "POST", f"logistics/shipments/{sh['id']}/shipped", token=token)
        sh = api(base, "POST", f"logistics/shipments/{sh['id']}/in_transit", token=token)
    if sh.get("status") in ("shipped", "in_transit", "created"):
        sh = api(base, "POST", f"logistics/shipments/{sh['id']}/delivered", token=token)
    assert_true(sh.get("status") == "delivered", f"shipment status={sh.get('status')}")

    step("[7/9] delivery receipt confirm")
    time.sleep(0.3)
    dr = get_field_draft(base, "delivery-receipts", token, ["pending", "draft"])
    if dr:
        if dr.get("received_qty") == 0:
            dr = api(
                base,
                "PUT",
                f"field/delivery-receipts/{dr['id']}",
                token=token,
                body={"received_qty": 20, "signer_name": "E2E signer"},
            )
        dr = confirm_field(base, "delivery-receipts", dr["id"], token)
        assert_true(dr.get("status") in ("confirmed", "received"), f"DR status={dr.get('status')}")
    else:
        ok("delivery receipt already confirmed")

    step("[8/9] installation + acceptance")
    ins = get_field_draft(base, "installations", token, ["planned", "in_progress", "draft"])
    if ins:
        ins = confirm_field(base, "installations", ins["id"], token)
        assert_true(ins.get("status") in ("completed", "confirmed"), f"INS status={ins.get('status')}")
    else:
        ok("no pending installation")

    acc = get_field_draft(base, "acceptances", token, ["draft", "pending", "planned"])
    if acc and acc.get("status") in ("draft", "pending", "planned"):
        acc = confirm_field(base, "acceptances", acc["id"], token)
    assert_true(acc is not None, "acceptance record found")
    assert_true(
        acc.get("status") in ("passed", "accepted", "completed"),
        f"acceptance status={acc.get('status')}",
    )

    step("[9/9] assets")
    time.sleep(0.3)
    assets = api(
        base,
        "GET",
        "field/assets",
        token=token,
        query={"correlation_id": CHAIN_CORR},
    )
    assert_true((assets.get("total") or 0) >= 1, f"assets={assets.get('total')}")

    batch = api(base, "GET", f"projects/batches/{CHAIN_BATCH}", token=token)
    ok(f"batch stage={batch.get('current_stage')} lifecycle={batch.get('lifecycle')}")


def main() -> int:
    parser = argparse.ArgumentParser(description="Manufacturing API E2E")
    parser.add_argument("--base-url", default="http://localhost:8088/api/v1")
    parser.add_argument("--username", default="admin")
    parser.add_argument("--password", default="admin123")
    parser.add_argument("--full", action="store_true")
    args = parser.parse_args()

    mode = "Full" if args.full else "Smoke"
    print(f"\nE2E {mode} — {args.base_url}\n")

    step("health")
    health = api(args.base_url, "GET", "health")
    assert_true(health.get("status") == "ok", f"health.status={health.get('status')}")

    step("login")
    login = api(
        args.base_url,
        "POST",
        "auth/login",
        body={"username": args.username, "password": args.password},
    )
    token = login["access_token"]
    ok(f"user={login.get('user', {}).get('display_name')}")

    step("projects / batches")
    projects = api(args.base_url, "GET", "projects", token=token, query={"page": 1, "page_size": 5})
    assert_true((projects.get("total") or 0) >= 1, f"projects={projects.get('total')}")
    batches = api(args.base_url, "GET", "projects/batches", token=token, query={"page": 1, "page_size": 10})
    ok(f"batches={batches.get('total')}")

    step("dashboard scope")
    dash = api(
        args.base_url,
        "GET",
        "dashboard/summary",
        token=token,
        query={
            "project_id": "a0000001-0000-0000-0000-000000000001",
            "batch_id": CHAIN_BATCH,
        },
    )
    ok(
        f"purchase={dash.get('purchase_orders')} production={dash.get('production_orders')} "
        f"pending_iqc={dash.get('pending_inspections')}"
    )

    step("traceability")
    graph = api(
        args.base_url,
        "GET",
        "traceability/graph",
        token=token,
        query={"correlation_id": CHAIN_CORR},
    )
    links = api(
        args.base_url,
        "GET",
        "traceability/links",
        token=token,
        query={"correlation_id": CHAIN_CORR},
    )
    nodes = graph.get("nodes") or []
    assert_true(len(nodes) >= 1, f"graph_nodes={len(nodes)}")
    ok(f"links={len(links.get('links') or [])}")

    if args.full:
        run_full_chain(args.base_url, token)
        print("\nE2E full chain passed\n")
    else:
        run_smoke_tail(args.base_url, token)
        print("\nE2E smoke passed (use --full for full chain)\n")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except E2EError as e:
        print(f"  FAIL {e}", file=sys.stderr)
        raise SystemExit(1) from e
