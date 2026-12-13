package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

func main() {
	if err := check(os.Getenv("npm_new_version")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func check(version string) error {
	parts := regexp.MustCompile(`^(0|[1-9][0-9]*)\.[0-9]+\.[0-9]+$`).FindStringSubmatch(version)
	if parts == nil {
		return fmt.Errorf("expected a stable release version, got %q", version)
	}
	const repo = "github.com/chill-institute/chill-contracts"
	module := repo
	if parts[1] != "0" && parts[1] != "1" {
		module += "/v" + parts[1]
	}
	actual, err := goList("-m")
	if err != nil {
		return err
	}
	if actual != module {
		return fmt.Errorf("release %s requires module %s, go.mod declares %s", version, module, actual)
	}

	prefix := module + "/gen/go"
	data, err := os.ReadFile("buf.gen.yaml")
	if err != nil {
		return err
	}
	var config struct {
		Managed struct {
			Override []struct {
				Option string `yaml:"file_option"`
				Value  string
			}
		}
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("read buf.gen.yaml: %w", err)
	}
	found := false
	for _, rule := range config.Managed.Override {
		if rule.Option == "go_package_prefix" {
			if rule.Value != prefix {
				return fmt.Errorf("buf.gen.yaml: go_package_prefix %q must be %q", rule.Value, prefix)
			}
			found = true
		}
	}
	if !found {
		return fmt.Errorf("buf.gen.yaml: missing go_package_prefix")
	}

	imports, err := goList("-f", `{{join .Imports "\n"}}`, "./gen/go/...")
	if err != nil {
		return fmt.Errorf("list generated imports: %w", err)
	}
	found = false
	for _, path := range strings.Fields(imports) {
		if strings.HasPrefix(path, repo+"/") {
			if !strings.HasPrefix(path, prefix+"/") {
				return fmt.Errorf("generated import %q must start with %s/", path, prefix)
			}
			found = true
		}
	}
	if !found {
		return fmt.Errorf("no generated imports under %s/", prefix)
	}
	return nil
}

func goList(args ...string) (string, error) {
	cmd := exec.Command("go", append([]string{"list"}, args...)...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
