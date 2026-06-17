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
	collection := db.Collection("components")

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

func (r *ComponentRepository) ByID(ctx context.Context, uuid string) (componentDomain.Component, error) {
	fn := "component.internal.infrastructure.mongodb.ByID"

	var component Component
	filter := bson.M{"uuid": uuid}
	err := r.collection.FindOne(context.TODO(), filter).Decode(&component)
	if err != nil {
		return componentDomain.Component{}, fmt.Errorf("%s: %w", fn, err)
	}

	return ComponentToModel(component), nil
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

func (r *ComponentRepository) Delete(ctx context.Context, uuid string) (error) {
	fn := "component.internal.infrastructure.mongodb.Delete"

	filter := bson.M{"uuid": uuid}
	_, err := r.collection.DeleteOne(context.TODO(), filter)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	return nil
}

func (r *ComponentRepository) List(ctx context.Context, filter componentDomain.FilterComponents) ([]componentDomain.Component, error) {
    fn := "component.internal.infrastructure.mongodb.List"

    mongoFilter := bson.M{}

    if len(filter.Uuids) > 0 {
        mongoFilter["uuid"] = bson.M{"$in": filter.Uuids}
    }
    if len(filter.Names) > 0 {
        mongoFilter["name"] = bson.M{"$in": filter.Names}
    }
    if len(filter.Categories) > 0 {

        mongoFilter["category"] = bson.M{"$in": filter.Categories}
    }
    if len(filter.ManufacturerCountries) > 0 {
        mongoFilter["manufacturer.country"] = bson.M{"$in": filter.ManufacturerCountries}
    }
    if len(filter.Tags) > 0 {
        mongoFilter["tags"] = bson.M{"$in": filter.Tags}
    }

    cursor, err := r.collection.Find(ctx, mongoFilter)
    if err != nil {
        return nil, fmt.Errorf("%s: %w", fn, err)
    }
    defer cursor.Close(ctx)

    var components []Component
    if err := cursor.All(ctx, &components); err != nil {
        return nil, fmt.Errorf("%s: %w", fn, err)
    }

    result := make([]componentDomain.Component, 0, len(components))
    for _, comp := range components {
        result = append(result, ComponentToModel(comp))
    }

    return result, nil
}

func (r *ComponentRepository) Update(ctx context.Context, uuid string, comp componentDomain.Component) error {
    fn := "component.internal.infrastructure.mongodb.Update"

    filter := bson.M{"uuid": uuid}

    update := bson.M{
        "$set": bson.M{
            "name":               comp.Name,
            "description":        comp.Description,
            "price":              comp.Price,
            "quantity_stock":     comp.QuantityStock,
            "category":           comp.Category,
            "dimensions":         comp.Dimensions,
            "manufacturer":       comp.Manufacturer,
            "tags":               comp.Tags,
            "metadata":           comp.Metadata,
            "updated_at":         time.Now(),
        },
    }

    result, err := r.collection.UpdateOne(ctx, filter, update)
    if err != nil {
        return fmt.Errorf("%s: %w", fn, err)
    }

    if result.MatchedCount == 0 {
        return componentDomain.ErrComponentNotFound
    }

    return nil
}