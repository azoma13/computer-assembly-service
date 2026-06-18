package mongodb

import (
	"go.mongodb.org/mongo-driver/v2/mongo"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
)

type Repository struct {
	DB        *mongo.Database
	Component componentDomain.ComponentRepository
}

func NewRepository(mgClient *mongo.Client, dataBase string) (*Repository, error) {
	db := mgClient.Database(dataBase)
	componentRepository, err := NewComponentRepository(db)
	if err != nil {
		return nil, err
	}

	return &Repository{
		DB:        db,
		Component: componentRepository,
	}, nil
}
