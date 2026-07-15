package models

import (
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/beego/beego/v2/client/orm"
	"github.com/beego/beego/v2/server/web"
	_ "github.com/go-sql-driver/mysql"
)

var (
	databaseOnce sync.Once
	databaseErr  error
)

func init() {
	orm.RegisterDriver("mysql", orm.DRMySQL)
	orm.RegisterModel(
		new(Post),
		new(Author),
		new(Comment),
		new(Option),
		new(Tag),
		new(TagRelationship),
		new(Link),
		new(PostViews),
	)
}

func ORM() orm.Ormer {
	databaseOnce.Do(func() {
		databaseErr = registerDatabase()
	})
	if databaseErr != nil {
		panic(databaseErr)
	}
	return orm.NewOrm()
}

func inTransaction(fn func(orm.TxOrmer) error) (err error) {
	tx, err := ORM().Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	committed := false
	defer func() {
		if committed {
			return
		}
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			err = errors.Join(err, fmt.Errorf("rollback transaction: %w", rollbackErr))
		}
	}()

	if err = fn(tx); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	committed = true
	return nil
}

func registerDatabase() error {
	mysqlhost := configValue("MILOG_DB_HOST", "mysqlhost", "")
	mysqlport := configValue("MILOG_DB_PORT", "mysqlport", "")
	mysqldb := configValue("MILOG_DB_NAME", "mysqldb", "")
	mysqluser := configValue("MILOG_DB_USER", "mysqluser", "")
	mysqlpass := configValue("MILOG_DB_PASSWORD", "mysqlpass", "")
	mysqlcharset := configValue("MILOG_DB_CHARSET", "mysqlcharset", "utf8mb4")

	if mysqlhost == "" || mysqlport == "" || mysqldb == "" || mysqluser == "" {
		return errors.New("database configuration is incomplete")
	}

	connStr := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=%s",
		mysqluser,
		mysqlpass,
		mysqlhost,
		mysqlport,
		mysqldb,
		mysqlcharset,
	)
	if err := orm.RegisterDataBase("default", "mysql", connStr); err != nil {
		return fmt.Errorf("register database: %w", err)
	}
	return nil
}

func configValue(environmentKey, configKey, fallback string) string {
	if value, ok := os.LookupEnv(environmentKey); ok {
		return value
	}
	return web.AppConfig.DefaultString(configKey, fallback)
}
