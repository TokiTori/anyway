package file

import (
	"context"
	"os"

	"github.com/TokiTori/anyway/internal/sources/source"
)

type FileSource struct {
	name   string
	config map[string]interface{}
}

func (f *FileSource) Name() string {
	return f.name
}

func (f *FileSource) Type() string {
	return f.config["type"].(string)
}

func New(name string, cfg map[string]interface{}) *FileSource {
	return &FileSource{name: name, config: cfg}
}

func (f *FileSource) List(_ctx context.Context, path string) ([]source.File, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	files := make([]source.File, 0, len(entries))
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		files = append(files, source.File{Name: e.Name(), IsDir: !e.Type().IsRegular(), Size: info.Size()})
	}
	return files, nil
}

func (f *FileSource) Delete(_ctx context.Context, path string) error {
	err := os.Remove(path)
	if err != nil {
		return err
	}
	return nil
}

func (f *FileSource) Read(_ctx context.Context, path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (f *FileSource) Write(_ctx context.Context, path string, data []byte) (int, error) {
	err := os.WriteFile(path, data, 0644)
	if err != nil {
		return 0, err
	}
	return len(data), nil
}
