package mongodb

import (
	"context"
	"fmt"
	"time"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"go.mongodb.org/mongo-driver/v2/bson"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ComponentRepository struct {
	collection *mongo.Collection
}

func NewComponentRepository(db *mongo.Database) (*ComponentRepository, error) {
	collection := db.Collection("parts")

	indexModels := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "uuid", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := collection.Indexes().CreateMany(ctx, indexModels)
	if err != nil {
		return nil, err
	}

	repo := &ComponentRepository{
		collection: collection,
	}

	return repo, nil
}

func (r *ComponentRepository) Create(ctx context.Context, component componentDomain.Component) (string, error) {
	fn := "component.internal.infrastructure.mongodb.Create"

	insertResult, err := r.collection.InsertOne(ctx, component)
	if err != nil {
		return "", fmt.Errorf("%s: %w", fn, err)
	}

	id, ok := insertResult.InsertedID.(bson.ObjectID)
	if !ok {
		return "", fmt.Errorf("%s: unexpected type of InsertedID: %T", fn, insertResult.InsertedID)
	}

	return id.Hex(), nil
}
