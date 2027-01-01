// Shared builder for onAddItem popup notice payloads so Flash and H5 render numeric counts reliably.
package item

import "strings"

const (
	TableEquiptInstance = 18
	TableEquiptTemplate = 19
	TableItemInstance   = 28
	TableItemTemplate   = 29
	ItemKindMaterial    = 6
)

func BuildAddItemNotice(templateID, quantityOrQuality, count, color, tableType int, name string, kind int) map[string]interface{} {
	if count <= 0 {
		count = 1
	}
	displayName := name
	isEquipTable := tableType == TableEquiptInstance || tableType == TableEquiptTemplate
	isPlainMaterial := kind == ItemKindMaterial && color < 0
	if displayName != "" && !isEquipTable && !isPlainMaterial && !strings.HasSuffix(displayName, " x") {
		displayName += " x"
	}
	return map[string]interface{}{
		"i":  templateID,
		"q":  quantityOrQuality,
		"s":  count,
		"c":  color,
		"t":  tableType,
		"n":  displayName,
		"tt": kind,
	}
}
