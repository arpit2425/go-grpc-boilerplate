package dao

import (
	"context"

	"url/internal/models"
	"url/internal/repositories"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type userDAO struct {
	collection *mongo.Collection
}

func NewUserDAO(db *mongo.Database) repositories.UserRepository {
	return &userDAO{
		collection: db.Collection("users"),
	}
}

func (d *userDAO) FindByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	err = d.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (d *userDAO) Create(ctx context.Context, user *models.User) error {
	result, err := d.collection.InsertOne(ctx, user)
	if err != nil {
		return err
	}
	user.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}
func (d *userDAO) Find(ctx context.Context) ([]*models.User,error){
	users:=make([]*models.User,0)
	cur,err:=d.collection.Find(ctx,bson.D{})
	if err !=nil{
		return users,err
	}
	cur.All(ctx,&users)
	return users,nil
}
