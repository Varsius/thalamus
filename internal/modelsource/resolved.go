// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package modelsource

import (
	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
)

// ResolvedArtifact pairs an artifact with its parsed weight sources.
type ResolvedArtifact struct {
	Artifact *v1alpha1.ModelArtifact
	Sources  Sources
}

// ResolveArtifact parses an artifact's base and optional draft sources.
func ResolveArtifact(artifact *v1alpha1.ModelArtifact) (*ResolvedArtifact, error) {
	if artifact == nil {
		return nil, nil
	}
	sources, err := ParseArtifact(artifact)
	if err != nil {
		return nil, err
	}
	return &ResolvedArtifact{Artifact: artifact, Sources: sources}, nil
}
