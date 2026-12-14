package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"workdesk/internal/database"
	"workdesk/internal/users"
)

type M = bson.M
type ID = bson.ObjectID
type C = context.Context
type Server struct {
	database.Repo
	log    *slog.Logger
	secure bool
	mu     sync.Mutex
	window time.Time
	hits   map[string]int
}

func New(c C, db *mongo.Database, l *slog.Logger, secure bool) (*Server, error) {
	s := &Server{Repo: database.Repo{DB: db}, log: l, secure: secure}
	return s, s.Migrate(c)
}

type fault struct {
	status  int
	message string
}

func (f fault) Error() string { return f.message }

var bad = fault{422, "Проверьте значения полей и связанные записи"}
var forbidden = fault{403, "Недостаточно прав"}
var conflict = fault{409, "Операция невозможна из-за связанных данных или текущего состояния"}
var unauthorized = fault{401, "Войдите в систему"}

func fail(w http.ResponseWriter, err error) {
	f := fault{500, "Ошибка сервера"}
	var known fault
	switch {
	case errors.As(err, &known):
		f = known
	case errors.Is(err, mongo.ErrNoDocuments):
		f = fault{404, "Запись не найдена"}
	case mongo.IsDuplicateKeyError(err):
		f = fault{409, "Такая запись уже существует"}
	default:
		slog.Error("operation failed", "request_id", w.Header().Get("X-Request-ID"), "kind", http.StatusText(f.status))
	}
	respond(w, f.status, M{"error": M{"code": strings.ToUpper(strings.ReplaceAll(http.StatusText(f.status), " ", "_")), "message": f.message, "details": M{}, "request_id": w.Header().Get("X-Request-ID")}})
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if status != 204 {
		_ = json.NewEncoder(w).Encode(v)
	}
}
func decode(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if !errors.Is(d.Decode(new(any)), io.EOF) {
		return bad
	}
	return nil
}
func token() string        { b := make([]byte, 32); rand.Read(b); return hex.EncodeToString(b) }
func hash(t string) string { h := sha256.Sum256([]byte(t)); return hex.EncodeToString(h[:]) }
func cookie(r *http.Request, name string) string {
	if c, e := r.Cookie(name); e == nil {
		return c.Value
	}
	return ""
}
func (s *Server) set(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteStrictMode, MaxAge: age})
}
func (s *Server) limit(r *http.Request) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.window) > time.Minute {
		s.window = time.Now()
		s.hits = map[string]int{}
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if os.Getenv("TRUST_PROXY") == "true" && net.ParseIP(r.Header.Get("X-Real-IP")) != nil {
		ip = r.Header.Get("X-Real-IP")
	}
	s.hits[ip]++
	return s.hits[ip] > 30
}
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := bson.NewObjectID().Hex()
			w.Header().Set("X-Request-ID", id)
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			w.Header().Set("Referrer-Policy", "no-referrer")
			start := time.Now()
			defer func() {
				if recover() != nil {
					fail(w, errors.New("panic"))
				}
				if s.log != nil && strings.HasPrefix(r.URL.Path, "/api/") {
					s.log.Info("request", "id", id, "method", r.Method, "duration", time.Since(start))
				}
			}()
			if r.Method != "GET" {
				t := cookie(r, "wd_csrf")
				if len(t) != 64 || subtle.ConstantTimeCompare([]byte(t), []byte(r.Header.Get("X-CSRF-Token"))) != 1 || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
					fail(w, forbidden)
					return
				}
				r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			}
			c, cancel := context.WithTimeout(r.Context(), 15*time.Second)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(c))
		})
	})
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) { fail(w, mongo.ErrNoDocuments) })
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { respond(w, 200, M{"status": "ok"}) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if s.DB.Client().Ping(r.Context(), nil) != nil {
			fail(w, fault{503, "База недоступна"})
			return
		}
		respond(w, 200, M{"status": "ready"})
	})
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/auth/csrf", func(w http.ResponseWriter, r *http.Request) {
			t := cookie(r, "wd_csrf")
			if len(t) != 64 {
				t = token()
				s.set(w, "wd_csrf", t, 86400)
			}
			respond(w, 200, M{"token": t})
		})
		r.Post("/auth/login", s.access)
		r.Post("/auth/register", s.access)
		for _, path := range strings.Fields("/auth/me /profile /categories /dashboard /staff /departments /tickets /tickets/{id} /tickets/{id}/comments /tickets/{id}/history /assets /assets/{id} /admin /admin/users /admin/users/{id} /admin/categories /admin/departments /admin/audit-logs") {
			r.Get(path, s.protected)
		}
		for _, path := range strings.Fields("/auth/logout /tickets /tickets/{id}/comments /assets /admin/categories /admin/departments") {
			r.Post(path, s.protected)
		}
		for _, path := range strings.Fields("/auth/password /profile /tickets/{id} /tickets/{id}/status /tickets/{id}/assignee /assets/{id} /admin/users/{id} /admin/users/{id}/role /admin/users/{id}/status /admin/categories/{id} /admin/departments/{id}") {
			r.Patch(path, s.protected)
		}
		for _, path := range strings.Fields("/tickets/{id} /assets/{id} /admin/categories/{id} /admin/departments/{id}") {
			r.Delete(path, s.protected)
		}
	})
	return r
}

