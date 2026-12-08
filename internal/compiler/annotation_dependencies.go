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
	"path/filepath"

	"github.com/longxi-go/gosr/pkg/codegen/artifact"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
	"golang.org/x/tools/go/packages"
)

// The full package scan produces the same retention input as other consumers of
// the shared compiler. Domain output never rewrites its ownership or fingerprint.
func annotationDependencyOutput(pkg *packages.Package, compiler *annotation.SourceCompiler, owned bool) (*output, error) {
	// An existing retention file must still be emitted when its import set becomes
	// empty; returning nil here would leave stale annotation dependencies behind.
	if len(compiler.DependencyImports(pkg.PkgPath)) == 0 && !owned {
		return nil, nil
	}
	content, err := compiler.DependencySourceFor(annotation.DependencyOptions{
		PackageName: pkg.Name,
		PackagePath: pkg.PkgPath,
	})
	if err != nil {
		return nil, err
	}
	path := filepath.Join(filepath.Dir(pkg.GoFiles[0]), annotationDependencyFileName)
	return &output{
		file: File{
			Path:    path,
			Package: pkg.PkgPath,
		},
		File: artifact.File{
			Path:    path,
			Content: content,
			Kind:    artifact.Go,
		},
	}, nil
}
