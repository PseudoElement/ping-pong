package game

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"time"

	"github.com/fstanis/screenresolution"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/pseudoelement/ping-pong/sdk/utils"
	"github.com/pseudoelement/ping-pong/src/events"
	"github.com/pseudoelement/ping-pong/src/injector"
	"github.com/pseudoelement/ping-pong/src/loaders"
	"github.com/pseudoelement/ping-pong/src/models"
	rendererpkg "github.com/pseudoelement/ping-pong/src/renderer"
	"github.com/pseudoelement/ping-pong/src/settings"
)

type Game struct {
	injector *injector.Injector
}

func NewGame() *Game {
	return &Game{
		injector: injector.NewInjector(),
	}
}

func (g *Game) Start() {
	resolution := screenresolution.GetPrimary()
	if resolution.Height <= 0 || resolution.Width <= 0 {
		fmt.Println("[main] failed to get screen resolution")
		resolution.Height = 1000
		resolution.Width = 750
	}
	fmt.Printf("[main] Width: %d, Height: %d.\n", resolution.Width, resolution.Height)

	fontSize := int32(35)
	var windowWidth, windowHeight int32
	if runtime.GOOS == "windows" {
		windowWidth, windowHeight = int32(resolution.Width), int32(resolution.Height)
	} else {
		windowWidth, windowHeight = int32(resolution.Width), int32(resolution.Height-70)
	}

	rl.InitAudioDevice()
	rl.InitWindow(windowWidth, windowHeight, "PingPong(raylib)")
	rl.SetTargetFPS(120)
	rl.SetExitKey(math.MinInt32)

	if runtime.GOOS == "windows" {
		rl.ToggleFullscreen()
	}

	eventManager := events.NewEventManager()
	soundLoader := loaders.NewSoundLoader()
	imageLoader := loaders.NewImageLoader(windowWidth, windowHeight)
	fontLoader := loaders.NewFontLoader()
	gameSettings := settings.NewGameSettings()
	renderer := rendererpkg.NewRenderer(g.injector)

	fontLoader.Load()
	imageLoader.Load()
	soundLoader.Load()

	g.injector.SetEventManager(eventManager)
	g.injector.SetSoundLoader(soundLoader)
	g.injector.SetImageLoader(imageLoader)
	g.injector.SetFontLoader(fontLoader)
	g.injector.SetGameSettings(gameSettings)
	g.injector.SetRenderer(renderer)

	g.injector.GameSettings().SetFontSize(fontSize)
	g.injector.GameSettings().SetWindowHeight(windowHeight)
	g.injector.GameSettings().SetWindowWidth(windowWidth)

	renderer.SetScreen(models.NewScreenMenu(g.injector))
	renderer.Init()

	var frameCount int32 = 1
	fpsFn := func() {
		g.injector.GameSettings().SetFps(frameCount)
		frameCount = 1
	}
	utils.Interval(context.Background(), fpsFn, 1*time.Second)

	for !rl.WindowShouldClose() {
		frameCount++
		eventManager.UseUserInputHandlers()
		renderer.Render()
	}

	rl.CloseWindow()
}
