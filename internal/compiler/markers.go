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

package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"

	core "github.com/longxi-go/gosr/pkg/annotation"
	gosr "github.com/longxi-go/gosr/pkg/environment"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

const (
	configMustBeAStructFormat             = "%s: config %s must be a struct"
	genericOrAliasConfigUnsupportedFormat = "%s: generic or alias config %s unsupported"
	invalidConfigPrefixFormat             = "%s: invalid config prefix"
	configMustBePackageLevelFormat        = "%s: ConfigurationProperties requires a package-level struct"
)

type scannedSource struct {
	declarations []declaration
	names        []string
}

func scanDeclarations(files []string, compiler *annotation.SourceCompiler) (scannedSource, error) {
	// 1. Parse authored files only; stale generated declarations cannot contribute metadata.
	var source scannedSource
	for _, path := range files {
		if isGeneratedFileName(filepath.Base(path)) {
			continue
		}
		fs := token.NewFileSet()
		input, err := parser.ParseFile(fs, path, nil, parser.ParseComments)
		if err != nil {
			return source, err
		}
		file, err := compiler.File(fs, input)
		if err != nil {
			return source, err
		}
		// 2. Parse every comment group so invalid sites and unrelated schema errors
		// are diagnosed before selecting the canonical configuration schema.
		targets := annotationTargets(input)
		for _, comments := range input.Comments {
			usages, err := file.Parse(comments, targets[comments])
			if err != nil {
				return source, err
			}
			for _, usage := range usages {
				if usage.Definition != (core.Identity{
					PackagePath: configurationSchemaPackage,
					Name:        configurationSchemaName,
				}) {
					continue
				}
				declarations, err := configurationDeclarations(input, comments, usage)
				if err != nil {
					return source, err
				}
				source.declarations = append(source.declarations, declarations...)
			}
		}
		// 3. Reserve package-level authored names before allocating generated symbols.
		source.names = append(source.names, sourceNames(input)...)
	}
	return source, nil
}

// configurationDeclarations accepts only package-level type specs attached to
// the exact parsed comment group; function-local structs cannot receive methods.
func configurationDeclarations(file *ast.File, comments *ast.CommentGroup, usage core.Usage) ([]declaration, error) {
	var declarations []declaration
	for _, node := range file.Decls {
		gen, ok := node.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			candidate := spec.(*ast.TypeSpec)
			if annotation.TypeComments(gen, candidate) != comments {
				continue
			}
			selected, err := configurationDeclaration(candidate, usage)
			if err != nil {
				return nil, err
			}
			declarations = append(declarations, selected)
		}
	}
	if len(declarations) == 0 {
		return nil, fmt.Errorf(configMustBePackageLevelFormat, usage.Position)
	}
	return declarations, nil
}

func configurationDeclaration(selected *ast.TypeSpec, usage core.Usage) (declaration, error) {
	// Generated receivers require an ordinary non-generic named struct declaration.
	if selected.TypeParams != nil || selected.Assign.IsValid() {
		return declaration{}, fmt.Errorf(genericOrAliasConfigUnsupportedFormat, usage.Position, selected.Name)
	}
	if _, ok := selected.Type.(*ast.StructType); !ok {
		return declaration{}, fmt.Errorf(configMustBeAStructFormat, usage.Position, selected.Name)
	}
	var prefix string
	for _, attr := range usage.Attributes {
		if attr.Name == configurationPrefixAttribute {
			prefix, _ = attr.Value.Scalar()
		}
	}
	if prefix != "" {
		if err := gosr.ValidateKey(prefix); err != nil {
			return declaration{}, fmt.Errorf(invalidConfigPrefixFormat, usage.Position)
		}
	}
	return declaration{
		name:   selected.Name.Name,
		prefix: prefix,
	}, nil
}

// sourceNames collects declarations that can collide with generated package names.
// Receiver methods belong to their receiver type method set, not the package namespace.
func sourceNames(file *ast.File) []string {
	var names []string
	for _, node := range file.Decls {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Recv == nil {
				names = append(names, node.Name.Name)
			}
		case *ast.GenDecl:
			for _, spec := range node.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					names = append(names, spec.Name.Name)
				case *ast.ValueSpec:
					for _, name := range spec.Names {
						names = append(names, name.Name)
					}
				}
			}
		}
	}
	return names
}

func isGeneratedFileName(name string) bool {
	return name == generatedFileName || name == annotationDependencyFileName
}
