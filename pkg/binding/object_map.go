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

package binding

import (
	"context"
	"sort"
	"strings"

	gosr "github.com/longxi-go/gosr/pkg/environment"
	"github.com/longxi-go/nemo/internal/admission"
	"github.com/longxi-go/nemo/internal/propertypath"
	"github.com/longxi-go/nemo/pkg/limits"
	"github.com/longxi-go/nemo/pkg/maptypes"
)

// MapObjects reads an exact object first, retaining literal map member names.
// Otherwise flat descendants are grouped at their first dot. Flat addresses
// cannot recover dots that belonged to an original map key before normalization.
// r must be non-nil and key is the collection address. required rejects only
// absence; a present empty object yields a non-nil empty map. Pin r for related reads.
func MapObjects(r gosr.PropertyResolver, key string, required bool) (maptypes.StringMap[ObjectInput], error) {
	if r == nil {
		return nil, &gosr.Error{
			Code: gosr.InvalidState,
		}
	}
	property, found, err := r.Lookup(key)
	if err != nil {
		return nil, err
	}
	if found {
		return exactObjectMap(r, key, property)
	}
	return flatObjectMap(r, key, required)
}

func exactObjectMap(r gosr.PropertyResolver, key string, property gosr.Property) (maptypes.StringMap[ObjectInput], error) {
	if property.Value.Kind() != gosr.ObjectKind {
		return nil, objectFailure(key, property.Origin)
	}
	if err := admitComposite(key, property); err != nil {
		return nil, err
	}
	fields := property.Value.Fields()
	members := make([]string, 0, len(fields))
	for member := range fields {
		members = append(members, member)
	}
	sort.Strings(members)
	out := make(maptypes.StringMap[ObjectInput], len(fields))
	for _, member := range members {
		// Each element has a separate resolver, so its map key need not become an address.
		input, err := newObjectInput(r, objectElement{
			prefix:    key,
			value:     fields[member],
			sourceKey: key,
			origin:    property.Origin,
			path:      member,
		})
		if err != nil {
			return nil, err
		}
		out[member] = input
	}
	return out, nil
}

func flatObjectMap(r gosr.PropertyResolver, key string, required bool) (maptypes.StringMap[ObjectInput], error) {
	// 1. Bound and group matching addresses while preserving their provenance.
	// The first relative segment selects the element; no numeric index is inferred.
	groups := make(maptypes.StringMap[maptypes.PropertyMap])
	keys := r.Keys()
	if err := limits.Check(limits.Properties, int64(len(keys)), int64(limits.DefaultProperties)); err != nil {
		return nil, err
	}
	budget := admission.New(context.Background(), limits.Default(), false)
	for _, address := range keys {
		relative, descendant := strings.CutPrefix(address, key+propertypath.Separator)
		if !descendant {
			continue
		}
		member, _, _ := strings.Cut(relative, propertypath.Separator)
		value, exists, err := r.Lookup(address)
		if err != nil {
			return nil, err
		}
		if !exists {
			continue
		}
		if err := budget.Property(address, value.Value); err != nil {
			return nil, err
		}
		if groups[member] == nil {
			groups[member] = make(maptypes.PropertyMap)
		}
		groups[member][address] = value
	}
	// 2. Distinguish an absent optional collection from a present collection.
	if len(groups) == 0 {
		if required {
			return nil, &gosr.Error{
				Code: gosr.MissingProperty,
				Key:  key,
			}
		}
		return nil, nil
	}
	// 3. Give each element an isolated binding view. Resolve still delegates
	// absolute references to the enclosing resolver.
	out := make(maptypes.StringMap[ObjectInput], len(groups))
	for member, properties := range groups {
		prefix := Join(key, member)
		if exact, exists := properties[prefix]; exists && exact.Value.Kind() != gosr.ObjectKind {
			return nil, objectFailure(prefix, exact.Origin)
		}
		view := elementResolver{
			base:       r,
			properties: properties,
		}
		scoped, err := Nested(view, prefix, true)
		if err != nil {
			return nil, err
		}
		out[member] = ObjectInput{
			Resolver: scoped,
			Prefix:   prefix,
			path:     []string{member},
		}
	}
	return out, nil
}
