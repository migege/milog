package controllers

import (
	"fmt"
	"os"
	"testing"

	"github.com/beego/beego/v2/client/orm"
	"github.com/migege/milog/models"
)

var controllerIntegrationDatabase bool

func TestMain(m *testing.M) {
	controllerIntegrationDatabase = os.Getenv("MILOG_TEST_DATABASE") == "1"
	if controllerIntegrationDatabase {
		_ = models.ORM()
		if err := orm.RunSyncdb("default", true, false); err != nil {
			fmt.Fprintf(os.Stderr, "prepare controller test database: %v\n", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}
