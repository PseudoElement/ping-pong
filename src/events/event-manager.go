package events

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/pseudoelement/ping-pong/sdk/common"
	"github.com/pseudoelement/ping-pong/sdk/constants"
)

type EventManager struct {
	mouseClickEventEmitter *common.EventEmitter[constants.MouseClickEvent]
	mouseMoveEventEmitter  *common.EventEmitter[constants.MouseMoveEvent]
	keyDownEventEmitter    *common.EventEmitter[constants.KeyDownEvent]
	keyPressedEventEmitter *common.EventEmitter[constants.KeyDownEvent]
	fpsToggleEventEmitter  *common.EventEmitter[constants.FpsToggleEvent]
	bgChangedEventEmitter  *common.EventEmitter[constants.BackgroundChangeEvent]
	nextFrameEventEmitter  *common.EventEmitter[constants.NextFrameEvent]
	ballMoveEventEmitter   *common.EventEmitter[constants.BallMoveEvent]
}

func NewEventManager() *EventManager {
	rl.GetMouseX()
	return &EventManager{
		mouseClickEventEmitter: common.NewEventEmitter(constants.MouseClickEvent{}),
		mouseMoveEventEmitter:  common.NewEventEmitter(constants.MouseMoveEvent{}),
		keyDownEventEmitter:    common.NewEventEmitter(constants.KeyDownEvent{}),
		keyPressedEventEmitter: common.NewEventEmitter(constants.KeyDownEvent{}),
		fpsToggleEventEmitter:  common.NewEventEmitter(constants.FpsToggleEvent{}),
		bgChangedEventEmitter:  common.NewEventEmitter(constants.BackgroundChangeEvent{}),
		nextFrameEventEmitter:  common.NewEventEmitter(constants.NextFrameEvent{}),
		ballMoveEventEmitter:   common.NewEventEmitter(constants.BallMoveEvent{}),
	}
}

func (em *EventManager) MouseClickEventEmitter() *common.EventEmitter[constants.MouseClickEvent] {
	return em.mouseClickEventEmitter
}

func (em *EventManager) MouseMoveEventEmitter() *common.EventEmitter[constants.MouseMoveEvent] {
	return em.mouseMoveEventEmitter
}

func (em *EventManager) KeyDownEventEmitter() *common.EventEmitter[constants.KeyDownEvent] {
	return em.keyDownEventEmitter
}

func (em *EventManager) KeyPressedEventEmitter() *common.EventEmitter[constants.KeyDownEvent] {
	return em.keyPressedEventEmitter
}

func (em *EventManager) FpsToggleEventEmitter() *common.EventEmitter[constants.FpsToggleEvent] {
	return em.fpsToggleEventEmitter
}

func (em *EventManager) BackgroundChangeEventEmitter() *common.EventEmitter[constants.BackgroundChangeEvent] {
	return em.bgChangedEventEmitter
}

func (em *EventManager) NextFrameEventEmitter() *common.EventEmitter[constants.NextFrameEvent] {
	return em.nextFrameEventEmitter
}

func (em *EventManager) BallMoveEventEmitter() *common.EventEmitter[constants.BallMoveEvent] {
	return em.ballMoveEventEmitter
}

func (em *EventManager) UseUserInputHandlers() {
	/* MOUSE EVENTS */
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		em.mouseClickEventEmitter.Emit(constants.MouseClickEvent{
			PosX: rl.GetMouseX(),
			PosY: rl.GetMouseY(),
			Kind: rl.MouseButtonLeft,
		})
	}
	if rl.IsMouseButtonPressed(rl.MouseRightButton) {
		em.mouseClickEventEmitter.Emit(constants.MouseClickEvent{
			PosX: rl.GetMouseX(),
			PosY: rl.GetMouseY(),
			Kind: rl.MouseButtonRight,
		})
	}
	em.mouseMoveEventEmitter.Emit(constants.MouseMoveEvent{
		PosX: rl.GetMouseX(),
		PosY: rl.GetMouseY(),
	})

	/* KEYBOARD EVENTS */
	for _, keyCode := range KEY_CODES {
		if rl.IsKeyDown((keyCode)) {
			em.keyDownEventEmitter.Emit(constants.KeyDownEvent{
				KeyCode: keyCode,
			})
		}
		if rl.IsKeyPressed((keyCode)) {
			em.keyPressedEventEmitter.Emit(constants.KeyDownEvent{
				KeyCode: keyCode,
			})
		}
	}

	/* OTHER EVENTS */
	em.nextFrameEventEmitter.Emit(constants.NextFrameEvent{})
}
