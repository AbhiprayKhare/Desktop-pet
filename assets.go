package main

import (
    "bytes"
    "image"
    _ "image/png"
    "embed"

    "github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/Walk.png assets/Idle.png assets/Dead.png
var assetFiles embed.FS

func loadSprite(path string) *ebiten.Image {
    data, _ := assetFiles.ReadFile(path)
    img, _, _ := image.Decode(bytes.NewReader(data))
    return ebiten.NewImageFromImage(img)
}

// Slice a sprite sheet into frames
func sliceSheet(sheet *ebiten.Image, frameWidth, frameHeight, frameCount int) []*ebiten.Image {
    frames := make([]*ebiten.Image, frameCount)
    for i := 0; i < frameCount; i++ {
        frames[i] = sheet.SubImage(image.Rect(
            i*frameWidth, 0,
            (i+1)*frameWidth, frameHeight,
        )).(*ebiten.Image)
    }
    return frames
}