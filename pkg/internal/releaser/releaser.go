/*
Copyright 2026 The Operator-SDK Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package releaser converts between the version-agnostic release.Releaser
// interface used by the Helm v4 APIs and the concrete v1 release type.
package releaser

import (
	"fmt"

	helmrelease "helm.sh/helm/v4/pkg/release"
	release "helm.sh/helm/v4/pkg/release/v1"
)

// ToV1 converts a release.Releaser into a v1 release. A nil Releaser yields
// a nil release and no error.
func ToV1(rel helmrelease.Releaser) (*release.Release, error) {
	switch r := rel.(type) {
	case *release.Release:
		return r, nil
	case release.Release:
		return &r, nil
	case nil:
		return nil, nil
	default:
		return nil, fmt.Errorf("unsupported release type: %T", rel)
	}
}

// ToV1List converts a list of release.Releaser into v1 releases.
func ToV1List(rels []helmrelease.Releaser) ([]*release.Release, error) {
	out := make([]*release.Release, 0, len(rels))
	for _, rel := range rels {
		r, err := ToV1(rel)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// FromV1List converts a list of v1 releases into release.Releaser.
func FromV1List(rels []*release.Release) []helmrelease.Releaser {
	out := make([]helmrelease.Releaser, 0, len(rels))
	for _, rel := range rels {
		out = append(out, rel)
	}
	return out
}
