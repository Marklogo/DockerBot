package app

import (
	"strings"
	"time"

	"fergalla.com/dockerbot/internal/auth"
	"fergalla.com/dockerbot/internal/cache"
	"fergalla.com/dockerbot/internal/config"
	"fergalla.com/dockerbot/internal/docker"
	"fergalla.com/dockerbot/internal/i18n"
	"fergalla.com/dockerbot/internal/logger"
	"fergalla.com/dockerbot/internal/ui"
	"github.com/go-telegram/bot"
)

type App struct {
	logger         *logger.Logger
	store          *auth.Store
	i18n           *i18n.I18n
	dockerInfo     *docker.DockerInfo
	renderer       *ui.Renderer
	config         *config.Config
	containerCache *cache.ContainerCache
}

func New() *App {
	cfg := config.Load()
	log := logger.New(strings.ToUpper(cfg.LogsLvl), "Bot Telegram")

	i, _ := i18n.New("./conf/locales", "en")
	i.SetLocale(strings.ToLower(cfg.Locale))

	store, _ := auth.New("./conf/users.json")

	d, _ := docker.New()

	ttl := time.Duration(cfg.CacheTTL) * time.Second

	containerCache := cache.NewContainerCache(ttl, func() ([]docker.ContainerBasicInfo, error) {
		return d.ListContainers()
	})

	app := &App{
		logger:         log,
		store:          store,
		i18n:           i,
		dockerInfo:     d,
		config:         cfg,
		containerCache: containerCache,
	}

	app.renderer = &ui.Renderer{
		T: app.T,
	}

	return app
}

func (a *App) Logger() *logger.Logger          { return a.logger }
func (a *App) I18n() *i18n.I18n                { return a.i18n }
func (a *App) Store() *auth.Store              { return a.store }
func (a *App) Config() *config.Config          { return a.config }
func (a *App) DefaultHandler() bot.HandlerFunc { return a.defaultHandler }
