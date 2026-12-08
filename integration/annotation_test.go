// Copyright © 2026-present the longxi-go/nemo authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/longxi-go/nemo/pkg/codegen"
)

func TestSourceAnnotationsPreserveRootDeepAndFieldTags(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), consumerModule(t, "consumer"))
	write(t, filepath.Join(dir, "config.go"), read(t, "testdata/source-annotations/config.go.tmpl"))
	command(t, dir, "go", "mod", "tidy")
	options := codegen.Options{
		Dir: dir,
	}
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "config_test.go"), read(t, "testdata/source-annotations/runtime_test.go.tmpl"))
	command(t, dir, "go", "mod", "tidy")
	command(t, dir, "go", "test", "./...")
	options.Check = true
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
}

func TestSourceAnnotationsValidateForeignSchemasAndFreshness(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), consumerModule(t, "consumer"))
	if err := os.Mkdir(filepath.Join(dir, "schema"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "schema/defs.go"), read(t, "testdata/source-annotations/defs.go.tmpl"))
	write(t, filepath.Join(dir, "config.go"), read(t, "testdata/source-annotations/custom.go.tmpl"))
	command(t, dir, "go", "mod", "tidy")
	options := codegen.Options{
		Dir: dir,
	}
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	dependencyPath := filepath.Join(dir, "zz_annotations.import.gen.go")
	first := read(t, dependencyPath)
	if strings.Contains(command(t, dir, "go", "list", "-deps", "."), "consumer/schema") {
		t.Fatal("normal runtime build imported comment-only schema package")
	}
	command(t, dir, "go", "mod", "tidy")
	if !strings.Contains(first, `"consumer/schema"`) || !strings.Contains(first, "//go:build annotation_dependencies") {
		t.Fatalf("missing retained comment-only dependency: %s", first)
	}
	options.Check = true
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	schema := filepath.Join(dir, "schema/defs.go")
	original := read(t, schema)
	write(t, schema, strings.ReplaceAll(original, "default=stable", "default=changed"))
	if _, err := codegen.Run(context.Background(), options); err == nil {
		t.Fatal("changed schema accepted by freshness check")
	}
	if read(t, dependencyPath) != first {
		t.Fatal("check wrote annotation dependency input")
	}
	options.Check = false
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if read(t, dependencyPath) == first {
		t.Fatal("schema change did not refresh dependency input")
	}
	write(t, schema, strings.ReplaceAll(original, "name=label", "name=renamed,optional=true"))
	if _, err := codegen.Run(context.Background(), options); err == nil || !strings.Contains(err.Error(), "unknown attribute") {
		t.Fatalf("invalid foreign annotation was ignored: %v", err)
	}
	write(t, schema, original)
	write(t, filepath.Join(dir, "other.go"), "package consumer\n// +at:custom:audit.Audited:label=other\ntype Other struct{}\n")
	if _, err := codegen.Run(context.Background(), options); err == nil {
		t.Fatal("annotation import escaped its source file scope")
	}
	if err := os.Remove(filepath.Join(dir, "other.go")); err != nil {
		t.Fatal(err)
	}
	authored := read(t, filepath.Join(dir, "config.go"))
	authored = strings.ReplaceAll(authored, "// +annotation:import:alias=audit,path=\"consumer/schema\"\n", "")
	authored = strings.ReplaceAll(authored, "// +at:custom:audit.Audited:label=service\n", "")
	authored = strings.ReplaceAll(authored, "// +at:props:ConfigurationProperties:prefix=app\n", "")
	write(t, filepath.Join(dir, "config.go"), authored)
	options.Check = true
	if _, err := codegen.Run(context.Background(), options); err == nil {
		t.Fatal("obsolete dependency input accepted by check")
	}
	options.Check = false
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(read(t, dependencyPath), "consumer/schema") {
		t.Fatal("removed annotation retained schema dependency")
	}
}

