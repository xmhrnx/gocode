package llm

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
)

// MaxToolImageBytes bounds screenshots kept in chat history.
const MaxToolImageBytes = 512 << 10

// ToolImage accepts bounded PNG and JPEG payloads from tool integrations.
func ToolImage(mediaType string, data []byte) *Image {
	if len(data) == 0 || len(data) > MaxToolImageBytes {
		return nil
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || "image/"+format != mediaType ||
		cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 2048 || cfg.Height > 2048 {
		return nil
	}
	return &Image{MediaType: mediaType, Data: data}
}
