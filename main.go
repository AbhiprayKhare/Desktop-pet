package main

import (
    "log"
    "math"

    "github.com/hajimehoshi/ebiten/v2"
)

const (
    screenWidth  = 1280
    screenHeight = 720
    scale        = 1
    catWidth     = 48  // 96 * 0.5
    catHeight    = 48
    speed        = 2
    chaseSpeed   = 4
    noticeRadius = 200
)

type Game struct {
    x, y       float64
    dx         float64
    tick       int
    frameIndex int
    facingLeft bool
    sm         *StateMachine
    quit       chan struct{}
    bubble     *Bubble  // add this
}

func NewGame(quit chan struct{}) *Game {
    loadFrames()
    return &Game{
        x:      100,
        y:      float64(screenHeight - 96*scale/2),
        dx:     speed,
        sm:     NewStateMachine(),
        quit:   quit,
        bubble: NewBubble(),  // add this
    }
}

func (g *Game) Update() error {
    g.bubble.Update()
    select {
    case <-g.quit:
        return ebiten.Termination
    default:
    }

    // Get mouse position
    mx, my := ebiten.CursorPosition()
    fx, fy := float64(mx), float64(my)

    // Cat center
    cx := g.x + float64(catWidth*scale)/2
    cy := g.y + float64(catHeight*scale)/2

    // Distance from cat to mouse
    dist := math.Sqrt((fx-cx)*(fx-cx) + (fy-cy)*(fy-cy))

    // If mouse is close and cat isn't sleeping, start chasing
    if dist < noticeRadius && g.sm.Current != StateSleeping {
        g.sm.ForceState(StateChasing)
    }

    switch g.sm.Current {
    case StateWalking:
        g.x += g.dx
        if g.x <= 0 {
            g.x = 0
            g.dx = speed
            g.facingLeft = false
        }
        if g.x >= float64(screenWidth-catWidth*scale) {
            g.x = float64(screenWidth - catWidth*scale)
            g.dx = -speed
            g.facingLeft = true
        }

    case StateChasing:
        // Move toward mouse
        if fx > cx {
            g.x += chaseSpeed
            g.facingLeft = false
        } else {
            g.x -= chaseSpeed
            g.facingLeft = true
        }
        if fy > cy {
            g.y += chaseSpeed
        } else {
            g.y -= chaseSpeed
        }

        // Clamp to screen
        g.x = math.Max(0, math.Min(g.x, float64(screenWidth-catWidth*scale)))
        g.y = math.Max(0, math.Min(g.y, float64(screenHeight-catHeight*scale)))

        // If close enough to mouse, go idle (caught it!)
        if dist < 20 {
            g.sm.ForceState(StateIdle)
        }

    case StateIdle, StateSleeping:
        // stay put
        g.sm.Update()
        return nil
    }

    g.sm.Update()

    // Animate
    g.tick++
    animSpeed := 15
    if g.sm.Current == StateSleeping {
        animSpeed = 60
    } else if g.sm.Current == StateChasing {
        animSpeed = 8 // faster legs when chasing
    }
    if g.tick >= animSpeed {
        g.tick = 0
        g.frameIndex = (g.frameIndex + 1) % 2
    }

    return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
    var currentFrames []*ebiten.Image
    switch g.sm.Current {
    case StateWalking, StateChasing:
        currentFrames = walkFrames
    case StateIdle:
        currentFrames = idleFrames
    case StateSleeping:
        currentFrames = deadFrames // use Dead as sleep/rest
    }

    op := &ebiten.DrawImageOptions{}
    if g.facingLeft {
        op.GeoM.Scale(-1, 1)
        op.GeoM.Translate(96, 0)
    }
    op.GeoM.Scale(0.5, 0.5) // 96x96 * 0.5 = 48x48 on screen
    op.GeoM.Translate(g.x, g.y)

    screen.DrawImage(currentFrames[g.frameIndex], op)
    g.bubble.Draw(screen, g.x, g.y)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
    return screenWidth, screenHeight
}

func main() {
    quit := make(chan struct{})
    go runTray(quit)

    ebiten.SetWindowSize(screenWidth, screenHeight)
    ebiten.SetWindowTitle("Desktop Pet")
    ebiten.SetWindowDecorated(false)
    ebiten.SetWindowFloating(true)
    ebiten.SetScreenTransparent(true)

    if err := ebiten.RunGame(NewGame(quit)); err != nil && err != ebiten.Termination {
        log.Fatal(err)
    }
}