package sources

import (
	"fmt"

	"github.com/TokiTori/anyway/internal/config"
	"github.com/TokiTori/anyway/internal/sources/file"
	"github.com/TokiTori/anyway/internal/sources/s3"
	"github.com/TokiTori/anyway/internal/sources/source"
)

func LoadSourceByName(name string) (source.Source, error) {
	config := config.Load()
	if source, ok := config.Sources[name]; ok {
		return loadSource(name, source)
	} else {
		return nil, fmt.Errorf("Source with name %v not found in config", name)
	}
}

func LoadSources() []source.Source {
	config := config.Load()
	sources := make([]source.Source, 0, len(config.Sources))
	for name, srcCfg := range config.Sources {
		source, err := loadSource(name, srcCfg)
		if err != nil {
			fmt.Printf("Failed to load source: %v\n", err)
			continue
		}
		sources = append(sources, source)
	}
	return sources
}

func loadSource(name string, src map[string]interface{}) (source.Source, error) {
	switch src["type"] {
	case "file":
		return file.New(name, src), nil
	case "s3":
		return s3.New(name, src), nil
	default:
		return nil, fmt.Errorf("Unknown source type: %s", src["type"])
	}
}
