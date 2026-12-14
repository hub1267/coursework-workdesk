package server

import (
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"os"
	"strings"
	"time"
	"workdesk/internal/database"
)

var Categories = []string{"Программное обеспечение", "Аппаратное обеспечение", "Сетевое подключение", "Учётные записи и доступы", "Периферийное оборудование", "Информационная безопасность", "Другое"}

func (s *Server) Initialize(c C, mode string) error {
	if mode == "migrate" {
		return nil
	}
	if mode == "admin" {
		email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
		if !validEmail(email) {
			return errors.New("set ADMIN_EMAIL")
		}
		h, e := password(os.Getenv("ADMIN_PASSWORD"))
		if e != nil {
			return e
		}
		_, e = s.Write(c, func(c C) (any, error) {
			count, e := s.Count(c, "users", M{"role": "admin", "status": "active"})
			if e != nil {
				return nil, e
			}
			if count > 0 {
				return nil, conflict
			}
			return nil, s.Add(c, "users", person(email, "Администратор", "Системы", h, "admin"))
		})
		return e
	}
	if mode != "seed" || !demoEnabled() {
		return errors.New("seed requires APP_ENV=development or demo")
	}
	return s.seed(c, os.Getenv("DEMO_PASSWORD"))
}
func demoEnabled() bool { v := os.Getenv("APP_ENV"); return v == "development" || v == "demo" }
func (s *Server) seed(c C, p string) error {
	h, e := password(p)
	if e != nil {
		return e
	}
	_, e = s.Write(c, func(c C) (any, error) {
		if cnt, err := s.Count(c, "schema_migrations", M{"_id": "demo-v1"}); err != nil || cnt > 0 {
			return nil, err
		}
		for _, n := range strings.Fields("users departments categories tickets assets") {
			cnt, err := s.Count(c, n, M{})
			if err != nil {
				return nil, err
			}
			if cnt != 0 {
				return nil, errors.New("seed requires an empty database")
			}
		}
		now := database.Now()
		var deps, cats, devices []ID
		var people []M
		for n, names := range map[string][]string{"departments": {"ИТ", "Финансы", "Продажи", "Маркетинг", "Логистика"}, "categories": Categories} {
			for _, name := range names {
				id := bson.NewObjectID()
				m := M{"_id": id, "name": name, "created_at": now, "updated_at": now, "description": ""}
				if n == "categories" {
					m["active"] = true
					cats = append(cats, id)
				} else {
					deps = append(deps, id)
				}
				if err := s.Add(c, n, m); err != nil {
					return nil, err
				}
			}
		}
		names := strings.Split("Павел Иванов,Вера Лукина,Артём Белов,Ольга Орлова,Анна Смирнова,Илья Петров,Мария Козлова,Денис Волков,Софья Громова,Кирилл Андреев,Дарья Соколова,Олег Романов,Алина Фёдорова,Игорь Попов,Ирина Зорина,Пётр Корнев,Кира Маркова,Сергей Львов,Нина Власова,Максим Жуков,Алиса Лебедева,Андрей Серов,Иван Цветков,Елена Грачева", ",")
		for i, name := range names {
			first, last, _ := strings.Cut(name, " ")
			role, login, dep := "employee", fmt.Sprintf("employee%d", i-3), 1+i%4
			if i == 0 {
				role, login, dep = "admin", "admin", 0
			} else if i < 4 {
				role, login, dep = "technician", fmt.Sprintf("tech%d", i), 0
			}
			u := person(login+"@workdesk.test", first, last, h, role)
			u["department_id"] = deps[dep]
			u["position"] = []string{"Инженер", "Бухгалтер", "Менеджер", "Аналитик", "Логист"}[dep]
			if err := s.Add(c, "users", u); err != nil {
				return nil, err
			}
			people = append(people, u)
		}
		for i := 0; i < 50; i++ {
			id := bson.NewObjectID()
			devices = append(devices, id)
			u := people[4+i%20]
			kind := i % 6
			m := M{"_id": id, "inventory_number": fmt.Sprintf("INV-%04d", i+1), "name": []string{"ThinkPad T14", "OptiPlex 7010", "UltraSharp 27", "LaserJet Pro", "EdgeSwitch 8", "Dock USB-C"}[kind], "type": []string{"laptop", "desktop", "monitor", "printer", "network", "other"}[kind], "status": "assigned", "assigned_user_id": u["_id"], "department_id": u["department_id"], "serial_number": fmt.Sprintf("DEMO-%06d", i+1), "location": fmt.Sprintf("Кабинет %d", 201+i%12), "specifications": M{"Подключение": "USB-C"}, "created_at": now, "updated_at": now}
			if kind < 2 {
				m["specifications"] = M{"RAM": "16 ГБ", "SSD": "512 ГБ"}
				m["hostname"] = fmt.Sprintf("pc-%03d", i)
			} else if kind == 2 {
				m["specifications"] = M{"Диагональ": "27″", "Разрешение": "2560 × 1440"}
			}
			if i >= 40 {
				m["status"] = []string{"in_stock", "retired", "maintenance"}[i%3]
				m["assigned_user_id"] = nil
			}
			if err := s.Add(c, "assets", m); err != nil {
				return nil, err
			}
		}
		paths := [][]string{{"new"}, {"new", "in_progress"}, {"new", "in_progress", "waiting"}, {"new", "in_progress", "resolved"}, {"new", "in_progress", "resolved", "closed"}, {"new", "rejected"}, {"new", "in_progress"}, {"new"}}
		titles := []string{"Обновить офисный пакет", "Ноутбук не заряжается", "Пропадает связь с Wi-Fi", "Доступ к общей папке", "Принтер не виден в сети", "Проверить подозрительное письмо", "Подготовить переговорную", "Не запускается почта", "Не включается монитор", "Нет связи с филиалом", "Открыть доступ к CRM", "Подключить гарнитуру", "Настроить второй фактор", "Перенести рабочее место"}
		for i := 0; i < 100; i++ {
			id := bson.NewObjectID()
			idx := i % 20
			tech := people[1+i%3]
			created := now.Add(-time.Duration(i*5+4) * time.Hour)
			path := paths[i%len(paths)]
			seq, e := s.Next(c, "tickets")
			if e != nil {
				return nil, e
			}
			m := M{"_id": id, "number": fmt.Sprintf("WD-%06d", seq), "title": titles[i%14], "description": fmt.Sprintf("%s. Прошу связаться со мной до начала работ. Рабочее место в кабинете %d.", titles[i%14], 201+i%12), "author_id": people[4+idx]["_id"], "author_name": names[4+idx], "asset_id": devices[i%40], "category_id": cats[i%7], "priority": []string{"medium", "high", "low", "medium", "critical"}[i%5], "status": path[len(path)-1], "created_at": created, "updated_at": created.Add(time.Duration(len(path)-1) * time.Hour)}
			if len(path) > 1 {
				m["assignee_id"] = tech["_id"]
			}
			for j, status := range path {
				at := created.Add(time.Duration(j) * time.Hour)
				if status == "resolved" || status == "closed" {
					m[status+"_at"] = at
				}
				actor, action, prior := tech, "status", ""
				if j == 0 {
					actor, action = people[4+idx], "create"
				} else {
					prior = path[j-1]
				}
				ev := M{"actor_id": actor["_id"], "actor_name": str(actor, "first_name") + " " + str(actor, "last_name"), "ticket_id": id, "action": action, "created_at": at, "changes": M{"status": M{"from": prior, "to": status}}}
				if e = s.Add(c, "ticket_history", ev); e != nil {
					return nil, e
				}
				delete(ev, "ticket_id")
				ev["entity_type"] = "tickets"
				ev["entity_id"] = id
				ev["request_id"] = "seed-" + id.Hex()
				if e = s.Add(c, "audit_logs", ev); e != nil {
					return nil, e
				}
			}
			if len(path) > 1 {
				if e = s.Add(c, "ticket_comments", M{"ticket_id": id, "actor_id": tech["_id"], "actor_name": names[1+i%3], "body": "Получили обращение. Уточним детали по внутренней связи.", "created_at": created.Add(30 * time.Minute)}); e != nil {
					return nil, e
				}
			}
			if e = s.Add(c, "tickets", m); e != nil {
				return nil, e
			}
		}
		return nil, s.Add(c, "schema_migrations", M{"_id": "demo-v1", "applied_at": now})
	})
	return e
}
