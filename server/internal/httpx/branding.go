package httpx

import (
	"bytes"
	"encoding/base64"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"
)

const (
	
	
	maxShopLogoBytes = 300 << 10
	maxShopLogoChars = 450000
	maxProfileBody   = 512 << 10
)




func normalizeShopLogo(value string) (string, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ""
	}
	if len(value) > maxShopLogoChars {
		return "", "shop logo is too large; use an image up to 300 KB"
	}
	var mime, encoded string
	switch {
	case strings.HasPrefix(value, "data:image/png;base64,"):
		mime, encoded = "image/png", strings.TrimPrefix(value, "data:image/png;base64,")
	case strings.HasPrefix(value, "data:image/jpeg;base64,"):
		mime, encoded = "image/jpeg", strings.TrimPrefix(value, "data:image/jpeg;base64,")
	case strings.HasPrefix(value, "data:image/webp;base64,"):
		mime, encoded = "image/webp", strings.TrimPrefix(value, "data:image/webp;base64,")
	default:
		return "", "shop logo must be a PNG, JPEG or WebP image"
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) == 0 {
		return "", "shop logo is not valid image data"
	}
	if len(raw) > maxShopLogoBytes {
		return "", "shop logo is too large; use an image up to 300 KB"
	}
	valid := false
	switch mime {
	case "image/png":
		valid = len(raw) >= 8 && bytes.Equal(raw[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	case "image/jpeg":
		valid = len(raw) >= 3 && raw[0] == 0xff && raw[1] == 0xd8 && raw[2] == 0xff
	case "image/webp":
		valid = len(raw) >= 12 && string(raw[:4]) == "RIFF" && string(raw[8:12]) == "WEBP"
	}
	if !valid {
		return "", "shop logo does not match its image type"
	}
	
	
	
	if mime != "image/webp" {
		cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
		if err != nil || format == "" {
			return "", "shop logo does not match its image type"
		}
		if (mime == "image/png" && format != "png") || (mime == "image/jpeg" && format != "jpeg") {
			return "", "shop logo does not match its image type"
		}
		const maxLogoDimension, maxLogoPixels = 4096, 16_000_000
		if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxLogoDimension || cfg.Height > maxLogoDimension ||
			int64(cfg.Width)*int64(cfg.Height) > maxLogoPixels {
			return "", "shop logo dimensions are too large; use an image up to 4096 x 4096"
		}
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(raw), ""
}
