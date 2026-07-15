package test

import (
	"fmt"
	"os"
	"testing"

	"github.com/beego/beego/v2/client/orm"
	"github.com/beego/beego/v2/server/web"
	"github.com/migege/milog/controllers"
	"github.com/migege/milog/models"
	_ "github.com/migege/milog/routers"
)

var integrationHTTPDatabase bool

func TestMain(m *testing.M) {
	integrationHTTPDatabase = os.Getenv("MILOG_TEST_DATABASE") == "1"
	if !integrationHTTPDatabase {
		os.Exit(m.Run())
	}
	if err := web.AddFuncMap("add", func(a, b int) string { return fmt.Sprintf("%d", a+b) }); err != nil {
		fmt.Fprintf(os.Stderr, "register template helper: %v\n", err)
		os.Exit(1)
	}
	web.ErrorController(&controllers.ErrorController{})
	web.TestBeegoInit("/workspace")
	_ = models.ORM()
	if err := orm.RunSyncdb("default", true, false); err != nil {
		fmt.Fprintf(os.Stderr, "prepare HTTP test database: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
