package processor

import (
	"testing"
)

func TestBasename(t *testing.T) {
	if got := getBasename("IMG_1234.HEIC"); got != "IMG_1234" {
		t.Errorf("Expected IMG_1234, got %s", got)
	}
	if got := getBasename("/path/to/Video.mov"); got != "Video" {
		t.Errorf("Expected Video, got %s", got)
	}
}
