package server

import (
	"fmt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"regexp"
	"slices"
	"strings"
	"workdesk/internal/assets"
	"workdesk/internal/database"
	"workdesk/internal/tickets"
	"workdesk/internal/users"
)

func str(m M, k string) string { s, _ := m[k].(string); return s }
func allowed(m M, keys string) bool {
	for k := range m {
		if !slices.Contains(strings.Fields(keys), k) {
			return false
		}
	}
	return true
}
func (a *request) event(action string, id ID, changes M) error {
	e := M{"actor_id": a.uid(), "actor_name": str(a.actor, "first_name") + " " + str(a.actor, "last_name"), "action": action, "changes": changes, "created_at": database.Now()}
	if a.name == "tickets" && action != "delete" {
		e["ticket_id"] = id
		if err := a.Add(a.C, "ticket_history", e); err != nil {
			return err
		}
		delete(e, "ticket_id")
	}
	e["entity_type"] = a.name
	e["entity_id"] = id
	e["request_id"] = a.trace
	return a.Add(a.C, "audit_logs", e)
}
func (a *request) scope() M {
	f := M{}
	if !a.id.IsZero() {
		f["_id"] = a.id
	}
	if a.role() == "employee" {
		switch a.name {
		case "tickets":
			f["author_id"] = a.uid()
		case "assets":
			f["assigned_user_id"] = a.uid()
		}
	}
	return f
}
func (a *request) remove(old M) (any, error) {
	refs := map[string][]string{"assets": {"tickets.asset_id"}, "departments": {"users.department_id", "assets.department_id"}}
	if a.name == "tickets" {
		if !tickets.Removable(a.role(), str(old, "status"), old["author_id"] == a.uid(), old["assignee_id"] != nil) {
			return nil, forbidden
		}
		for _, n := range []string{"ticket_comments", "ticket_history"} {
			if e := a.Remove(a.C, n, M{"ticket_id": a.id}); e != nil {
				return nil, e
			}
		}
	} else if a.role() != "admin" {
		return nil, forbidden
	}
	if a.name == "assets" && old["assigned_user_id"] != nil {
		return nil, conflict
	}
	for _, ref := range refs[a.name] {
		n, k, _ := strings.Cut(ref, ".")
		cnt, e := a.Count(a.C, n, M{k: a.id})
		if e != nil {
			return nil, e
		}
		if cnt != 0 {
			return nil, conflict
		}
	}
	if e := a.Remove(a.C, a.name, M{"_id": a.id}); e != nil {
		return nil, e
	}
	return nil, a.event("delete", a.id, M{"number": old["number"], "name": old["name"]})
}

var fields = map[string]string{"users": "first_name last_name position department_id role status", "departments": "name description", "categories": "name description active", "assets": "inventory_number name hostname type manufacturer model serial_number status assigned_user_id department_id location specifications notes", "tickets": "title description priority category_id asset_id assignee_id status"}
var specKey = regexp.MustCompile("^[а-яА-ЯёЁa-zA-Z0-9 _()/-]{1,60}$")

