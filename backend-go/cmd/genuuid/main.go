// Generate clean test data SQL with proper UUIDs
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
)

func makeUUID(seed string) string {
	h := sha256.Sum256([]byte(seed))
	s := fmt.Sprintf("%x", h)
	return fmt.Sprintf("%s-%s-%s-%s-%s", s[0:8], s[8:12], s[12:16], s[16:20], s[20:32])
}

func main() {
	// Mapping for all 10 projects
	type ProjectIDs struct {
		ProjID, Batch, Corr string
	}

	projects := make([]ProjectIDs, 10)
	for i := 0; i < 10; i++ {
		n := i + 1
		projects[i] = ProjectIDs{
			ProjID: makeUUID(fmt.Sprintf("PROJ-2024-%03d", n)),
			Batch:  makeUUID(fmt.Sprintf("BATCH-2024-%03d", n)),
			Corr:   makeUUID(fmt.Sprintf("CORR-2024-%03d", n)),
		}
	}

	// Other IDs
	contractIDs := make([]string, 10)
	salesOrderIDs := make([]string, 10)
	prodOrderIDs := make([]string, 10)
	purchOrderIDs := make([]string, 10)
	inspectionIDs := make([]string, 15)
	outboundIDs := make([]string, 5)
	shipmentIDs := make([]string, 5)
	invoiceIDs := make([]string, 4)
	paymentIDs := make([]string, 2)
	dcIDs := make([]string, 4)
	purchaseItemIDs := make([]string, 17)
	salesItemIDs := make([]string, 10)
	traceEventIDs := make([]string, 20)
	approvalIDs := make([]string, 24)
	workReportIDs := make([]string, 15)
	invTxIDs := make([]string, 10)
	bleIDs := make([]string, 4)

	for i := 0; i < 10; i++ {
		n := i + 1
		contractIDs[i] = makeUUID(fmt.Sprintf("CON-2024-%03d", n))
		salesOrderIDs[i] = makeUUID(fmt.Sprintf("SO-2024-%03d", n))
		prodOrderIDs[i] = makeUUID(fmt.Sprintf("PO-2024-%03d", n))
		purchOrderIDs[i] = makeUUID(fmt.Sprintf("SUP-2024-%03d", n))
	}
	for i := 0; i < 15; i++ {
		n := i + 1
		inspectionIDs[i] = makeUUID(fmt.Sprintf("QI-2024-%03d", n))
	}
	for i := 0; i < 5; i++ {
		n := i + 1
		outboundIDs[i] = makeUUID(fmt.Sprintf("OO-2024-%03d", n))
		shipmentIDs[i] = makeUUID(fmt.Sprintf("SHIP-2024-%03d", n))
	}
	for i := 0; i < 4; i++ {
		n := i + 1
		invoiceIDs[i] = makeUUID(fmt.Sprintf("INV-2024-%03d", n))
		dcIDs[i] = makeUUID(fmt.Sprintf("DC-2024-%03d", n))
	}
	for i := 0; i < 2; i++ {
		n := i + 1
		paymentIDs[i] = makeUUID(fmt.Sprintf("PAY-2024-%03d", n))
	}
	for i := 0; i < 17; i++ {
		n := i + 1
		purchaseItemIDs[i] = makeUUID(fmt.Sprintf("POI-2024-%03d", n))
	}
	for i := 0; i < 10; i++ {
		n := i + 1
		salesItemIDs[i] = makeUUID(fmt.Sprintf("SOI-2024-%03d", n))
	}
	for i := 0; i < 20; i++ {
		n := i + 1
		traceEventIDs[i] = makeUUID(fmt.Sprintf("TE-2024-%03d", n))
	}
	for i := 0; i < 24; i++ {
		n := i + 1
		approvalIDs[i] = makeUUID(fmt.Sprintf("APR-2024-%03d", n))
	}
	for i := 0; i < 15; i++ {
		n := i + 1
		workReportIDs[i] = makeUUID(fmt.Sprintf("WR-2024-%03d-%d", n, i%3+1))
	}
	for i := 0; i < 10; i++ {
		n := i + 1
		invTxIDs[i] = makeUUID(fmt.Sprintf("IT-2024-%03d-%d", n, i%2+1))
	}
	for i := 0; i < 4; i++ {
		n := i + 1
		bleIDs[i] = makeUUID(fmt.Sprintf("BLE-2024-%03d", n))
	}

	// Write to a Go file as a map for use in the SQL generator
	var sb strings.Builder
	sb.WriteString("// Auto-generated UUID mappings for test data\n")
	sb.WriteString("package main\n\n")
	sb.WriteString("var uuidMap = map[string]string{\n")
	for i, p := range projects {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"PROJ-2024-%03d\": \"%s\",\n", n, p.ProjID)
		fmt.Fprintf(&sb, "\t\"BATCH-2024-%03d\": \"%s\",\n", n, p.Batch)
		fmt.Fprintf(&sb, "\t\"CORR-2024-%03d\": \"%s\",\n", n, p.Corr)
	}
	for i := 0; i < 10; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"CON-2024-%03d\": \"%s\",\n", n, contractIDs[i])
		fmt.Fprintf(&sb, "\t\"SO-2024-%03d\": \"%s\",\n", n, salesOrderIDs[i])
		fmt.Fprintf(&sb, "\t\"PRD-2024-%03d\": \"%s\", // production order readable number\n", n, fmt.Sprintf("PRD-2024-%03d", n))
		fmt.Fprintf(&sb, "\t\"PO-2024-%03d\": \"%s\", // production order id (was string)\n", n, prodOrderIDs[i])
		fmt.Fprintf(&sb, "\t\"SUP-2024-%03d\": \"%s\", // purchase order id (was string)\n", n, purchOrderIDs[i])
	}
	for i := 0; i < 15; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"QI-2024-%03d\": \"%s\",\n", n, inspectionIDs[i])
	}
	for i := 0; i < 5; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"OO-2024-%03d\": \"%s\",\n", n, outboundIDs[i])
		fmt.Fprintf(&sb, "\t\"SHIP-2024-%03d\": \"%s\",\n", n, shipmentIDs[i])
		fmt.Fprintf(&sb, "\t\"OUT-2024-%03d\": \"%s\", // outbound doc_no (readable)\n", n, fmt.Sprintf("OUT-2024-%03d", n))
	}
	for i := 0; i < 4; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"INV-2024-%03d\": \"%s\",\n", n, invoiceIDs[i])
		fmt.Fprintf(&sb, "\t\"DC-2024-%03d\": \"%s\",\n", n, dcIDs[i])
	}
	for i := 0; i < 2; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"PAY-2024-%03d\": \"%s\",\n", n, paymentIDs[i])
	}
	for i := 0; i < 17; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"POI-2024-%03d\": \"%s\",\n", n, purchaseItemIDs[i])
	}
	for i := 0; i < 10; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"SOI-2024-%03d\": \"%s\",\n", n, salesItemIDs[i])
	}
	for i := 0; i < 20; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"TE-2024-%03d\": \"%s\",\n", n, traceEventIDs[i])
	}
	for i := 0; i < 24; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"APR-2024-%03d\": \"%s\",\n", n, approvalIDs[i])
	}
	for i := 0; i < 15; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"WR-2024-%03d-%d\": \"%s\",\n", n, i%3+1, workReportIDs[i])
	}
	for i := 0; i < 10; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"IT-2024-%03d-%d\": \"%s\",\n", n, i%2+1, invTxIDs[i])
	}
	for i := 0; i < 4; i++ {
		n := i + 1
		fmt.Fprintf(&sb, "\t\"BLE-2024-%03d\": \"%s\",\n", n, bleIDs[i])
	}
	sb.WriteString("}\n")

	os.WriteFile("uuid_map.go", []byte(sb.String()), 0644)
	fmt.Println("UUID map written to uuid_map.go")
}
