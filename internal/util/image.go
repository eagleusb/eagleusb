package util

import (
	"bytes"
	"context"
	"fmt"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"

	webp "golang.org/x/image/webp"
)

const maxImageSize = 10 << 20 // 10 MB

func FetchAndSaveImage(ctx context.Context, imageURL string, filename string) (string, error) {
	client := NewClient()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	SetUserAgent(req)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageSize+1))
	if err != nil {
		return "", fmt.Errorf("reading response body: %w", err)
	}
	if int64(len(data)) > maxImageSize {
		return "", fmt.Errorf("image exceeds %d bytes", maxImageSize)
	}

	imageType := DetectImageType(data)
	if imageType == "" {
		return "", fmt.Errorf("unsupported image type")
	}

	if err := validateImage(data, imageType); err != nil {
		return "", err
	}

	ext, err := extFromImageType(imageType)
	if err != nil {
		return "", err
	}

	fp := filepath.Join("assets/img", filename+ext)

	if err := os.WriteFile(fp, data, 0644); err != nil {
		return "", fmt.Errorf("saving image file: %w", err)
	}

	return fp, nil
}

func DetectImageType(data []byte) string {
	if len(data) < 12 {
		return ""
	}

	switch {
	case string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp"
	case data[0] == 0xFF && data[1] == 0xD8:
		return "image/jpeg"
	case data[0] == 0x89 && string(data[1:4]) == "PNG":
		return "image/png"
	default:
		return ""
	}
}

func validateImage(data []byte, imageType string) error {
	r := bytes.NewReader(data)
	switch imageType {
	case "image/webp":
		_, err := webp.Decode(r)
		return err
	case "image/jpeg":
		_, err := jpeg.Decode(r)
		return err
	case "image/png":
		_, err := png.Decode(r)
		return err
	default:
		return fmt.Errorf("unsupported image type: %s", imageType)
	}
}

func extFromImageType(imageType string) (string, error) {
	switch imageType {
	case "image/webp":
		return ".webp", nil
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	default:
		return "", fmt.Errorf("unsupported image type: %s", imageType)
	}
}
