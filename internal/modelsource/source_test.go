// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package modelsource

import (
	"slices"
	"testing"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
)

func TestIdentifiers(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		aliases []string
		want    []v1alpha1.Identifier
	}{
		{
			name:   "hugging face uses the repository ID",
			source: "hf://arnir0/Tiny-LLM",
			want:   []v1alpha1.Identifier{{Name: "arnir0/Tiny-LLM", OwnedBy: "arnir0"}},
		},
		{
			name:    "hugging face aliases keep the repository owner",
			source:  "hf://arnir0/Tiny-LLM",
			aliases: []string{"tiny", "tiny-latest"},
			want: []v1alpha1.Identifier{
				{Name: "tiny", OwnedBy: "arnir0"},
				{Name: "tiny-latest", OwnedBy: "arnir0"},
			},
		},
		{
			name:   "modelpack keeps the registry in the name and owner",
			source: "modelpack://ghcr.io/modelpack/tiny-qwen:latest",
			want: []v1alpha1.Identifier{{
				Name: "ghcr.io/modelpack/tiny-qwen:latest", OwnedBy: "ghcr.io",
			}},
		},
		{
			name:    "modelpack aliases keep the registry owner",
			source:  "modelpack://ghcr.io/modelpack/tiny-qwen:latest",
			aliases: []string{"tiny"},
			want:    []v1alpha1.Identifier{{Name: "tiny", OwnedBy: "ghcr.io"}},
		},
		{
			name:   "identifier without an organization owns itself",
			source: "hf://somemodel",
			want:   []v1alpha1.Identifier{{Name: "somemodel", OwnedBy: "somemodel"}},
		},
		{
			name:   "empty source without aliases yields no identifiers",
			source: "hf://",
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source, err := Parse(tt.source)
			if err != nil {
				t.Fatalf("Parse(): %v", err)
			}
			got := (Sources{Base: source}).Identifiers(tt.aliases)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Identifiers():\ngot:  %v\nwant: %v", got, tt.want)
			}
		})
	}
}

func TestParseArtifact(t *testing.T) {
	draft := "modelpack://ghcr.io/modelpack/tiny-draft:latest"
	artifact := &v1alpha1.ModelArtifact{
		Spec: v1alpha1.ModelArtifactSpec{
			Base:  "hf://arnir0/Tiny-LLM",
			Draft: &draft,
		},
	}

	sources, err := ParseArtifact(artifact)
	if err != nil {
		t.Fatalf("ParseArtifact(): %v", err)
	}
	if got := sources.Base.Identifier(); got.Name != "arnir0/Tiny-LLM" || got.OwnedBy != "arnir0" {
		t.Errorf("base identifier: %v", got)
	}
	if got := sources.Draft.Identifier(); got.Name != "ghcr.io/modelpack/tiny-draft:latest" || got.OwnedBy != "ghcr.io" {
		t.Errorf("draft identifier: %v", got)
	}
}

func TestParseArtifactNil(t *testing.T) {
	sources, err := ParseArtifact(nil)
	if err != nil {
		t.Fatalf("ParseArtifact(nil): %v", err)
	}
	if sources.Base != nil || sources.Draft != nil {
		t.Errorf("ParseArtifact(nil) = %+v, want zero Sources", sources)
	}
}

func TestResolveArtifact(t *testing.T) {
	artifact := &v1alpha1.ModelArtifact{
		Spec: v1alpha1.ModelArtifactSpec{Base: "hf://arnir0/Tiny-LLM"},
	}
	resolved, err := ResolveArtifact(artifact)
	if err != nil {
		t.Fatalf("ResolveArtifact(): %v", err)
	}
	if resolved.Artifact != artifact {
		t.Errorf("ResolveArtifact() artifact:\ngot:  %p\nwant: %p", resolved.Artifact, artifact)
	}
	if got := resolved.Sources.Base.Identifier(); got.Name != "arnir0/Tiny-LLM" {
		t.Errorf("ResolveArtifact() base identifier: %v", got)
	}
}

func TestResolveArtifactNil(t *testing.T) {
	resolved, err := ResolveArtifact(nil)
	if err != nil {
		t.Fatalf("ResolveArtifact(nil): %v", err)
	}
	if resolved != nil {
		t.Errorf("ResolveArtifact(nil) = %+v, want nil", resolved)
	}
}

func TestParseFallsBackToHuggingFace(t *testing.T) {
	source, err := Parse("pvc://claim/path")
	if err != nil {
		t.Fatalf("Parse(): %v", err)
	}
	want := v1alpha1.Identifier{Name: "claim/path", OwnedBy: "claim"}
	if got := source.Identifier(); got != want {
		t.Errorf("Identifier():\ngot:  %v\nwant: %v", got, want)
	}
}

func TestParseRejectsMissingScheme(t *testing.T) {
	if _, err := Parse("arnir0/Tiny-LLM"); err == nil {
		t.Fatal("Parse() expected an error for a missing scheme")
	}
}
