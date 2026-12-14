package database

import (
	"context"
	"errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"strings"
)

var Schemas = map[string]string{
	"users":           "email password_hash first_name last_name role:admin,technician,employee status:active,blocked created_at:date updated_at:date",
	"sessions":        "token_hash user_id:objectId expires_at:date",
	"tickets":         "number title description category_id:objectId author_id:objectId status:new,in_progress,waiting,resolved,closed,rejected priority:low,medium,high,critical created_at:date updated_at:date",
	"assets":          "inventory_number name type:laptop,desktop,monitor,printer,network,other status:in_stock,assigned,maintenance,retired specifications:object created_at:date updated_at:date",
	"ticket_comments": "ticket_id:objectId actor_id:objectId body created_at:date",
	"ticket_history":  "ticket_id:objectId actor_id:objectId action changes:object created_at:date",
	"audit_logs":      "actor_id:objectId action entity_type entity_id:objectId changes:object created_at:date request_id",
	"departments":     "name created_at:date updated_at:date", "categories": "name active:bool created_at:date updated_at:date",
	"counters": "value:long,int", "schema_migrations": "applied_at:date"}
var Indexes = map[string]string{"users": "!email department_id role+status", "sessions": "!token_hash ~expires_at user_id", "tickets": "!number author_id+created_at assignee_id+created_at status+created_at created_at asset_id category_id priority", "assets": "!inventory_number assigned_user_id+created_at department_id status type", "departments": "!name", "categories": "!name", "ticket_comments": "ticket_id+created_at", "ticket_history": "ticket_id+created_at", "audit_logs": "created_at actor_id+created_at entity_type+created_at action+created_at"}

func Schema(fields string) M {
	props := M{}
	keys := []string{}
	for _, s := range strings.Fields(fields) {
		k, v, ok := strings.Cut(s, ":")
		keys = append(keys, k)
		rule := M{"bsonType": "string", "minLength": 1}
		if v == "long,int" {
			rule = M{"bsonType": []string{"long", "int"}}
		} else if strings.Contains(v, ",") {
			rule["enum"] = strings.Split(v, ",")
		} else if ok {
			rule = M{"bsonType": v}
		}
		props[k] = rule
	}
	return M{"$jsonSchema": M{"bsonType": "object", "required": keys, "properties": props}}
}
func (r Repo) Migrate(c context.Context) error {
	_, err := r.One(c, "schema_migrations", M{"_id": "001"})
	if err == nil {
		return nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return err
	}
	for n, fields := range Schemas {
		val := Schema(fields)
		err = r.DB.CreateCollection(c, n, options.CreateCollection().SetValidator(val))
		if mongo.IsDuplicateKeyError(err) {
			return err
		}
		var ce mongo.CommandError
		if errors.As(err, &ce) && ce.Code == 48 {
			err = r.DB.RunCommand(c, bson.D{{Key: "collMod", Value: n}, {Key: "validator", Value: val}}).Err()
		}
		if err != nil {
			return err
		}
		for _, idx := range strings.Fields(Indexes[n]) {
			o := options.Index()
			if idx[0] == '!' {
				o.SetUnique(true)
			}
			if idx[0] == '~' {
				o.SetExpireAfterSeconds(0)
			}
			keys := bson.D{}
			for _, k := range strings.Split(strings.TrimLeft(idx, "!~"), "+") {
				keys = append(keys, bson.E{Key: k, Value: 1})
			}
			if _, err = r.DB.Collection(n).Indexes().CreateOne(c, mongo.IndexModel{Keys: keys, Options: o}); err != nil {
				return err
			}
		}
	}
	if _, err = r.Next(c, "revision"); err != nil {
		return err
	}
	return r.Add(c, "schema_migrations", M{"_id": "001", "applied_at": Now()})
}
