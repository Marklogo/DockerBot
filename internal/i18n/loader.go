package i18n

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

func (i *I18n) loadDir(path string) error {
	files, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		name := file.Name()

		if !strings.HasSuffix(name, ".json") {
			continue
		}

		lang := strings.TrimSuffix(name, ".json")

		if err := i.loadFile(filepath.Join(path, name), lang); err != nil {
			return err
		}
	}

	return nil
}

func (i *I18n) LoadLocale(locale, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var parsed map[string]string
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}

	i.mu.Lock()
	i.locales[locale] = parsed
	i.mu.Unlock()

	return nil
}

func (i *I18n) loadFile(path string, lang string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var content map[string]string

	if err := json.Unmarshal(data, &content); err != nil {
		return err
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	i.locales[lang] = content

	return nil
}
