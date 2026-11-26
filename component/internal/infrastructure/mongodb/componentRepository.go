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
	result, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	if result.DeletedCount == 0 {
		return componentDomain.ErrComponentNotFound
	}

	return nil
}

func (r *ComponentRepository) List(ctx context.Context, filter componentDomain.FilterComponents) ([]componentDomain.Component, error) {
	fn := "component.internal.infrastructure.mongodb.List"

	mongoFilter := bson.M{}

	// TODO: Экранирование текст для поиска, ограничивание размер страницы и проверка параметра пропуска (skip) перед выполнением запроса к MongoDB.
	if filter.Search != "" {
		searchRegex := bson.M{"$regex": filter.Search, "$options": "i"}
		mongoFilter["$or"] = []bson.M{
			{"name": searchRegex},
			{"description": searchRegex},
			{"tags": searchRegex},
		}
	}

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

	if filter.MinPrice > 0 || filter.MaxPrice > 0 {
		priceFilter := bson.M{}
		if filter.MinPrice > 0 {
			priceFilter["$gte"] = filter.MinPrice
		}
		if filter.MaxPrice > 0 {
			priceFilter["$lte"] = filter.MaxPrice
		}
		mongoFilter["price_minor"] = priceFilter
	}

	if filter.MinQuantityStock > 0 {
		mongoFilter["quantity_stock"] = bson.M{"$gte": filter.MinQuantityStock}
	}

	findOpts := options.Find().SetSort(bson.D{{Key: "uuid", Value: 1}})
	if filter.PerPage > 0 {
		findOpts.SetLimit(filter.PerPage)
		page := filter.Page
		if page < 1 {
			page = 1
		}
		findOpts.SetSkip((page - 1) * filter.PerPage)
	}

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

func (r *ComponentRepository) Update(
	ctx context.Context,
	uuid string,
	component componentDomain.Component,
	fields []string,
) error {
	doc := ModelToComponent(component)
	mutableFields := bson.M{
		"name":           doc.Name,
		"description":    doc.Description,
		"price_minor":    doc.Price,
		"quantity_stock": doc.QuantityStock,
		"category":       doc.Category,
		"dimensions":     doc.Dimensions,
		"manufacturer":   doc.Manufacturer,
		"tags":           doc.Tags,
		"metadata":       doc.Metadata,
	}

	set := mutableFields
	if fields != nil {
		set = make(bson.M, len(fields)+1)
		for _, field := range fields {
			value, ok := mutableFields[field]
			if !ok {
				return fmt.Errorf("%w: %s", componentDomain.ErrInvalidUpdateField, field)
			}
			set[field] = value
		}
	}
	set["updated_at"] = time.Now()

	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"uuid": uuid},
		bson.M{"$set": set},
	)
	if err != nil {
		return fmt.Errorf("update component: %w", err)
	}
	if result.MatchedCount == 0 {
		return componentDomain.ErrComponentNotFound
	}
	return nil
}
