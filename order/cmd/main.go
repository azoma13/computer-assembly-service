package main

import (
	_ "github.com/azoma13/computer-assembly-service/order/docs"
	"github.com/azoma13/computer-assembly-service/order/internal/app"
)

const configPath = "config/config.yaml"

// @title           CAS API документация
// @version         1.0
// @description     cas документация.
// @termsOfService  http://swagger.io/terms/

// @contact.name   По вопросам
// @contact.email  email

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host

// @securityDefinitions.apiKey BearAuth
// @in header
// @name Authorization
// @Description Type "Bearer" токен api ключ

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	app.Run(configPath)
}
