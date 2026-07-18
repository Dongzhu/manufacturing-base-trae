// Package pwrids 电力电网 PWR 测试数据的确定性短 ID（与 cmd/generatepwr 一致）。
package pwrids

import "fmt"

const Date = "260619"

func Proj(n int) string { return fmt.Sprintf("PRJ%s%04x", Date, n) }

func Bat(n int) string { return fmt.Sprintf("BAT%s%04x", Date, n) }

func BatSplitA() string { return "BAT" + Date + "1a01" }

func BatSplitB() string { return "BAT" + Date + "1b01" }

func BatMerge() string { return "BAT" + Date + "e001" }

func ChildProj() string { return Proj(111) }

func Corr(n int) string { return fmt.Sprintf("c1000001-0000-0000-0000-%012d", n) }

func Lineage(n int) string { return fmt.Sprintf("BLN%s%04x", Date, n) }
