package main

import "github.com/hajimehoshi/ebiten/v2"

var (
    walkFrames []*ebiten.Image
    idleFrames []*ebiten.Image
    deadFrames []*ebiten.Image
)

func loadFrames() {
    walkSheet := loadSprite("assets/Walk.png")
    idleSheet := loadSprite("assets/Idle.png")
    deadSheet := loadSprite("assets/Dead.png")

    walkFrames = sliceSheet(walkSheet, 96, 96, 8)
    idleFrames = sliceSheet(idleSheet, 96, 96, 8)
    deadFrames = sliceSheet(deadSheet, 96, 96, 5)
}