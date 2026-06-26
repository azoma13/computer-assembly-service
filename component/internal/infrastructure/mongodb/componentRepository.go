package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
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
	err := r.collection.FindOne(ctx, filter).Decode(&component)
	if err != nil {
		return componentDomain.Component{}, fmt.Errorf("%s: %w", fn, err)
	}

	return ComponentToModel(component), nil
}

func (r *ComponentRepository) Create(ctx context.Context, component componentDomain.Component) (string, error) {
	fn := "component.internal.infrastructure.mongodb.Create"

	_, err := r.collection.InsertOne(ctx, ModelToComponent(component))
	if err != nil {
		return "", fmt.Errorf("%s: %w", fn, err)
	}

	return component.UUID, nil
}

func (r *ComponentRepository) Delete(ctx context.Context, uuid string) error {
	fn := "component.internal.infrastructure.mongodb.Delete"

	filter := bson.M{"uuid": uuid}
	_, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	return nil
}

func (r *ComponentRepository) List(ctx context.Context, filter componentDomain.FilterComponents) ([]componentDomain.Component, error) {
	fn := "component.internal.infrastructure.mongodb.List"

	mongoFilter := bson.M{}

	// 1. Поиск по подстроке (регистронезависимый) – поля name, description, tags
	if filter.Search != "" {
		searchRegex := bson.M{"$regex": filter.Search, "$options": "i"}
		mongoFilter["$or"] = []bson.M{
			{"name": searchRegex},
			{"description": searchRegex},
			{"tags": searchRegex},
		}
	}

	// 2. Точные фильтры по массивам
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

	// 3. Диапазоны цен
	if filter.MinPrice > 0 || filter.MaxPrice > 0 {
		priceFilter := bson.M{}
		if filter.MinPrice > 0 {
			priceFilter["$gte"] = filter.MinPrice
		}
		if filter.MaxPrice > 0 {
			priceFilter["$lte"] = filter.MaxPrice
		}
		mongoFilter["price"] = priceFilter
	}

	// 4. Минимальное количество на складе
	if filter.MinQuantityStock > 0 {
		mongoFilter["quantity_stock"] = bson.M{"$gte": filter.MinQuantityStock}
	}

	// 5. Параметры пагинации
	findOpts := options.Find()
	if filter.PerPage > 0 {
		findOpts.SetLimit(filter.PerPage)
		page := filter.Page
		if page < 1 {
			page = 1
		}
		findOpts.SetSkip((page - 1) * filter.PerPage)
	} // если PerPage <= 0 – пагинации нет, возвращаем всё

	// 6. Выполнение запроса
	cursor, err := r.collection.Find(ctx, mongoFilter, findOpts)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer cursor.Close(ctx)

	var components []Component
	if err := cursor.All(ctx, &components); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	result := make([]componentDomain.Component, 0, len(components))
	for i := range components {
		result = append(result, ComponentToModel(components[i]))
	}

	return result, nil
}

func (r *ComponentRepository) Update(ctx context.Context, uuid string, component componentDomain.Component) error {
	fn := "component.internal.infrastructure.mongodb.Update"

	filter := bson.M{"uuid": uuid}
	now := time.Now()
	component.UpdatedAt = &now

	update := bson.M{"$set": ModelToComponent(component)}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}
	if result.MatchedCount == 0 {
		return componentDomain.ErrComponentNotFound
	}
	return nil
}
