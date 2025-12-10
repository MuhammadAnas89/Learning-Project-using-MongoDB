package repository

import (
	"context"
	"mymongoapp/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository interface {
	CreateUser(user *models.User) error
	GetUserStats() ([]*models.UserStats, error)
	GetUserSpends() ([]*models.UserSpending, error)
}
type UserRepo struct {
	Collection *mongo.Collection
}

func NewUserRepository(collection *mongo.Collection) UserRepository {
	return &UserRepo{
		Collection: collection,
	}
}
func (r *UserRepo) CreateUser(user *models.User) error {
	_, err := r.Collection.InsertOne(context.TODO(), user)
	return err
}
func (r *UserRepo) GetUserStats() ([]*models.UserStats, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$city"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}},
		},
	}

	cursor, err := r.Collection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}
	var stats []*models.UserStats
	if err := cursor.All(context.TODO(), &stats); err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *UserRepo) GetUserSpends() ([]*models.UserSpending, error) {
	pipeline := mongo.Pipeline{
		{
			{
				Key: "$lookup", Value: bson.D{
					{Key: "from", Value: "orders"},
					{Key: "localField", Value: "_id"},
					{Key: "foreignField", Value: "user_id"},
					{Key: "as", Value: "user_orders"},
				}},
		},

		{
			{
				Key: "$unwind", Value: bson.D{
					{Key: "path", Value: "$user_orders"},
					{Key: "preserveNullAndEmptyArrays", Value: true},
				}},
		},

		{
			{
				Key: "$group", Value: bson.D{
					{Key: "_id", Value: "$_id"},
					{Key: "name", Value: bson.D{{Key: "$first", Value: "$name"}}},
					{Key: "total_orders", Value: bson.D{{Key: "$sum", Value: 1}}},
					{Key: "total_spent", Value: bson.D{{Key: "$sum", Value: "$user_orders.amount"}}},
				}},
		},
	}
	cursor, err := r.Collection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}

	var spendingReport []*models.UserSpending
	if err = cursor.All(context.TODO(), &spendingReport); err != nil {
		return nil, err
	}

	return spendingReport, nil
}
