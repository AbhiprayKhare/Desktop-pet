package main

import (
    "image/color"
    "math/rand"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/ebitenutil"
    "github.com/hajimehoshi/ebiten/v2/text"
    "golang.org/x/image/font/basicfont"
)

var messages = []string{
    "RAAARR!",
    "Bloood :p",
    "Come clooooser!",
    "i'm hungry...",
    "zzzz.....",
    "huhhhhh?",
    "Hire Abhipray",
    "*hizzzzzz*",
    "GO GOA GONE",
    "i saw a humannnnn!",
}

type Bubble struct {
    text    string
    visible bool
    ticks   int // how long to show
}

func NewBubble() *Bubble {
    return &Bubble{}
}

func (b *Bubble) Update() {
    if b.visible {
        b.ticks--
        if b.ticks <= 0 {
            b.visible = false
        }
        return
    }

    // Random chance to show a bubble every tick (1 in 300 ~ every 5 sec)
    if rand.Intn(100) == 0 {
        b.text = messages[rand.Intn(len(messages))]
        b.ticks = 60 * 3 // show for 3 seconds
        b.visible = true
    }
}

func (b *Bubble) Draw(screen *ebiten.Image, x, y float64) {
    if !b.visible {
        return
    }

    // Bubble position — above the character
    bx := x
    by := y - 30

    // Background box
    boxW := float64(len(b.text)*7 + 16)
    boxH := float64(24)

    // White box
    ebitenutil.DrawRect(screen, bx, by, boxW, boxH, color.RGBA{255, 255, 255, 220})

    // Black border
    ebitenutil.DrawRect(screen, bx, by, boxW, 2, color.RGBA{0, 0, 0, 255})
    ebitenutil.DrawRect(screen, bx, by+boxH-2, boxW, 2, color.RGBA{0, 0, 0, 255})
    ebitenutil.DrawRect(screen, bx, by, 2, boxH, color.RGBA{0, 0, 0, 255})
    ebitenutil.DrawRect(screen, bx+boxW-2, by, 2, boxH, color.RGBA{0, 0, 0, 255})

    // Little tail pointing down to character
    ebitenutil.DrawRect(screen, bx+10, by+boxH, 8, 8, color.RGBA{255, 255, 125, 220})
    ebitenutil.DrawRect(screen, bx+10, by+boxH+6, 8, 2, color.RGBA{0, 0, 0, 255})

    // Text
    text.Draw(screen, b.text, basicfont.Face7x13, int(bx)+8, int(by)+16, color.RGBA{255, 0, 0, 255})
}