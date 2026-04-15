package i18n

import (
	"fmt"
	"strings"
	"sync"
)

type I18n struct {
	current  string
	fallback string
	locales  map[string]map[string]string
	mu       sync.RWMutex // protege acceso concurrente
}

func New(path string, fallback string) (*I18n, error) {
	i := &I18n{
		current:  fallback,
		fallback: fallback,
		locales:  make(map[string]map[string]string),
	}

	if err := i.loadDir(path); err != nil {
		return nil, err
	}

	if len(i.locales) == 0 {
		return nil, fmt.Errorf("no locales loaded from %s", path)
	}

	return i, nil
}

func (i *I18n) SetLocale(locale string) {
	i.mu.Lock()
	i.current = locale
	i.mu.Unlock()
}

func (i *I18n) T(key string, vars map[string]string) string {
	val := i.translate(key)
	if vars == nil {
		return val
	}
	// Interpolación simple: reemplaza {var} por su valor
	for k, v := range vars {
		val = strings.ReplaceAll(val, "{"+k+"}", v)
	}

	return val
}

func (i *I18n) translate(key string) string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	// 1. Buscar en idioma actual
	if localeData, ok := i.locales[i.current]; ok {
		if val, ok := localeData[key]; ok {
			return val
		}
	}

	// 2. Buscar en fallback
	if localeData, ok := i.locales[i.fallback]; ok {
		if val, ok := localeData[key]; ok {
			return val
		}
	}

	// 3. Si no existe → devolver clave marcada
	return fmt.Sprintf("??%s??", key)
}

func Key(parts ...string) string {
	return strings.Join(parts, ".")
}
