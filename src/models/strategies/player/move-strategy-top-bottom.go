package player

import (
	"github.com/pseudoelement/ping-pong/sdk/common"
	"github.com/pseudoelement/ping-pong/sdk/constants"
	"github.com/pseudoelement/ping-pong/sdk/interfaces"
	"github.com/pseudoelement/ping-pong/src/injector"
	strategiesifaces "github.com/pseudoelement/ping-pong/src/models/strategies/interfaces"
)

type Direction int

const (
	DirectionTop Direction = iota
	DirectionBottom
)

type TopBottomMovementStrategy struct {
	target    interfaces.IObjectWithWidthAndHeight
	injector  *injector.Injector
	unsubs    []common.Unsubscriber
	direction Direction
}

var _ strategiesifaces.IMovementStrategy = (*TopBottomMovementStrategy)(nil)

func NewTopBottomMovementStrategy(
	target interfaces.IObjectWithWidthAndHeight,
	injector *injector.Injector,
) *TopBottomMovementStrategy {
	strategy := &TopBottomMovementStrategy{
		target:    target,
		injector:  injector,
		unsubs:    make([]common.Unsubscriber, 0),
		direction: DirectionTop,
	}
	return strategy
}

func (tbms *TopBottomMovementStrategy) Setup() {
	keyPressedUnsubFn := tbms.injector.EventManager().
		NextFrameEventEmitter().
		Subscribe(func(event constants.NextFrameEvent) {
			tbms._topBottomEventHandler()
		}, "")

	tbms.unsubs = append(tbms.unsubs, keyPressedUnsubFn)
}

func (tbms *TopBottomMovementStrategy) Stop() {
	for _, unsub := range tbms.unsubs {
		unsub.Unsubscribe()
	}
}

func (tbms *TopBottomMovementStrategy) ChangeTarget(newTarget interfaces.IObjectWithWidthAndHeight) {
	tbms.Stop()
	tbms.target = newTarget
	tbms.Setup()
}

func (tbms *TopBottomMovementStrategy) _topBottomEventHandler() {
	stepY := int32(8)

	switch tbms.direction {
	case DirectionTop:
		newPosY := tbms.target.Coords().Y - stepY
		if newPosY < 0 {
			newPosY = 0
			tbms.direction = DirectionBottom
		}
		tbms.target.SetCoords(common.Coords{
			Y: newPosY,
			X: tbms.target.Coords().X,
		})
	case DirectionBottom:
		newPosY := tbms.target.Coords().Y + stepY
		if newPosY+tbms.target.Height() > tbms.injector.GameSettings().WindowHeight() {
			newPosY = tbms.injector.GameSettings().WindowHeight() - tbms.target.Height()
			tbms.direction = DirectionTop
		}
		tbms.target.SetCoords(common.Coords{
			Y: newPosY,
			X: tbms.target.Coords().X,
		})
	}
}
