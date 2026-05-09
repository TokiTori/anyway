package source

import "context"

type Source interface {
	Name() string
	Type() string
	List(ctx context.Context, path string) ([]File, error)
	Delete(ctx context.Context, path string) error
	Read(ctx context.Context, path string) ([]byte, error)
	Write(ctx context.Context, path string, data []byte) (int, error)
}

type File struct {
	Name  string
	IsDir bool
	Size  int64
}
