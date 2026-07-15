package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/beego/beego/v2/server/web"
	"github.com/migege/milog/controllers"
	_ "github.com/migege/milog/plugins"
	_ "github.com/migege/milog/routers"
	"golang.org/x/crypto/bcrypt"
)

func init() {
	web.ErrorController(&controllers.ErrorController{})
	web.AddFuncMap("add", Add)
}

func configureSecurity() {
	if key := os.Getenv("MILOG_XSRF_KEY"); key != "" {
		if len(key) < 32 {
			panic(fmt.Errorf("MILOG_XSRF_KEY must be at least 32 bytes"))
		}
		web.BConfig.WebConfig.XSRFKey = key
	} else if web.BConfig.RunMode == "prod" {
		panic(fmt.Errorf("MILOG_XSRF_KEY must be set in prod mode"))
	}
	if web.BConfig.RunMode == "prod" {
		web.BConfig.WebConfig.EnableXSRF = true
	}
}

func main() {
	if len(os.Args) > 1 {
		if os.Args[1] != "hash-password" {
			panic(fmt.Errorf("unknown command %q", os.Args[1]))
		}
		if err := hashPassword(os.Stdin, os.Stdout); err != nil {
			panic(err)
		}
		return
	}
	configureSecurity()
	web.Run()
}

func hashPassword(input io.Reader, output io.Writer) error {
	reader := bufio.NewReader(io.LimitReader(input, 1025))
	password, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read password: %w", err)
	}
	password = strings.TrimSuffix(strings.TrimSuffix(password, "\n"), "\r")
	if len(password) < 12 {
		return errors.New("password must be at least 12 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	if _, err := fmt.Fprintln(output, string(hash)); err != nil {
		return fmt.Errorf("write password hash: %w", err)
	}
	return nil
}
