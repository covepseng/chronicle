package metadata

import (
	"encoding/json"
	"os/exec"
	"strings"
)

// ExifData represents the JSON output from exiftool.
type ExifData struct {
	SourceFile             string `json:"SourceFile"`
	SubSecDateTimeOriginal string `json:"SubSecDateTimeOriginal"`
	DateTimeOriginal       string `json:"DateTimeOriginal"`
	CreateDate             string `json:"CreateDate"`
	CreationDate           string `json:"CreationDate"`
	MediaCreateDate        string `json:"MediaCreateDate"`
	TrackCreateDate        string `json:"TrackCreateDate"`
	PhotoIdentifier        string `json:"PhotoIdentifier"`
	ContentIdentifier      string `json:"ContentIdentifier"`
	MIMEType               string `json:"MIMEType"`
}

// ExtractDir runs exiftool on a directory and parses the metadata.
func ExtractDir(dir string) ([]ExifData, error) {
	args := []string{
		"-json",
		"-SubSecDateTimeOriginal",
		"-DateTimeOriginal",
		"-CreateDate",
		"-CreationDate",
		"-MediaCreateDate",
		"-TrackCreateDate",
		"-PhotoIdentifier",
		"-ContentIdentifier",
		"-MIMEType",
		dir,
	}
	cmd := exec.Command("exiftool", args...)
	out, err := cmd.Output()

	// exiftool returns non-zero if it encounters files it can't parse, but still returns valid JSON for others.
	if err != nil && len(out) == 0 {
		return nil, err
	}

	var data []ExifData
	if len(out) > 0 {
		if err := json.Unmarshal(out, &data); err != nil {
			return nil, err
		}
	}
	return data, nil
}

// GetYear extracts the 4-digit year from the available Exif dates.
func GetYear(meta ExifData, isVideo bool) string {
	var dates []string
	if isVideo {
		dates = []string{meta.CreationDate, meta.MediaCreateDate, meta.TrackCreateDate, meta.CreateDate}
	} else {
		dates = []string{meta.SubSecDateTimeOriginal, meta.DateTimeOriginal, meta.CreateDate}
	}

	for _, d := range dates {
		d = strings.TrimSpace(d)
		if len(d) >= 4 {
			year := d[:4]
			if year >= "1900" && year <= "2100" {
				return year
			}
		}
	}
	return "Unknown"
}

// IsVideo detects if the MIMEType corresponds to a video file.
func IsVideo(mime string, path string) bool {
	if strings.HasPrefix(mime, "video/") {
		return true
	}
	// Fallback based on extension if MIMEType is missing
	ext := strings.ToLower(path)
	return strings.HasSuffix(ext, ".mov") || strings.HasSuffix(ext, ".mp4") || strings.HasSuffix(ext, ".m4v") || strings.HasSuffix(ext, ".avi")
}
