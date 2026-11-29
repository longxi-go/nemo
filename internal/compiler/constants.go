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
	"github.com/longxi-go/gosr/pkg/annotation/props"
	"github.com/longxi-go/gosr/pkg/codegen/generated"
	"github.com/longxi-go/gosr/tools/pkg/annotation"
)

// Compiler-owned names keep discovery, emission and output ownership aligned.
const (
	generatedFileName                                = "zz_nemo.gen.go"
	generatorID                  generated.Generator = "nemo"
	generatedHeader                                  = generated.Prefix + string(generatorID) + generated.Suffix
	annotationDependencyFileName                     = annotation.DependencyFileName
	configurationSchemaPackage                       = props.PackagePath
	configurationSchemaName                          = props.ConfigurationPropertiesName
	configurationPrefixAttribute                     = props.PrefixAttribute
	removedAnnotationPrefix                          = "+nemo:"
	removedIOCAnnotationPrefix                       = "+ioc:"
	environmentImportAlias                           = "gosr"
	environmentImportPath                            = "github.com/longxi-go/gosr/pkg/environment"
	bindingImportPath                                = "github.com/longxi-go/nemo/pkg/binding"
	propertyTag                                      = "property"
	skippedProperty                                  = "-"
	defaultTag                                       = "default"
	requiredTag                                      = "required"
)
