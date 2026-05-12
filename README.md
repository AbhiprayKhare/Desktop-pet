# 🐾 Desktop Pet

A lightweight animated desktop pet that lives on your screen — built with Go and Ebitengine.

Inspired by old-school desktop pets like Neko and Desktop Goose, this pet walks, idles,
sleeps, chases your cursor, and occasionally says something funny — all in a transparent
always-on-top overlay window.

---

## ✨ Features

- 🚶 Walks across your screen randomly
- 😴 Idles and sleeps on its own
- 🏃 Chases your mouse cursor when you get close
- 💬 Random speech bubbles
- 🔄 Smooth sprite animation
- 🪟 Transparent, borderless, always-on-top window
- 🗂️ System tray icon to quit cleanly
- 📦 Single `.exe` — no installer needed

---

## 🛠️ Built With

- [Go](https://golang.org/)
- [Ebitengine](https://ebitengine.org/) — 2D game engine for Go
- [getlantern/systray](https://github.com/getlantern/systray) — system tray support

---

## 🚀 Getting Started

### Prerequisites
- Go 1.21+
- Windows (Linux/Mac support planned)

### Run from source

```bash
git clone https://github.com/YOUR_USERNAME/desktop-pet
cd desktop-pet
go run .
```

### Build standalone `.exe`

```bash
go build -ldflags="-H windowsgui" -o desktop-pet.exe .
```

---

## 📁 Project Structure
