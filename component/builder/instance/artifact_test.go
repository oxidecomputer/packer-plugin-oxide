// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package instance

import (
	"testing"

	registryimage "github.com/hashicorp/packer-plugin-sdk/packer/registry/image"
)

// TestArtifactStringer ensures the format of [Artifact.String] doesn't change
// unknowingly.
func TestArtifactStringer(t *testing.T) {
	artifact := &Artifact{
		ImageID:   "11111111-1111-1111-1111-111111111111",
		ImageName: "helios",
	}

	if got, want := artifact.String(), "helios (11111111-1111-1111-1111-111111111111)"; got != want {
		t.Errorf("String() = %q; want %q", got, want)
	}
}

// TestArtifactState ensures [Artifact.State] returns the correct built-in and
// extra state data.
func TestArtifactState(t *testing.T) {
	imageID := "11111111-1111-1111-1111-111111111111"
	sourceImageID := "22222222-2222-2222-2222-222222222222"

	artifact := &Artifact{
		ImageID:       imageID,
		SourceImageID: sourceImageID,
		StateData: map[string]any{
			"build_number": 42,
		},
	}

	// Validate extra state.
	if got, want := artifact.State("build_number"), 42; got != want {
		t.Errorf(`State("build_number") = %#v; want %d`, got, want)
	}

	// Validate built-in state.
	value := artifact.State(registryimage.ArtifactStateURI)
	image, ok := value.(*registryimage.Image)
	if !ok || image == nil {
		t.Fatalf(
			"State(%q) = %#v; want non-nil *image.Image",
			registryimage.ArtifactStateURI,
			value,
		)
	}
	if got, want := image.ProviderName, "oxide"; got != want {
		t.Errorf("registry image provider = %q; want %q", got, want)
	}
	if got, want := image.ImageID, imageID; got != want {
		t.Errorf("registry image ID = %q; want %q", got, want)
	}
	if got, want := image.SourceImageID, sourceImageID; got != want {
		t.Errorf("registry source image ID = %q; want %q", got, want)
	}
}