func (a *request) normalize(keys string) (M, error) {
	if !allowed(a.input, keys) {
		return nil, forbidden
	}
	m := M{}
	for k, v := range a.input {
		if k == "active" {
			b, ok := v.(bool)
			if !ok {
				return nil, bad
			}
			m[k] = b
			continue
		}
		if k == "specifications" {
			spec, ok := v.(map[string]any)
			if !ok || len(spec) > 50 {
				return nil, bad
			}
			for key, val := range spec {
				t, ok := val.(string)
				if !ok || len(t) > 500 || !specKey.MatchString(key) {
					return nil, bad
				}
			}
			m[k] = spec
			continue
		}
		if strings.HasSuffix(k, "_id") {
			if v == nil || v == "" {
				m[k] = nil
				continue
			}
			id, e := bson.ObjectIDFromHex(str(a.input, k))
			if e != nil {
				return nil, bad
			}
			m[k] = id
			f := M{"_id": id}
			n := "users"
			switch k {
			case "category_id":
				n = "categories"
				f["active"] = true
			case "department_id":
				n = "departments"
			case "asset_id":
				n = "assets"
				if a.role() == "employee" {
					f["assigned_user_id"] = a.uid()
				}
			case "assignee_id":
				f["role"] = M{"$in": []string{"admin", "technician"}}
				f["status"] = "active"
			case "assigned_user_id":
				f["status"] = "active"
			}
			if _, e = a.One(a.C, n, f); e != nil {
				return nil, bad
			}
			continue
		}
		t, ok := v.(string)
		if !ok {
			return nil, bad
		}
		t = strings.TrimSpace(t)
		limit := 200
		if k == "description" || k == "notes" {
			limit = 8000
		}
		if len([]rune(t)) > limit {
			return nil, bad
		}
		m[k] = t
	}
	return m, nil
}
func (a *request) write() (any, error) {
	old := M{}
	create := a.id.IsZero()
	var e error
	if !create {
		old, e = a.One(a.C, a.name, a.scope())
		if e != nil {
			return nil, e
		}
	}
	if a.Method == "DELETE" {
		if a.name != "categories" {
			return a.remove(old)
		}
		a.input = M{"active": false}
	}
	if a.sub == "comments" {
		body := strings.TrimSpace(str(a.input, "body"))
		if body == "" || len([]rune(body)) > 4000 {
			return nil, bad
		}
		m := M{"_id": bson.NewObjectID(), "ticket_id": a.id, "actor_id": a.uid(), "actor_name": str(a.actor, "first_name") + " " + str(a.actor, "last_name"), "body": body, "created_at": database.Now()}
		if e = a.Add(a.C, "ticket_comments", m); e != nil {
			return nil, e
		}
		if e = a.Change(a.C, "tickets", M{"_id": a.id}, M{"updated_at": database.Now()}); e != nil {
			return nil, e
		}
		return public(m), a.event("comment", a.id, M{})
	}
	keys := fields[a.name]
	if a.name == "tickets" {
		if create || a.role() == "employee" {
			keys = "title description category_id asset_id"
			if create && a.role() != "employee" {
				keys += " priority assignee_id"
			}
		}
		if !create && !tickets.Editable(a.role(), str(old, "status"), old["author_id"] == a.uid(), old["assignee_id"] != nil) {
			return nil, forbidden
		}
	}
	if a.sub != "" {
		k := a.sub
		if k == "assignee" {
			k = "assignee_id"
		}
		if !allowed(a.input, k) {
			return nil, bad
		}
	}
	patch, e := a.normalize(keys)
	if e != nil {
		return nil, e
	}
	now := database.Now()
	m := M{}
	for k, v := range old {
		m[k] = v
	}
	action := "update"
	if create {
		action = "create"
		a.id = bson.NewObjectID()
		m["_id"] = a.id
		m["created_at"] = now
		switch a.name {
		case "categories":
			m["active"] = true
		case "assets":
			m["status"] = "in_stock"
			m["specifications"] = M{}
		case "tickets":
			seq, e := a.Next(a.C, "tickets")
			if e != nil {
				return nil, e
			}
			m["number"] = fmt.Sprintf("WD-%06d", seq)
			m["author_id"] = a.uid()
			m["author_name"] = str(a.actor, "first_name") + " " + str(a.actor, "last_name")
			m["status"] = "new"
			m["priority"] = "medium"
			m["resolved_at"] = nil
			m["closed_at"] = nil
		}
	}
	changes := M{}
	for k, v := range patch {
		m[k] = v
		if !slices.Contains([]string{"description", "notes", "specifications"}, k) {
			changes[k] = M{"from": old[k], "to": v}
		}
	}
	status := str(m, "status")
	switch a.name {
	case "tickets":
		if str(m, "title") == "" || str(m, "description") == "" || m["category_id"] == nil || !slices.Contains([]string{"low", "medium", "high", "critical"}, str(m, "priority")) {
			return nil, bad
		}
		if !create && status != old["status"] {
			if !tickets.CanMove(str(old, "status"), status) {
				return nil, conflict
			}
			action = "status"
			if status == "resolved" {
				patch["resolved_at"] = now
			}
			if status == "in_progress" {
				patch["resolved_at"] = nil
			}
			if status == "closed" {
				patch["closed_at"] = now
			}
		} else if !create && m["assignee_id"] != old["assignee_id"] {
			action = "assign"
		}
	case "assets":
		if str(m, "inventory_number") == "" || str(m, "name") == "" || !assets.Valid(str(m, "type"), status, m["assigned_user_id"] != nil) {
			return nil, fault{422, "Укажите номер, название и тип. Сотрудник нужен только при статусе «Выдано»"}
		}
	case "users":
		role := str(m, "role")
		if str(m, "first_name") == "" || str(m, "last_name") == "" || !users.Allowed(role, "") || status != "active" && status != "blocked" {
			return nil, bad
		}
		count, e := a.Count(a.C, "users", M{"role": "admin", "status": "active"})
		if e != nil {
			return nil, e
		}
		if users.LastAdmin(str(old, "role"), str(old, "status"), role, status, count) {
			return nil, fault{409, "Нужен хотя бы один активный администратор"}
		}
		if role != old["role"] {
			action = "role"
		}
		if old["status"] != status {
			action = status
		}
		if status == "blocked" {
			if e = a.Remove(a.C, "sessions", M{"user_id": a.id}); e != nil {
				return nil, e
			}
		}
	default:
		if str(m, "name") == "" {
			return nil, bad
		}
	}
	patch["updated_at"] = now
	for k, v := range patch {
		m[k] = v
	}
	if create {
		e = a.Add(a.C, a.name, m)
	} else {
		e = a.Change(a.C, a.name, M{"_id": a.id}, patch)
	}
	if e != nil {
		return nil, e
	}
	if e = a.event(action, a.id, changes); e != nil {
		return nil, e
	}
	if a.Method == "DELETE" {
		return nil, nil
	}
	return public(m), nil
}
