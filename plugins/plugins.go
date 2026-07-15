package plugins

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/beego/beego/v2/server/web"
)

var (
	plugindir string
)

func init() {
	plugindir = web.AppConfig.DefaultString("plugindir", "")
	if err := LoadPlugins(plugindir); err != nil {
		log.Printf("load plugins: %v", err)
	}
}

func getPython() string {
	return web.AppConfig.DefaultString("python", "")
}

func RunModule(module, hook string, v interface{}) error {
	py := getPython()
	if py == "" {
		return errors.New("Python is missing")
	}
	payload, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode plugin payload: %w", err)
	}

	const script = `
import importlib
import json
import sys

plugin = importlib.import_module(sys.argv[1])
callback = getattr(plugin, sys.argv[2])
print(callback(json.load(sys.stdin)))
`
	cmd := exec.Command(py, "-c", script, module, hook)
	cmd.Stdin = bytes.NewReader(payload)
	out, err := cmd.Output()
	if err != nil {
		log.Printf("cmd run error: %s", cmd.String())
		return err
	}

	if strings.TrimSpace(string(out)) != "0" {
		return fmt.Errorf("%s.%s() returns %s", module, hook, strings.TrimSpace(string(out)))
	}

	return nil
}

func LoadPlugins(plugindir string) error {
	info, err := os.Stat(plugindir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect plugin directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("plugin path %q is not a directory", plugindir)
	}

	py := getPython()
	if py == "" {
		return errors.New("Python is missing")
	}
	return filepath.Walk(plugindir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}

		if !strings.HasSuffix(info.Name(), ".py") {
			log.Println("only python supported at present")
			return nil
		}

		module := strings.Split(info.Name(), ".")[0]

		const registerScript = `
import importlib
import json
import sys

print(json.dumps(importlib.import_module(sys.argv[1]).register()))
`
		cmd := exec.Command(py, "-c", registerScript, module)
		log.Printf("cmd: %s", cmd.String())
		pythonPath := os.Getenv("PYTHONPATH")
		if pythonPath == "" {
			pythonPath = plugindir
		} else {
			pythonPath += string(os.PathListSeparator) + plugindir
		}
		cmd.Env = append(os.Environ(), "PYTHONPATH="+pythonPath)

		out, err := cmd.Output()
		if err != nil {
			log.Printf("register plugin: %s, %s", path, err)
			return nil
		} else {
			log.Printf("register plugin: %s, succeeded", path)
		}

		var hooks []string
		if err := json.Unmarshal(out, &hooks); err != nil {
			return fmt.Errorf("decode hooks from %s: %w", path, err)
		}
		for _, hook := range hooks {
			Hooks.AddHook(hook, module)
		}

		return nil
	})
}
