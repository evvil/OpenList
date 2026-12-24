package driver

import (
	"context"
	"sync"
)

// UploadModeHolder 记录某次上传实际走的上传通道（由存储驱动在 Put 中写入，
// HTTP 处理器读取后以 X-OpenList-Upload-Mode 响应头返回给客户端）。
// 例如 115 驱动：rapid=秒传，oss=小文件普通上传，multipart=大文件分片上传。
type UploadModeHolder struct {
	mu   sync.Mutex
	mode string
}

func (h *UploadModeHolder) Set(mode string) {
	h.mu.Lock()
	h.mode = mode
	h.mu.Unlock()
}

func (h *UploadModeHolder) Get() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.mode
}

type uploadModeKey struct{}

// WithUploadModeHolder 把 holder 放进 ctx，供驱动在 Put 时回报上传通道。
func WithUploadModeHolder(ctx context.Context, h *UploadModeHolder) context.Context {
	return context.WithValue(ctx, uploadModeKey{}, h)
}

// UploadModeHolderFrom 从 ctx 取出 holder（没有则返回 nil）。
func UploadModeHolderFrom(ctx context.Context) *UploadModeHolder {
	h, _ := ctx.Value(uploadModeKey{}).(*UploadModeHolder)
	return h
}