func TestSourceAnnotationsRejectInvalidUsages(t *testing.T) {
	for _, scenario := range []struct {
		name, source, message string
	}{
		{
			"removed spelling",
			"package fixture\n// +nemo:config:prefix=app\ntype Config struct{}\n",
			"nemo",
		},
		{
			"removed foreign spelling",
			"package fixture\n// +at:props:ConfigurationProperties:prefix=app\n// +ioc:component\ntype Config struct{}\n",
			"ioc",
		},
		{
			"package",
			"// +at:props:ConfigurationProperties:prefix=app\npackage fixture\n",
			"target",
		},
		{
			"method",
			"package fixture\ntype Config struct{}\n// +at:props:ConfigurationProperties:prefix=app\nfunc (*Config) Configure() {}\n",
			"target",
		},
		{
			"namespace",
			"package fixture\n// +at:unknown:ConfigurationProperties:prefix=app\ntype Config struct{}\n",
			"unknown",
		},
		{
			"missing prefix",
			"package fixture\n// +at:props:ConfigurationProperties\ntype Config struct{}\n",
			"required attribute",
		},
		{
			"unknown attribute",
			"package fixture\n// +at:props:ConfigurationProperties:prefix=app,unknown=x\ntype Config struct{}\n",
			"unknown attribute",
		},
		{
			"unknown definition",
			"package fixture\n// +at:props:Missing:prefix=app\ntype Config struct{}\n",
			"Missing",
		},
		{
			"function",
			"package fixture\n// +at:props:ConfigurationProperties:prefix=app\nfunc Configure() {}\n",
			"target",
		},
		{
			"field",
			"package fixture\ntype Config struct {\n// +at:props:ConfigurationProperties:prefix=app\nValue int\n}\n",
			"target",
		},
		{
			"local struct",
			"package fixture\nfunc Configure() {\n// +at:props:ConfigurationProperties:prefix=app\ntype Config struct{}\n}\n",
			"package-level",
		},
		{
			"trailing",
			"package fixture\ntype Config struct{} // +at:props:ConfigurationProperties:prefix=app\n",
			"target",
		},
		{
			"foreign target",
			"package fixture\ntype Config struct {\n// +at:ioc:Bean\nValue int\n}\n",
			"target",
		},
		{
			"foreign attribute",
			"package fixture\n// +at:ioc:Component:unknown=x\ntype Config struct{}\n",
			"unknown attribute",
		},
		{
			"canonical duplicate",
			"package fixture\n// +at:props:ConfigurationProperties:prefix=app\n// +at:props:github.com/longxi-go/gosr/pkg/annotation/props.ConfigurationProperties:prefix=app\ntype Config struct{}\n",
			"duplicate annotation",
		},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "go.mod"), consumerModule(t, "fixture"))
			write(t, filepath.Join(dir, "config.go"), strings.Replace(scenario.source, "package fixture\n", "package fixture\nimport _ \"github.com/longxi-go/nemo/pkg/binding\"\n", 1))
			command(t, dir, "go", "mod", "tidy")
			_, err := codegen.Run(context.Background(), codegen.Options{
				Dir: dir,
			})
			if err == nil || !strings.Contains(err.Error(), scenario.message) {
				t.Fatalf("invalid annotation error = %v, want %s", err, scenario.message)
			}
			if _, err := os.Stat(filepath.Join(dir, "zz_nemo.gen.go")); !os.IsNotExist(err) {
				t.Fatal("invalid annotation wrote output")
			}
		})
	}
}

func TestSourceAnnotationsSamePackageBootstrapAndFreshness(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), consumerModule(t, "consumer"))
	source := filepath.Join(dir, "config.go")
	write(t, source, read(t, "testdata/source-annotations/self.go.tmpl"))
	command(t, dir, "go", "mod", "tidy")
	options := codegen.Options{
		Dir: dir,
	}
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	dependency := filepath.Join(dir, "zz_annotations.import.gen.go")
	if strings.Contains(read(t, dependency), `_ "consumer"`) {
		t.Fatal("same-package schema generated a self import")
	}
	options.Check = true
	if _, err := codegen.Run(context.Background(), options); err != nil {
		t.Fatal(err)
	}
	command(t, dir, "go", "test", "./...")
	original := read(t, source)
	write(t, source, strings.ReplaceAll(original, `return new(Config).BindProperties(resolver, "app")`, `return missing(resolver)`))
	if _, err := codegen.Run(context.Background(), options); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("unrelated type error was hidden: %v", err)
	}
	write(t, source, original+"\nvar broken int = \"wrong\"\n")
	if _, err := codegen.Run(context.Background(), options); err == nil || !strings.Contains(err.Error(), "wrong") {
		t.Fatalf("unrelated variable type error was hidden: %v", err)
	}
}
