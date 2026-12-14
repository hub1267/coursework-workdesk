package server

import (
	"bytes"
	"encoding/json"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"
	"workdesk/internal/assets"
	"workdesk/internal/tickets"
	"workdesk/internal/users"
)

func TestPolicies(t *testing.T) {
	if !tickets.CanMove("resolved", "in_progress") || tickets.CanMove("new", "closed") || tickets.Editable("employee", "new", false, false) || tickets.Removable("employee", "new", true, true) {
		t.Fatal("ticket policy")
	}
	if assets.Valid("laptop", "assigned", false) || !assets.Valid("printer", "in_stock", false) {
		t.Fatal("asset policy")
	}
	if users.Allowed("employee", "admin") || !users.LastAdmin("admin", "active", "admin", "blocked", 1) || users.LastAdmin("admin", "active", "employee", "active", 2) {
		t.Fatal("admin policy")
	}
	h, e := password("long test phrase")
	if e != nil || bcrypt.CompareHashAndPassword([]byte(h), []byte("long test phrase")) != nil || bcrypt.CompareHashAndPassword([]byte(h), []byte("invalid")) == nil {
		t.Fatal("bcrypt")
	}
}
func TestMongo(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		t.Skip("TEST_MONGO_URI unset")
	}
	c := t.Context()
	client, e := mongo.Connect(options.Client().ApplyURI(uri))
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if err := client.Disconnect(c); err != nil {
			t.Error(err)
		}
	}()
	db := client.Database("workdesk_test_" + bson.NewObjectID().Hex())
	defer func() {
		if err := db.Drop(c); err != nil {
			t.Error(err)
		}
	}()
	s, e := New(c, db, nil, false)
	if e != nil {
		t.Fatal(e)
	}
	pass := token()[:18]
	if e = s.seed(c, pass); e != nil {
		t.Fatal(e)
	}
	if e = s.seed(c, pass); e != nil {
		t.Fatal(e)
	}
	h := s.Handler()
	var session *http.Cookie
	csrf := token()
	call := func(method, path string, data M, want int) M {
		t.Helper()
		b, _ := json.Marshal(data)
		r := httptest.NewRequest(method, "/api/v1/"+path, bytes.NewReader(b))
		r.AddCookie(&http.Cookie{Name: "wd_csrf", Value: csrf})
		r.Header.Set("X-CSRF-Token", csrf)
		if session != nil {
			r.AddCookie(session)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s expected %d got %d: %.300s", method, path, want, w.Code, w.Body.String())
		}
		for _, cookie := range w.Result().Cookies() {
			if cookie.Name == "wd_session" {
				session = cookie
			}
		}
		var v M
		if want != 204 {
			if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
				t.Fatal(e)
			}
		}
		return v
	}
	login := func(name string) M {
		return call("POST", "auth/login", M{"email": name + "@workdesk.test", "password": pass}, 200)
	}
	first := func(v M) string { return v["items"].([]any)[0].(map[string]any)["id"].(string) }
	body := M{"first_name": "Тест", "last_name": "Пример", "email": "test@workdesk.test", "password": pass}
	call("POST", "auth/register", body, 201)
	call("POST", "auth/register", body, 409)
	call("POST", "auth/login", M{"email": body["email"], "password": "incorrect"}, 401)
	u := login("test")
	if u["role"] != "employee" {
		t.Fatal("role")
	}
	emp := session
	call("GET", "admin/users", nil, 403)
	call("PATCH", "profile", M{"role": "admin"}, 403)
	cat := first(call("GET", "categories", nil, 200))
	body = M{"title": "Помощь", "description": "Не печатает", "category_id": cat}
	temp := call("POST", "tickets", body, 201)
	call("DELETE", "tickets/"+str(temp, "id"), nil, 204)
	path := "tickets/" + str(call("POST", "tickets", body, 201), "id")
	call("GET", path, nil, 200)
	call("PATCH", path, M{"title": "Принтер"}, 200)
	call("POST", path+"/comments", M{"body": "Дополнение"}, 201)
	login("employee1")
	call("GET", path, nil, 404)
	call("GET", path+"/comments", nil, 404)
	tech := login("tech1")
	call("PATCH", path+"/assignee", M{"assignee_id": tech["id"]}, 200)
	call("PATCH", path+"/status", M{"status": "closed"}, 409)
	call("PATCH", path+"/status", M{"status": "in_progress"}, 200)
	asset := call("POST", "assets", M{"inventory_number": "QA-100", "name": "Принтер", "type": "printer", "specifications": M{"Цвет": "Белый"}}, 201)
	ap := "assets/" + str(asset, "id")
	call("PATCH", ap, M{"location": "301"}, 200)
	if first(call("GET", "assets?q=QA-100&page_size=1", nil, 200)) != asset["id"] {
		t.Fatal("search")
	}
	admin := login("admin")
	ad := session
	call("PATCH", "admin/users/"+str(admin, "id"), M{"role": "employee"}, 409)
	userPath := "admin/users/" + str(u, "id")
	call("PATCH", userPath+"/role", M{"role": "technician"}, 200)
	call("PATCH", userPath+"/status", M{"status": "blocked"}, 200)
	call("PATCH", userPath, M{"status": "active"}, 200)
	session = emp
	call("GET", "auth/me", nil, 401)
	session = ad
	call("DELETE", ap, nil, 204)
	first(call("GET", "admin/audit-logs?action=blocked", nil, 200))
	for _, url := range []string{"tickets?page_size=10", "assets?page_size=10", "dashboard"} {
		var times []float64
		var sum float64
		for range 40 {
			start := time.Now()
			call("GET", url, nil, 200)
			ms := float64(time.Since(start)) / 1e6
			times = append(times, ms)
			sum += ms
		}
		slices.Sort(times)
		t.Logf("%s mean %.2f ms p95 %.2f ms", url, sum/40, times[37])
	}
	call("POST", "auth/logout", nil, 204)
	session = ad
	call("GET", "auth/me", nil, 401)
}
