package assets

import "slices"

func Valid(kind, status string, assigned bool) bool {
	return slices.Contains([]string{"laptop", "desktop", "monitor", "printer", "network", "other"}, kind) && slices.Contains([]string{"in_stock", "assigned", "maintenance", "retired"}, status) && (status == "assigned") == assigned
}