type request struct {
	*Server
	C
	*http.Request
	actor            M
	id               ID
	name, sub, trace string
	input            M
}

func (a *request) role() string { return str(a.actor, "role") }
func (a *request) uid() ID      { return a.actor["_id"].(ID) }
func (s *Server) protected(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	admin := path == "admin" || strings.HasPrefix(path, "admin/")
	parts := strings.Split(strings.TrimPrefix(path, "admin/"), "/")
	name := strings.ReplaceAll(parts[0], "-", "_")
	sub := ""
	if len(parts) == 3 {
		sub = parts[2]
	} else if name == "auth" {
		sub = parts[1]
	}
	input := M{}
	if (r.Method == "PATCH" || r.Method == "POST" && sub != "logout") && (decode(r, &input) != nil || len(input) == 0) {
		fail(w, fault{400, "Ожидается JSON-объект"})
		return
	}
	run := func(c C) (any, error) {
		ses, e := s.One(c, "sessions", M{"token_hash": hash(cookie(r, "wd_session")), "expires_at": M{"$gt": database.Now()}})
		if e != nil {
			return nil, unauthorized
		}
		u, e := s.One(c, "users", M{"_id": ses["user_id"], "status": "active"})
		if e != nil {
			return nil, unauthorized
		}
		a := &request{Server: s, C: c, Request: r, actor: u, name: name, trace: w.Header().Get("X-Request-ID"), sub: sub, input: input}
		need := ""
		if admin {
			need = "admin"
		} else if name == "staff" || name == "departments" || name == "assets" && r.Method != "GET" {
			need = "technician"
		}
		if !users.Allowed(a.role(), need) {
			return nil, forbidden
		}
		if key := chi.URLParam(r, "id"); key != "" {
			a.id, e = bson.ObjectIDFromHex(key)
			if e != nil {
				return nil, bad
			}
		}
		if name == "profile" || name == "auth" {
			return a.account()
		}
		if name == "dashboard" || name == "admin" {
			return a.dashboard()
		}
		if name == "staff" {
			a.name = "users"
		}
		if r.Method == "GET" {
			return a.read(admin)
		}
		return a.write()
	}
	var v any
	var e error
	if r.Method == "GET" {
		v, e = run(r.Context())
	} else {
		v, e = s.Write(r.Context(), run)
	}
	if e != nil {
		fail(w, e)
		return
	}
	status := 200
	if r.Method == "POST" {
		status = 201
	}
	if v == nil {
		status = 204
	}
	if name == "auth" && r.Method != "GET" {
		s.set(w, "wd_session", "", -1)
	}
	respond(w, status, v)
}
