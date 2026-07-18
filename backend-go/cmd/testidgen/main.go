package main

import (
	"fmt"

	"github.com/manufacturing-base/backend-go/internal/pkg/idgen"
)

func main() {
	fmt.Println("新生成的ID格式:")
	fmt.Printf("项目ID: %s (长度: %d)\n", idgen.ProjectID(), len(idgen.ProjectID()))
	fmt.Printf("批次ID: %s (长度: %d)\n", idgen.BatchID(), len(idgen.BatchID()))
	fmt.Printf("现场文档ID: %s (长度: %d)\n", idgen.FieldDocID(), len(idgen.FieldDocID()))
	fmt.Printf("生产订单ID: %s (长度: %d)\n", idgen.ProductionOrderID(), len(idgen.ProductionOrderID()))
	fmt.Printf("出库订单ID: %s (长度: %d)\n", idgen.OutboundOrderID(), len(idgen.OutboundOrderID()))
	fmt.Printf("物料ID: %s (长度: %d)\n", idgen.MaterialID(), len(idgen.MaterialID()))
	fmt.Printf("设备ID: %s (长度: %d)\n", idgen.EquipmentID(), len(idgen.EquipmentID()))
	fmt.Printf("用户ID: %s (长度: %d)\n", idgen.UserID(), len(idgen.UserID()))
}