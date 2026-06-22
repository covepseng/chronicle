package processor

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"chronicle/internal/config"
	"chronicle/internal/fs"
	"chronicle/internal/index"
	"chronicle/internal/metadata"
	"chronicle/internal/stats"
)

type Asset struct {
	Path        string
	Meta        metadata.ExifData
	IsVideo     bool
	IsLivePhoto bool
}

// ProcessDirectory extracts metadata for a directory and processes all assets.
func ProcessDirectory(dir string, cfg config.Config, idx *index.Index, st *stats.Stats) {
	exifList, err := metadata.ExtractDir(dir)
	if err != nil {
		slog.Warn("Directory extraction warning", slog.String("dir", dir), slog.String("error", err.Error()))
		// Continuiamo, alcune estrazioni potrebbero comunque aver prodotto risultati validi JSON
	}

	var images []*Asset
	var videos []*Asset

	// 1. Classificazione base
	for _, meta := range exifList {
		st.AddProcessed(1)
		asset := &Asset{
			Path:    meta.SourceFile,
			Meta:    meta,
			IsVideo: metadata.IsVideo(meta.MIMEType, meta.SourceFile),
		}
		if asset.IsVideo {
			videos = append(videos, asset)
		} else {
			images = append(images, asset)
		}
	}

	// 2. Identificazione Live Photos
	for _, v := range videos {
		isLive := false
		vBase := getBasename(v.Path)
		for _, img := range images {
			if v.Meta.ContentIdentifier != "" && v.Meta.ContentIdentifier == img.Meta.ContentIdentifier {
				isLive = true
				break
			}
			if vBase == getBasename(img.Path) {
				isLive = true
				break
			}
		}
		v.IsLivePhoto = isLive
		if isLive {
			st.AddLivePhoto(1)
		} else {
			st.AddVideo(1)
		}
	}

	for range images {
		st.AddPhoto(1)
	}

	allAssets := append(images, videos...)

	// 3. Processamento e copia
	for _, a := range allAssets {
		ext := strings.ToLower(filepath.Ext(a.Path))
		id := a.Meta.PhotoIdentifier
		if id == "" {
			id = a.Meta.ContentIdentifier
		}

		if id != "" {
			// Aggiungiamo l'estensione all'id per distinguere il video dall'immagine nella Live Photo
			id = id + "_" + ext
		} else {
			var hashErr error
			id, hashErr = fs.ComputeSHA256(a.Path)
			if hashErr != nil {
				st.AddError(1)
				slog.Error("Failed to hash file", slog.String("file", a.Path), slog.String("error", hashErr.Error()))
				continue
			}
		}

		if idx.Exists(id) {
			st.AddSkipped(1)
			continue
		}

		year := metadata.GetYear(a.Meta, a.IsVideo)
		typeDir := "photos"
		if a.IsVideo && !a.IsLivePhoto {
			typeDir = "video"
		}

		targetDir := filepath.Join(cfg.Target, year, typeDir)
		if !cfg.DryRun {
			if err := os.MkdirAll(targetDir, 0755); err != nil {
				st.AddError(1)
				slog.Error("Failed to create directory", slog.String("dir", targetDir))
				continue
			}
		}

		targetPath := fs.GetUniquePath(targetDir, filepath.Base(a.Path))

		if cfg.DryRun {
			slog.Info("DRY-RUN", slog.String("action", "would_copy"), slog.String("src", a.Path), slog.String("dst", targetPath))
			st.AddCopied(1)
			continue
		}

		err := fs.CopyWithVerify(a.Path, targetPath, cfg.VerifyCopy)
		if err != nil {
			st.AddError(1)
			slog.Error("Copy failed", slog.String("src", a.Path), slog.String("error", err.Error()))
			continue
		}

		idx.Add(id)
		st.AddCopied(1)

		slog.Info("File processed",
			slog.String("file", filepath.Base(a.Path)),
			slog.String("year", year),
			slog.String("action", "copied"),
		)
	}
}

func getBasename(path string) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(filepath.Base(path), ext)
}
