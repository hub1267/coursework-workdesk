package server

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"workdesk/internal/database"
)

type credentials struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func validEmail(s string) bool {
	a, e := mail.ParseAddress(s)
	return e == nil && a.Address == s && len(s) <= 254
}
func password(p string) (string, error) {
	if len([]rune(p)) < 12 || len(p) > 72 {
		return "", fault{422, "Пароль должен содержать минимум 12 символов и максимум 72 байта"}
	}
	h, e := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(h), e
}
func public(m M) M {
	out := M{}
	for k, v := range m {
		switch k {
		case "_id":
			out["id"] = v
		case "password_hash", "token_hash":
			continue
		default:
			out[k] = v
		}
	}
	return out
}
func person(email, first, last, h, role string) M {
	return M{"_id": bson.NewObjectID(), "email": email, "first_name": first, "last_name": last, "password_hash": h, "role": role, "status": "active", "created_at": database.Now(), "updated_at": database.Now(), "position": "", "department_id": nil, "last_login_at": nil}
}
func (s *Server) access(w http.ResponseWriter, r *http.Request) {
	if s.limit(r) {
		fail(w, fault{429, "Подождите минуту и повторите попытку"})
		return
	}
	var v credentials
	if decode(r, &v) != nil {
		fail(w, fault{400, "Некорректный запрос"})
		return
	}
	c := r.Context()
	email := strings.ToLower(strings.TrimSpace(v.Email))
	if strings.HasSuffix(r.URL.Path, "register") {
		f, l := strings.TrimSpace(v.FirstName), strings.TrimSpace(v.LastName)
		if !validEmail(email) || f == "" || l == "" || len(f) > 200 || len(l) > 200 {
			fail(w, bad)
			return
		}
		h, e := password(v.Password)
		if e != nil {
			fail(w, e)
			return
		}
		u := person(email, f, l, h, "employee")
		if e = s.Add(c, "users", u); e != nil {
			fail(w, e)
			return
		}
		respond(w, 201, public(u))
		return
	}
	u, e := s.One(c, "users", M{"email": email, "status": "active"})
	if e != nil || bcrypt.CompareHashAndPassword([]byte(str(u, "password_hash")), []byte(v.Password)) != nil {
		fail(w, fault{401, "Неверная почта или пароль"})
		return
	}
	t := token()
	now := database.Now()
	_, e = s.Write(c, func(c C) (any, error) {
		if e := s.Change(c, "users", M{"_id": u["_id"], "password_hash": u["password_hash"], "status": "active"}, M{"last_login_at": now}); e != nil {
			return nil, e
		}
		if e := s.Add(c, "sessions", M{"user_id": u["_id"], "token_hash": hash(t), "expires_at": now.Add(24 * time.Hour)}); e != nil {
			return nil, e
		}
		a := request{Server: s, C: c, actor: u, name: "users", trace: w.Header().Get("X-Request-ID")}
		return nil, a.event("login", a.uid(), M{})
	})
	if e != nil {
		fail(w, e)
		return
	}
	u["last_login_at"] = now
	s.set(w, "wd_session", t, 86400)
	respond(w, 200, public(u))
}
func (a *request) account() (any, error) {
	if a.Method == "GET" {
		return public(a.actor), nil
	}
	if a.sub == "logout" {
		return nil, a.Remove(a.C, "sessions", M{"token_hash": hash(cookie(a.Request, "wd_session"))})
	}
	if a.sub == "password" {
		if bcrypt.CompareHashAndPassword([]byte(str(a.actor, "password_hash")), []byte(str(a.input, "current_password"))) != nil {
			return nil, fault{422, "Неверный текущий пароль"}
		}
		h, e := password(str(a.input, "new_password"))
		if e != nil {
			return nil, e
		}
		if e = a.Change(a.C, "users", M{"_id": a.uid()}, M{"password_hash": h, "updated_at": database.Now()}); e != nil {
			return nil, e
		}
		return nil, a.Remove(a.C, "sessions", M{"user_id": a.uid()})
	}
	a.name = "users"
	a.id = a.uid()
	if !allowed(a.input, "first_name last_name position") {
		return nil, forbidden
	}
	return a.write()
}
