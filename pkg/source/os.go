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

package source

import (
	"context"
	"os"
	"strconv"
	"strings"

	gosr "github.com/longxi-go/gosr/pkg/environment"
	"github.com/longxi-go/nemo/internal/propertypath"
	"github.com/longxi-go/nemo/pkg/maptypes"
)

const (
	osEnvironmentResource      = "os.Environ"
	osAssignmentSeparator      = "="
	osPropertySegmentSeparator = "_"
	invalidOSPrefixCharacters  = osAssignmentSeparator + "\x00"
	invalidOSEntryMessage      = "invalid or conflicting process environment name"
)

type osProvider struct {
	name   string
	prefix string
}

// NewOS snapshots os.Environ on each Fetch. Prefix matching is case-sensitive;
// matching names lose the prefix, become lowercase, and replace every underscore
// with a dot. Values stay strings, including empty strings. Aliases are errors.
// An empty prefix includes all named entries. Unnamed entries, including Windows
// drive-directory pseudo-variables, are excluded before prefix matching.
// name identifies the source in provenance. prefix is stripped before key
// normalization. Fetch does not expand placeholders; later Environment resolution
// applies its own rules. Entry diagnostics omit potentially secret values.
func NewOS(name, prefix string) (Provider, error) {
	if err := validName(name); err != nil {
		return nil, err
	}
	if strings.ContainsAny(prefix, invalidOSPrefixCharacters) {
		return nil, failure(name, osEnvironmentResource, nil)
	}
	return osProvider{
		name:   name,
		prefix: prefix,
	}, nil
}

func (p osProvider) Fetch(ctx context.Context) (gosr.PropertySource, error) {
	if err := ctx.Err(); err != nil {
		return nil, failure(p.name, osEnvironmentResource, err)
	}
	values, err := p.properties(os.Environ())
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, failure(p.name, osEnvironmentResource, err)
	}
	return NewProperties(p.name, values)
}

func (p osProvider) properties(entries []string) (maptypes.PropertyMap, error) {
	values := make(maptypes.PropertyMap)
	// 1. Select ordinary prefixed entries before normalizing their names.
	for _, entry := range entries {
		name, value, ok := strings.Cut(entry, osAssignmentSeparator)
		// Windows drive-directory entries start with '=' and have no ordinary
		// variable name. Skip them before prefix matching or key validation.
		if !ok || name == "" {
			continue
		}
		key, matched := strings.CutPrefix(name, p.prefix)
		if !matched {
			continue
		}
		// 2. Normalize to exact property addresses and reject aliases instead of
		// letting process-environment enumeration order select a winner.
		key = strings.ToLower(key)
		key = strings.ReplaceAll(key, osPropertySegmentSeparator, propertypath.Separator)
		if err := gosr.ValidateKey(key); err != nil {
			return nil, p.entryFailure(name, key, err)
		}
		if _, exists := values[key]; exists {
			return nil, p.entryFailure(name, key, nil)
		}
		values[key] = gosr.Property{
			Value: gosr.String(value),
			Origin: gosr.Origin{
				Source:   p.name,
				Resource: osEnvironmentResource,
				Key:      key,
			},
		}
	}
	return values, nil
}

func (p osProvider) entryFailure(name, key string, cause error) error {
	return &gosr.Error{
		Code: gosr.SourceFailed,
		// Quote the original name to keep whitespace and control characters
		// diagnosable without printing the assignment's potentially secret value.
		Key: strconv.Quote(name),
		Origin: gosr.Origin{
			Source:   p.name,
			Resource: osEnvironmentResource,
			Key:      key,
		},
		Message: invalidOSEntryMessage,
		Cause:   cause,
	}
}
