package injectorifaces

import "github.com/pseudoelement/ping-pong/sdk/interfaces"

type IRenderer interface {
	Render()
	Init()
	SetScreen(interfaces.IScreen)
	CurrentScreen() interfaces.IScreen
}
