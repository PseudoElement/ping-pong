package camera

import (
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/pseudoelement/ping-pong/sdk/common"
	"github.com/pseudoelement/ping-pong/sdk/constants"
	"github.com/pseudoelement/ping-pong/src/events"
	"github.com/pseudoelement/ping-pong/src/settings"
)

type Camera struct {
	rl.Camera2D
	unsubs     []common.Unsubscriber
	followBall bool

	eventManager *events.EventManager
	settings     *settings.GameSettings
}

func NewCamera(sett *settings.GameSettings, eventManager *events.EventManager) *Camera {
	appCamera := &Camera{
		Camera2D: rl.NewCamera2D(
			rl.Vector2{X: float32(sett.WindowWidth()) / 2, Y: float32(sett.WindowHeight()) / 2},
			rl.Vector2{X: float32(sett.WindowWidth()) / 2, Y: float32(sett.WindowHeight()) / 2},
			0,
			float32(1),
		),
		unsubs:       make([]common.Unsubscriber, 0),
		followBall:   false,
		eventManager: eventManager,
		settings:     sett,
	}
	appCamera._init()
	return appCamera
}

func (c *Camera) RaylibCamera() rl.Camera2D {
	return c.Camera2D
}

func (c *Camera) OnDestroy() {
	for _, unsub := range c.unsubs {
		unsub.Unsubscribe()
	}
}

func (c *Camera) Reset() {
	c.Camera2D = rl.NewCamera2D(
		rl.Vector2{X: float32(c.settings.WindowWidth()) / 2, Y: float32(c.settings.WindowHeight()) / 2},
		rl.Vector2{X: float32(c.settings.WindowWidth()) / 2, Y: float32(c.settings.WindowHeight()) / 2},
		0,
		float32(1),
	)
}

func (c *Camera) _init() {
	keyDownUnsubFn := c.eventManager.KeyPressedEventEmitter().
		Subscribe(func(kde constants.KeyDownEvent) {
			if kde.KeyCode == rl.KeyF {
				c.followBall = !c.followBall
				if c.followBall {
					ballMovementUnsubFn := c.eventManager.BallMoveEventEmitter().
						Subscribe(func(bme constants.BallMoveEvent) {
							c.Camera2D.Target = rl.Vector2{
								X: float32(bme.PosX) + float32(bme.BallWidht)/2,
								Y: float32(bme.PosY) + float32(bme.BallHeight)/2,
							}
						}, "ball-movement")
					c.unsubs = append(c.unsubs, ballMovementUnsubFn)
					log.Println("followBall ==>", c.unsubs)
				} else {
					for idx, unsub := range c.unsubs {
						if unsub.Name == "ball-movement" {
							unsub.Unsubscribe()
							c.unsubs = append(c.unsubs[:idx], c.unsubs[idx+1:]...)
						}
					}
					c.Reset()
					log.Println("!followBall ==>", c.unsubs)
				}
			}
		}, "")

	c.unsubs = append(c.unsubs, keyDownUnsubFn)
}
