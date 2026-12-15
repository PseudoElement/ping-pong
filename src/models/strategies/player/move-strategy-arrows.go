package player

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/pseudoelement/ping-pong/sdk/common"
	"github.com/pseudoelement/ping-pong/sdk/constants"
	"github.com/pseudoelement/ping-pong/sdk/interfaces"
	"github.com/pseudoelement/ping-pong/src/injector"
	strategiesifaces "github.com/pseudoelement/ping-pong/src/models/strategies/interfaces"
)

type ArrowsKeysMovementStrategy struct {
	target   interfaces.IObjectWithWidthAndHeight
	injector *injector.Injector
	unsubs   []common.Unsubscriber
}

var _ strategiesifaces.IMovementStrategy = (*ArrowsKeysMovementStrategy)(nil)

func NewArrowsKeysMovementStrategy(
	target interfaces.IObjectWithWidthAndHeight,
	injector *injector.Injector,
) *ArrowsKeysMovementStrategy {
	strategy := &ArrowsKeysMovementStrategy{
		target:   target,
		injector: injector,
		unsubs:   make([]common.Unsubscriber, 0),
	}
	return strategy
}

func (akms *ArrowsKeysMovementStrategy) Setup() {
	keyPressedUnsubFn := akms.injector.EventManager().
		KeyDownEventEmitter().
		Subscribe(func(event constants.KeyDownEvent) {
			akms._arrowPressedEventHandler(event, akms.target)
		}, "")

	akms.unsubs = append(akms.unsubs, keyPressedUnsubFn)
}

func (akms *ArrowsKeysMovementStrategy) Stop() {
	for _, unsub := range akms.unsubs {
		unsub.Unsubscribe()
	}
}

func (akms *ArrowsKeysMovementStrategy) ChangeTarget(newTarget interfaces.IObjectWithWidthAndHeight) {
	akms.Stop()
	akms.target = newTarget
	akms.Setup()
}

func (akms *ArrowsKeysMovementStrategy) _arrowPressedEventHandler(
	event constants.KeyDownEvent,
	target interfaces.IObjectWithWidthAndHeight,
) {
	stepY := int32(12)

	switch event.KeyCode {
	case rl.KeyUp:
		if target.Coords().Y >= 0+stepY {
			target.SetCoords(common.Coords{
				Y: target.Coords().Y - stepY,
				X: target.Coords().X,
			})
		}
	case rl.KeyDown:
		if target.Coords().Y+target.Height() <= akms.injector.GameSettings().WindowHeight()-stepY {
			target.SetCoords(common.Coords{
				Y: target.Coords().Y + stepY,
				X: target.Coords().X,
			})
		}
	}
}
