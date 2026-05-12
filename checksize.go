//go:build ignore

package main

import (
    "fmt"
    "image"
    _ "image/png"
    "os"
)

func main() {
    files := []string{"assets/Walk.png", "assets/Idle.png", "assets/Dead.png"}
    for _, f := range files {
        file, _ := os.Open(f)
        img, _, _ := image.DecodeConfig(file)
        file.Close()
        fmt.Printf("%s: %dx%d\n", f, img.Width, img.Height)
    }
}