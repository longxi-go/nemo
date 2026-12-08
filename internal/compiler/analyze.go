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
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/longxi-go/gosr/tools/pkg/annotation"
	"github.com/longxi-go/gosr/tools/pkg/packageload"
	"github.com/longxi-go/nemo/pkg/maptypes"
)

const (
	goEnvCommand                              = "env"
	moduleCacheVariable                       = "GOMODCACHE"
	locateModuleCacheFormat                   = "locate module cache: %w"
	packageIsADependencyGenerateItInItsFormat = "package %s is a dependency; generate it in its owning module"
	packageNoGoFilesFormat                    = "package %s: no Go files"
	refusingOutputInsideModuleCacheFormat     = "refusing output inside module cache: %s"
)

// analyze separates syntax discovery from typed loading so missing or stale
// generated methods cannot prevent a package from generating its replacement.
func analyze(ctx context.Context, o Options) (analysis, error) {
	a := analysis{
		declarations: make(maptypes.StringMap[[]declaration]),
		owned:        make(maptypes.StringBoolMap),
		overlay:      make(maptypes.StringBytesMap),
	}
	// 1. Mask special output files before Go performs package discovery.
	var err error
	a.overlay, err = discoveryOverlay(ctx, o)
	if err != nil {
		return a, err
	}
	// 2. Discovery deliberately requests no type information: first-generation callers
	// can refer to methods that are provided only by the forthcoming overlay.
	config := loadConfig(ctx, o, a.overlay)
	config.Mode = packageload.MetadataMode
	initial, err := packageload.Load(config, roots(o)...)
	if err != nil {
		return a, err
	}
	sourceCompiler, err := annotation.NewSourceCompiler(ctx, annotation.SourceOptions{
		Builtins:         o.Builtins,
		Dir:              o.Dir,
		Overlay:          a.overlay,
		BuildFlags:       []string{readOnlyModuleFlag},
		RejectedPrefixes: []string{removedAnnotationPrefix, removedIOCAnnotationPrefix},
	})
	if err != nil {
		return a, err
	}
	// 3. Inspect complete selected packages before building signature-only overlays.
	for _, pkg := range initial {
		if len(pkg.GoFiles) == 0 {
			return a, fmt.Errorf(packageNoGoFilesFormat, pkg.PkgPath)
		}
		dir := filepath.Dir(pkg.GoFiles[0])
		generated := filepath.Join(dir, generatedFileName)
		_, owned, err := readGeneratedOutput(generated)
		if err != nil {
			return a, err
		}
		a.owned[pkg.PkgPath] = owned

		dependencyPath := filepath.Join(dir, annotationDependencyFileName)
		_, dependencyOwned, err := readGeneratedOutput(dependencyPath)
		if err != nil {
			return a, err
		}
		annotations := sourceCompiler.Scope()
		source, err := scanDeclarations(pkg.GoFiles, annotations)
		if err != nil {
			return a, err
		}
		a.declarations[pkg.PkgPath] = source.declarations
		// Existing owned output also selects a package for stale-output cleanup.
		if len(source.declarations) > 0 || a.owned[pkg.PkgPath] || dependencyOwned || len(annotations.Dependencies()) > 0 {
			// Generation belongs to the source module and must never mutate its cache.
			if pkg.Module != nil && !pkg.Module.Main {
				return a, fmt.Errorf(packageIsADependencyGenerateItInItsFormat, pkg.PkgPath)
			}
			cache, err := exec.CommandContext(ctx, goExecutable, goEnvCommand, moduleCacheVariable).Output()
			if err != nil {
				return a, fmt.Errorf(locateModuleCacheFormat, err)
			}
			relative, err := filepath.Rel(strings.TrimSpace(string(cache)), dir)
			if err != nil {
				return a, err
			}
			outsidePrefix := parentDirectory + string(filepath.Separator)
			if relative == currentDirectory ||
				(relative != parentDirectory && !strings.HasPrefix(relative, outsidePrefix)) {
				return a, fmt.Errorf(refusingOutputInsideModuleCacheFormat, dir)
			}

			if len(source.declarations) > 0 || a.owned[pkg.PkgPath] {
				a.overlay[generated] = bootstrapSource(pkg.Name, source)
			}
			dependency, err := annotationDependencyOutput(pkg, annotations, dependencyOwned)
			if err != nil {
				return a, err
			}
			if dependency != nil {
				a.annotationOutputs = append(a.annotationOutputs, *dependency)
			}
		}
	}
	// 4. Type-check authored code against the temporary signatures, then inspect
	// actual destinations hidden by discovery placeholders, including imports.
	a.packages, err = packageload.Load(loadConfig(ctx, o, a.overlay), roots(o)...)
	if err != nil {
		return a, err
	}
	if err = checkLoadedOutputs(a.packages, a.overlay); err != nil {
		return a, err
	}
	if err = packageErrors(a.packages); err != nil {
		return a, err
	}
	return a, nil
}
