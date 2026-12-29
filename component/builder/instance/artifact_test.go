// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package instance

import (
	"testing"

	registryimage "github.com/hashicorp/packer-plugin-sdk/packer/registry/image"
)

func TestArtifactIdentity(t *testing.T) {
	artifact := &Artifact{
		ImageID:       "built-image-id",
		ImageName:     "service-image",
		SourceImageID: "source-image-id",
	}

	if got, want := artifact.Id(), "built-image-id"; got != want {
		t.Errorf("Id() = %q; want %q", got, want)
	}
	if got, want := artifact.String(), "service-image (built-image-id)"; got != want {
		t.Errorf("String() = %q; want %q", got, want)
	}
}

func TestArtifactState(t *testing.T) {
	tests := []struct {
		name  string
		state map[string]any
		key   string
		want  any
	}{
		{
			name:  "present key",
			state: map[string]any{"build_number": 42},
			key:   "build_number",
			want:  42,
		},
		{
			name:  "missing key",
			state: map[string]any{"build_number": 42},
			key:   "missing",
		},
		{
			name: "nil state",
			key:  "build_number",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			artifact := &Artifact{StateData: test.state}
			if got := artifact.State(test.key); got != test.want {
				t.Errorf("State(%q) = %#v; want %#v", test.key, got, test.want)
			}
		})
	}
}

func TestArtifactRegistryImage(t *testing.T) {
	artifact := &Artifact{
		ImageID:       "built-image-id",
		ImageName:     "service-image",
		SourceImageID: "source-image-id",
		StateData:     map[string]any{registryimage.ArtifactStateURI: "stored value"},
	}

	value := artifact.State(registryimage.ArtifactStateURI)
	image, ok := value.(*registryimage.Image)
	if !ok || image == nil {
		t.Fatalf("State(%q) = %#v; want non-nil *image.Image", registryimage.ArtifactStateURI, value)
	}
	if err := image.Validate(); err != nil {
		t.Fatalf("registry image is invalid: %v", err)
	}
	if got, want := image.ProviderName, "oxide"; got != want {
		t.Errorf("registry image provider = %q; want %q", got, want)
	}
	if got, want := image.ImageID, "built-image-id"; got != want {
		t.Errorf("registry image ID = %q; want %q", got, want)
	}
	if got, want := image.SourceImageID, "source-image-id"; got != want {
		t.Errorf("registry source image ID = %q; want %q", got, want)
	}
}
