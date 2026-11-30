package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/shared/money"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const catalogMigrationID = "000001_seed_catalog"

func migrateCatalog(ctx context.Context, db *mongo.Database, components *mongo.Collection) error {
	migrations := db.Collection("schema_migrations")
	migration := bson.M{"_id": catalogMigrationID}
	switch err := migrations.FindOne(ctx, migration).Err(); {
	case err == nil:
		return nil
	case !errors.Is(err, mongo.ErrNoDocuments):
		return fmt.Errorf("check catalog migration %s: %w", catalogMigrationID, err)
	}

	now := time.Now().UTC()
	writes := make([]mongo.WriteModel, 0, len(initialCatalog))
	for _, entry := range initialCatalog {
		component := componentDomain.Component{
			UUID:          entry.id,
			Name:          entry.name,
			Description:   entry.description,
			Price:         entry.price,
			QuantityStock: entry.stock,
			Category:      entry.category,
			Manufacturer:  componentDomain.Manufacturer{Name: "CAS Demo"},
			Tags:          []string{"demo"},
			CreatedAt:     now,
		}
		if err := component.ValidateForWrite(); err != nil {
			return fmt.Errorf("validate catalog seed %s: %w", entry.id, err)
		}

		// The equality filter supplies uuid when MongoDB inserts the document.
		encoded, err := bson.Marshal(ModelToComponent(component))
		if err != nil {
			return fmt.Errorf("encode catalog seed %s: %w", entry.id, err)
		}
		var fields bson.M
		if err := bson.Unmarshal(encoded, &fields); err != nil {
			return fmt.Errorf("decode catalog seed %s: %w", entry.id, err)
		}
		delete(fields, "uuid")
		writes = append(writes, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"uuid": entry.id}).
			SetUpdate(bson.M{"$setOnInsert": fields}).
			SetUpsert(true))
	}

	if _, err := components.BulkWrite(ctx, writes, options.BulkWrite().SetOrdered(false)); err != nil {
		return fmt.Errorf("seed catalog with migration %s: %w", catalogMigrationID, err)
	}
	if _, err := migrations.UpdateOne(ctx, migration,
		bson.M{"$setOnInsert": bson.M{"applied_at": now}}, options.UpdateOne().SetUpsert(true),
	); err != nil {
		return fmt.Errorf("record catalog migration %s: %w", catalogMigrationID, err)
	}
	return nil
}

type catalogSeedEntry struct {
	id          string
	category    componentDomain.Category
	name        string
	description string
	price       money.Amount
	stock       int64
}

var initialCatalog = []catalogSeedEntry{
	{"ff827183-b805-59b6-b828-7f4224b6d2b4", componentDomain.CategoryMotherboard, "CAS Board B550", "Материнская плата microATX, сокет AM4, память DDR4.", 899_000, 12},
	{"1cd7ed78-311e-5396-b3e8-5472b56d368d", componentDomain.CategoryMotherboard, "CAS Board B650", "Материнская плата ATX, сокет AM5, память DDR5.", 1_599_000, 8},
	{"07f33c8a-0ac5-5997-9800-4f09d8b38645", componentDomain.CategoryCPU, "CAS Core A6", "Шестиядерный процессор для платформы AM4.", 999_000, 14},
	{"c6bc48f3-0874-54fa-b035-e76953a1a287", componentDomain.CategoryCPU, "CAS Core X8", "Восьмиядерный процессор для платформы AM5.", 2_299_000, 7},
	{"afad7422-4197-591e-85ce-0400d09d3fc7", componentDomain.CategoryCPUCooler, "CAS Tower 120", "Башенный кулер с вентилятором 120 мм для AM4 и AM5.", 289_000, 16},
	{"828fa2cd-cfdc-592d-b81a-29bdaaec1a99", componentDomain.CategoryCPUCooler, "CAS Liquid 240", "Жидкостное охлаждение с радиатором 240 мм для AM4 и AM5.", 699_000, 6},
	{"03f83278-a191-5a2e-ba0b-5a97dea223a5", componentDomain.CategoryPSU, "CAS Power 550", "Блок питания ATX мощностью 550 Вт.", 449_000, 12},
	{"acc89d75-1ad8-5aca-9dbe-e11e8a4d1619", componentDomain.CategoryPSU, "CAS Power 750", "Модульный блок питания ATX мощностью 750 Вт.", 849_000, 9},
	{"07241e69-b1da-5ddc-87f0-c815b1d5d458", componentDomain.CategorySSD, "CAS Solid 500 SATA", "Твердотельный накопитель 500 ГБ с интерфейсом SATA.", 349_000, 20},
	{"92b5010b-98de-5561-85fe-dec53726823b", componentDomain.CategorySSD, "CAS Solid 1 TB NVMe", "Накопитель 1 ТБ в формате M.2 NVMe.", 599_000, 11},
	{"282befd8-96d1-5461-905d-94f30745f2ff", componentDomain.CategoryHHD, "CAS Disk 1 TB", "Жёсткий диск 1 ТБ для хранения файлов и резервных копий.", 429_000, 10},
	{"3cfd056b-2f8d-52a1-90cb-b6c642d0051c", componentDomain.CategoryHHD, "CAS Disk 4 TB", "Жёсткий диск 4 ТБ для архива и медиатеки.", 829_000, 5},
	{"3b86cdfe-acd2-5b9d-99f9-65295711bd4f", componentDomain.CategoryRAM, "CAS Memory 16 DDR4", "Комплект DDR4 объёмом 16 ГБ, два модуля по 8 ГБ.", 399_000, 18},
	{"d716177c-e5f9-5a89-82d9-09a6d1f1a278", componentDomain.CategoryRAM, "CAS Memory 32 DDR5", "Комплект DDR5 объёмом 32 ГБ, два модуля по 16 ГБ.", 849_000, 13},
	{"c85ade80-5300-5cce-bffe-f45dfda14701", componentDomain.CategoryVideoCard, "CAS Graphics 8", "Видеокарта с 8 ГБ видеопамяти.", 2_399_000, 8},
	{"b067d56e-2e67-5de1-8a36-0a763f91db92", componentDomain.CategoryVideoCard, "CAS Graphics 12", "Видеокарта с 12 ГБ видеопамяти и двухвентиляторным охлаждением.", 3_799_000, 6},
	{"d462673c-ec56-55ff-98a2-679ddde6dfee", componentDomain.CategoryCase, "CAS Mini Tower", "Компактный корпус для плат microATX.", 459_000, 10},
	{"07c2a0a0-0328-5313-aa8e-e5bd7ac63238", componentDomain.CategoryCase, "CAS Air Tower", "Корпус ATX с сетчатой передней панелью и местом для радиатора 240 мм.", 749_000, 6},
}
