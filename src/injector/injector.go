package injector

import (
	"github.com/pseudoelement/ping-pong/src/events"
	injectorifaces "github.com/pseudoelement/ping-pong/src/injector/interfaces"
	"github.com/pseudoelement/ping-pong/src/loaders"

	// "github.com/pseudoelement/ping-pong/src/renderer"
	"github.com/pseudoelement/ping-pong/src/settings"
)

type Injector struct {
	soundLoader  *loaders.SoundLoader
	imageLoader  *loaders.ImageLoader
	fontLoader   *loaders.FontLoader
	eventManager *events.EventManager
	renderer     injectorifaces.IRenderer
	gameSettings *settings.GameSettings
}

// var _ *injector.Injector = (*Injector)(nil)

func NewInjector() *Injector {
	return &Injector{}
}

func (i *Injector) SetSoundLoader(soundLoader *loaders.SoundLoader) {
	i.soundLoader = soundLoader
}

func (i *Injector) SetImageLoader(imageLoader *loaders.ImageLoader) {
	i.imageLoader = imageLoader
}

func (i *Injector) SetFontLoader(fontLoader *loaders.FontLoader) {
	i.fontLoader = fontLoader
}

func (i *Injector) SetEventManager(eventManager *events.EventManager) {
	i.eventManager = eventManager
}

func (i *Injector) SetGameSettings(gameSettings *settings.GameSettings) {
	i.gameSettings = gameSettings
}

func (i *Injector) SetRenderer(renderer injectorifaces.IRenderer) {
	i.renderer = renderer
}

func (i *Injector) SoundLoader() *loaders.SoundLoader {
	return i.soundLoader
}

func (i *Injector) ImageLoader() *loaders.ImageLoader {
	return i.imageLoader
}

func (i *Injector) FontLoader() *loaders.FontLoader {
	return i.fontLoader
}

func (i *Injector) EventManager() *events.EventManager {
	return i.eventManager
}

func (i *Injector) GameSettings() *settings.GameSettings {
	return i.gameSettings
}

func (i *Injector) Renderer() injectorifaces.IRenderer {
	return i.renderer
}
