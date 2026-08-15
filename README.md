# Game-Of-Life

A clone of Conway's Game of Life made with Go using Ebiten.

![Preview One](images/screenshot_1.png)

![Preview Two](images/screenshot_2.png)

# How To Run

1. Browser

Play at [https://smail1111.github.io/game-of-life/](https://smail1111.github.io/game-of-life/)

2. Command Line

If you do not have Go installed, install Go by running `curl -sS https://webi.sh/golang | sh` in your terminal on Linux/WSL/macOS,
or follow the [official Golang installation instructions](https://go.dev/doc/install)

Then run

`go run github.com/smail1111/game-of-life@latest`

# Controls

Tab -> Switch between drawing and running mode.

Left Click -> Place a tile in drawing mode.

Right Click -> Remove a tile in drawing mode.

R -> Reset the grid in drawing mode.

Mouse Wheel Up/Down -> Zoom in and out. (Up increases tile size and down decreases tile size)

Shift + Mouse Wheel Up/Down -> Slow Down/Speed Up. (Up increases frames per tick and down decreases frames per tick.)

Shift + Left Click -> Move the mouse around to scroll.

G -> Switch between showing and not showing grid. (Rendering the grid heavily impacts performance.)