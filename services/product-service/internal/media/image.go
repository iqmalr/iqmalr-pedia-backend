package media

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

var (
	ErrInvalidImageType = errors.New("invalid image type, allowed: jpg, png, webp")
	ErrFileTooLarge     = errors.New("file exceeds maximum size")
)

const MaxProductImageBytes = 5 << 20 // product API contract; same cap as vendor banner

func ReadLimitedImage(r io.Reader, maxBytes int) ([]byte, string, error) {
	data, err := io.ReadAll(io.LimitReader(r, int64(maxBytes)+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxBytes {
		return nil, "", fmt.Errorf("%w: exceeds %d bytes", ErrFileTooLarge, maxBytes)
	}
	ext, err := sniffExt(data)
	if err != nil {
		return nil, "", err
	}
	return data, ext, nil
}

func sniffExt(data []byte) (string, error) {
	if len(data) < 12 {
		return "", ErrInvalidImageType
	}
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return ".webp", nil
	}
	if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
		return ".png", nil
	}
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return ".jpg", nil
	}
	return "", ErrInvalidImageType
}
