package tickets

import "slices"

var Next = map[string][]string{"new": {"in_progress", "rejected"}, "in_progress": {"waiting", "resolved"}, "waiting": {"in_progress"}, "resolved": {"closed", "in_progress"}}

func CanMove(from, to string) bool { return slices.Contains(Next[from], to) }
func Editable(role, status string, own, assigned bool) bool {
	return role != "employee" || own && status == "new" && !assigned
}
func Removable(role, status string, own, assigned bool) bool {
	return role == "admin" || own && status == "new" && !assigned
}
