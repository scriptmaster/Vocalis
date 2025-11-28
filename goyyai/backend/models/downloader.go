package models

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"goyyai/backend/config"
)

// StartBackgroundDownloads kicks off non-blocking model downloads on startup.
// It checks for the presence of key model files and, if missing, fetches them
// from Hugging Face using simple HTTP streaming with console progress.
//
// The concrete repos/files are controlled via environment variables so that
// adding or swapping models does not require touching the Go code.
func StartBackgroundDownloads(cfg config.AppConfig) {
	if !cfg.EnableModelDownload {
		log.Println("[models] background download disabled via GOYYAI_MODEL_DOWNLOAD")
		return
	}

	go func() {
		start := time.Now()
		log.Println("[models] starting background model checks/downloads...")

		if cfg.KokoroHFRepo != "" {
			for _, path := range []string{
				cfg.TTSKokoroModel,
				cfg.TTSKokoroVoices,
				cfg.TTSKokoroTokens,
				cfg.TTSKokoroLexicon,
			} {
				ensureModelFile(cfg.KokoroHFRepo, path)
			}
		}

		if cfg.ASRHFRepo != "" {
			for _, path := range []string{
				cfg.ASREncoderPath,
				cfg.ASRDecoderPath,
				cfg.ASRJoinerPath,
				cfg.ASRTokensPath,
			} {
				ensureModelFile(cfg.ASRHFRepo, path)
			}
		}

		log.Printf("[models] background model checks finished in %s", time.Since(start))
	}()
}

// downloadFromHF streams a single file from a Hugging Face repository via the
// public "resolve" URL: https://huggingface.co/<repo>/resolve/main/<filename>
func downloadFromHF(repo, filename, dstPath string) error {
	if repo == "" {
		return fmt.Errorf("huggingface repo not configured")
	}

	url := fmt.Sprintf("https://huggingface.co/%s/resolve/main/%s", repo, filename)
	log.Printf("[models] downloading %s -> %s", url, dstPath)

	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}

	resp, err := http.Get(url) //nolint:gosec // model download from user-specified repo
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download failed: %s", resp.Status)
	}

	out, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer out.Close()

	var (
		written int64
		buf     = make([]byte, 1024*128)
		lastLog = time.Now()
	)

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				return err
			}
			written += int64(n)

			if time.Since(lastLog) > 2*time.Second {
				log.Printf("[models] downloading %s... %d KB", filename, written/1024)
				lastLog = time.Now()
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return readErr
		}
	}

	log.Printf("[models] finished downloading %s (%d KB)", filename, written/1024)
	return nil
}

func ensureModelFile(repo, fullPath string) {
	if repo == "" || strings.TrimSpace(fullPath) == "" {
		return
	}

	if _, err := os.Stat(fullPath); err == nil {
		log.Printf("[models] cache hit for %s", fullPath)
		return
	} else if !os.IsNotExist(err) {
		log.Printf("[models] cannot stat %s: %v", fullPath, err)
		return
	}

	filename := filepath.Base(fullPath)
	if filename == "" {
		log.Printf("[models] skip download for %s (empty filename)", fullPath)
		return
	}
	if err := downloadFromHF(repo, filename, fullPath); err != nil {
		log.Printf("[models] failed downloading %s: %v", filename, err)
	}
}
