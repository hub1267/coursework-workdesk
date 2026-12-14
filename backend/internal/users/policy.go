package users

func LastAdmin(role, status, newRole, newStatus string, count int64) bool {
	return role == "admin" && status == "active" && (newRole != "admin" || newStatus != "active") && count <= 1
}
func Allowed(role, required string) bool {
	return role == "admin" || role == "technician" && required != "admin" || role == "employee" && required == ""
}
