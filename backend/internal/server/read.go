package server

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"workdesk/internal/database"
)

func number(s string, def, max int) int {
	i, e := strconv.Atoi(s)
	if e != nil || i < 1 {
		return def
	}
	return min(i, max)
}
func (a *request) read(admin bool) (any, error) {
	f := a.scope()
	n := a.name
	if n == "categories" && !admin {
		f["active"] = true
	}
	if !a.id.IsZero() {
		obj, e := a.One(a.C, n, f)
		if e != nil {
			return nil, e
		}
		if a.sub == "" {
			if n == "tickets" && obj["assignee_id"] != nil {
				tech, err := a.One(a.C, "users", M{"_id": obj["assignee_id"]})
				if err != nil {
					return nil, err
				}
				obj["assignee_name"] = str(tech, "first_name") + " " + str(tech, "last_name")
			}
			return public(obj), nil
		}
		n = "ticket_" + a.sub
		f = M{"ticket_id": a.id}
	}
	q := a.URL.Query()
	for _, k := range strings.Fields("status priority type role action entity_type entity_id actor_id category_id assignee_id asset_id department_id assigned_user_id") {
		v := q.Get(k)
		if v == "" {
			continue
		}
		if _, ok := f[k]; ok {
			continue
		}
		if strings.HasSuffix(k, "_id") {
			id, e := bson.ObjectIDFromHex(v)
			if e != nil {
				return nil, bad
			}
			f[k] = id
		} else {
			f[k] = v
		}
	}
	if n == "tickets" {
		switch q.Get("view") {
		case "mine":
			f["author_id"] = a.uid()
		case "assigned":
			f["assignee_id"] = a.uid()
		case "done":
			f["status"] = M{"$in": []string{"resolved", "closed", "rejected"}}
		}
	}
	if v := q.Get("date"); v != "" {
		d, e := time.Parse("2006-01-02", v)
		if e != nil {
			return nil, bad
		}
		f["created_at"] = M{"$gte": d, "$lt": d.AddDate(0, 0, 1)}
	}
	if term := strings.TrimSpace(q.Get("q")); term != "" {
		if len(term) > 300 {
			return nil, bad
		}
		keys := map[string]string{"users": "first_name last_name email position", "assets": "inventory_number name serial_number hostname manufacturer model", "tickets": "number title description author_name", "audit_logs": "actor_name action entity_type request_id"}[n]
		if keys == "" {
			keys = "name description"
		}
		var or []M
		for _, k := range strings.Fields(keys) {
			or = append(or, M{k: bson.Regex{Pattern: regexp.QuoteMeta(term), Options: "i"}})
		}
		f["$or"] = or
	}
	page, size := number(q.Get("page"), 1, 1000000), number(q.Get("page_size"), 20, 100)
	key := q.Get("sort")
	if !slices.Contains(strings.Fields("created_at updated_at number title priority name inventory_number last_name email status"), key) {
		key = "created_at"
	}
	order := -1
	if q.Get("order") == "asc" {
		order = 1
	}
	count, e := a.Count(a.C, n, f)
	if e != nil {
		return nil, e
	}
	rows, e := a.List(a.C, n, f, key, order, (page-1)*size, size)
	if e != nil {
		return nil, e
	}
	for i, m := range rows {
		rows[i] = public(m)
	}
	return M{"items": rows, "pagination": M{"page": page, "page_size": size, "total_items": count, "total_pages": (int(count) + size - 1) / size}}, nil
}
func (a *request) dashboard() (any, error) {
	a.name = "tickets"
	f := a.scope()
	a.name = "assets"
	assets := a.scope()
	res := M{}
	var e error
	if res["assets"], e = a.Count(a.C, "assets", assets); e != nil {
		return nil, e
	}
	if res["statuses"], e = a.Groups(a.C, f, "status", false); e != nil {
		return nil, e
	}
	if a.role() == "employee" {
		return res, nil
	}
	if res["critical"], e = a.Count(a.C, "tickets", M{"priority": "critical"}); e != nil {
		return nil, e
	}
	if res["categories"], e = a.Groups(a.C, f, "category_id", false); e != nil {
		return nil, e
	}
	now := database.Now()
	start := now.Truncate(24*time.Hour).AddDate(0, 0, -13)
	for _, k := range []string{"created_at", "resolved_at"} {
		if res[k], e = a.Groups(a.C, M{k: M{"$gte": start}}, k, true); e != nil {
			return nil, e
		}
	}
	if a.role() == "admin" {
		for _, n := range []string{"users", "departments", "sessions"} {
			filter := M{}
			if n == "sessions" {
				filter["expires_at"] = M{"$gt": now}
			}
			if res[n], e = a.Count(a.C, n, filter); e != nil {
				return nil, e
			}
		}
	}
	rows, e := a.List(a.C, "ticket_history", M{}, "created_at", -1, 0, 6)
	if e != nil {
		return nil, e
	}
	for i, row := range rows {
		rows[i] = public(row)
	}
	res["events"] = rows
	return res, nil
}
