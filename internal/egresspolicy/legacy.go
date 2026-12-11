// Copyright 2026 The Agent Substrate Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package egresspolicy

import (
	"fmt"
	"slices"
	"strings"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	"go.ate.dev/substrate/api/ateapi/v1"
)

// UpgradePathHeaderReplacements moves stored field-5 prefixes into HTTP path effects.
// The source must have been decoded with unknown fields retained.
func UpgradePathHeaderReplacements(message proto.Message) (bool, error) {
	var rules []*ateapi.EgressRule
	switch value := message.(type) {
	case *ateapi.EgressPolicy:
		rules = value.GetRules()
	case *ateapi.EgressPolicyTemplate:
		rules = value.GetRules()
	case *ateapi.ActorTemplate:
		rules = value.GetGoldenEgressPolicy().GetRules()
	default:
		return false, nil
	}
	changed := false
	for i, rule := range rules {
		for _, effects := range []*ateapi.HttpRuleEffects{rule.GetHttp().GetEffects(), rule.GetHttps().GetEffects()} {
			updated, err := upgradeEffects(effects)
			if err != nil {
				return false, fmt.Errorf("rule %d: %w", i, err)
			}
			changed = changed || updated
		}
	}
	return changed, nil
}

func upgradeEffects(effects *ateapi.HttpRuleEffects) (bool, error) {
	for _, group := range effects.GetPathHeaderReplacements() {
		for i, header := range group.GetReplaceHeaders() {
			if len(header.ProtoReflect().GetUnknown()) != 0 {
				return false, fmt.Errorf("unsupported scoped credential header at index %d", i)
			}
		}
	}
	var defaults []*ateapi.CredentialHeader
	var groups []*ateapi.HttpPathHeaderReplacements
	changed := false
	for i, header := range effects.GetReplaceHeaders() {
		fields := header.ProtoReflect().GetUnknown()
		if len(fields) == 0 {
			if changed {
				defaults = append(defaults, header)
			}
			continue
		}
		number, kind, n := protowire.ConsumeTag(fields)
		if number != 5 || kind != protowire.BytesType || n < 0 {
			return false, fmt.Errorf("unsupported stored credential header at index %d", i)
		}
		prefix, size := protowire.ConsumeString(fields[n:])
		if size < 0 || size != len(fields)-n || len(prefix) > 1024 || ValidatePathPrefixFormat(prefix) != nil {
			return false, fmt.Errorf("invalid stored credential scope at index %d", i)
		}
		if !changed {
			defaults = slices.Clone(effects.ReplaceHeaders[:i])
			for _, group := range effects.PathHeaderReplacements {
				groups = append(groups, proto.CloneOf(group))
			}
			changed = true
		}
		index := slices.IndexFunc(groups, func(group *ateapi.HttpPathHeaderReplacements) bool { return group.GetPathPrefix() == prefix })
		if index < 0 {
			index = len(groups)
			groups = append(groups, &ateapi.HttpPathHeaderReplacements{PathPrefix: prefix})
		}
		group := groups[index]
		if slices.ContainsFunc(group.ReplaceHeaders, func(other *ateapi.CredentialHeader) bool {
			return strings.EqualFold(other.GetHeader(), header.GetHeader())
		}) {
			return false, fmt.Errorf("duplicate stored scoped header at index %d", i)
		}
		header = proto.CloneOf(header)
		header.ProtoReflect().SetUnknown(nil)
		group.ReplaceHeaders = append(group.ReplaceHeaders, header)
	}
	if changed {
		effects.ReplaceHeaders = defaults
		effects.PathHeaderReplacements = groups
	}
	return changed, nil
}
