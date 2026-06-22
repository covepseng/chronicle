package metadata

import "testing"

func TestGetYear(t *testing.T) {
	tests := []struct {
		name    string
		meta    ExifData
		isVideo bool
		want    string
	}{
		{"Image SubSec", ExifData{SubSecDateTimeOriginal: "2021:05:01 12:00:00"}, false, "2021"},
		{"Image Fallback", ExifData{CreateDate: "2019:01:01 10:00:00"}, false, "2019"},
		{"Video Creation", ExifData{CreationDate: "2022:10:10 00:00:00"}, true, "2022"},
		{"Invalid Year", ExifData{CreateDate: "0000:00:00 00:00:00"}, false, "Unknown"},
		{"Missing", ExifData{}, false, "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetYear(tt.meta, tt.isVideo); got != tt.want {
				t.Errorf("GetYear() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsVideo(t *testing.T) {
	if !IsVideo("video/quicktime", "file.mov") {
		t.Error("Expected true for video/quicktime")
	}
	if IsVideo("image/jpeg", "file.jpg") {
		t.Error("Expected false for image/jpeg")
	}
	if !IsVideo("", "file.MOV") {
		t.Error("Expected true for fallback .MOV")
	}
}
