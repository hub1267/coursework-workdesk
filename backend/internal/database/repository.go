package database

import (
	"context"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"time"
)

type Repo struct{ DB *mongo.Database }
type M = bson.M

func (r Repo) One(c context.Context, n string, f M) (M, error) {
	var m M
	err := r.DB.Collection(n).FindOne(c, f).Decode(&m)
	return m, err
}
func (r Repo) Count(c context.Context, n string, f M) (int64, error) {
	return r.DB.Collection(n).CountDocuments(c, f)
}
func (r Repo) Add(c context.Context, n string, m M) error {
	_, err := r.DB.Collection(n).InsertOne(c, m)
	return err
}
func (r Repo) Change(c context.Context, n string, f, m M) error {
	res, err := r.DB.Collection(n).UpdateOne(c, f, M{"$set": m})
	if err == nil && res.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return err
}
func (r Repo) Remove(c context.Context, n string, f M) error {
	_, err := r.DB.Collection(n).DeleteMany(c, f)
	return err
}
func (r Repo) List(c context.Context, n string, f M, key string, order, skip, limit int) ([]M, error) {
	result := []M{}
	cur, err := r.DB.Collection(n).Find(c, f, options.Find().SetSort(bson.D{{Key: key, Value: order}, {Key: "_id", Value: order}}).SetProjection(M{"password_hash": 0, "token_hash": 0}).SetSkip(int64(skip)).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	err = cur.All(c, &result)
	return result, err
}
func (r Repo) Next(c context.Context, name string) (int, error) {
	var d struct{ Value int }
	err := r.DB.Collection("counters").FindOneAndUpdate(c, M{"_id": name}, M{"$inc": M{"value": 1}}, options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&d)
	return d.Value, err
}

// Serialize business writes across API replicas. Prevents write skew on reference checks and the last admin.
func (r Repo) Write(c context.Context, fn func(context.Context) (any, error)) (any, error) {
	s, err := r.DB.Client().StartSession()
	if err != nil {
		return nil, err
	}
	defer s.EndSession(c)
	return s.WithTransaction(c, func(ctx context.Context) (any, error) {
		if _, e := r.Next(ctx, "revision"); e != nil {
			return nil, e
		}
		return fn(ctx)
	})
}
func (r Repo) Groups(c context.Context, f M, k string, date bool) ([]M, error) {
	var group any = "$" + k
	if date {
		group = M{"$dateToString": M{"date": group, "format": "%Y-%m-%d"}}
	}
	cur, err := r.DB.Collection("tickets").Aggregate(c, []M{{"$match": f}, {"$group": M{"_id": group, "count": M{"$sum": 1}}}, {"$sort": M{"_id": 1}}, {"$project": M{"key": "$_id", "_id": 0, "count": 1}}})
	if err != nil {
		return nil, err
	}
	out := []M{}
	err = cur.All(c, &out)
	return out, err
}
func Now() time.Time { return time.Now().UTC() }
