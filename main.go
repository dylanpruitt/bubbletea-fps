package main

import (
	"fmt"
	"math"
	"os"
    "strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type UIState int

const (
	// temp state to show "loading..." message while we wait
	// to get terminal width/height
	UIStateLoading UIState = iota
	// main UI state
	UIStateMain
)

type model struct {
	uiState UIState
	// world map state
	mapWidth int // map width = height
	worldMap []byte
	// player position on map
	playerX     float64
	playerY     float64
	playerAngle float64
	// state for rendering
	screenWidth  int
	screenHeight int

	maxDepth  float64
	moveSpeed float64
	fov       float64
	// state for tracking FPS
	currTime  time.Time
	deltaTime float64
}

func initialModel() model {
	return model{
		uiState:  UIStateLoading,
		mapWidth: 16,
		worldMap: []byte(
			"################" +
				"#............#.#" +
				"#..##........#.#" +
				"#..#...........#" +
				"#...........####" +
				"#...........#..#" +
				"###.........#..#" +
				"#..............#" +
				"#.#............#" +
				"###............#" +
				"#..............#" +
				"#..............#" +
				"#..............#" +
				"#.........##...#" +
				"#..............#" +
				"################",
		),
		playerX:     8.0,
		playerY:     8.0,
		playerAngle: 0.0,
		maxDepth:    16.0,
		moveSpeed:   10.0,
		fov:         math.Pi / 4.0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

type TickMsg struct {
	newTime   time.Time
	deltaTime float64
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
			// handle player rotation
		case "a":
			m.playerAngle -= 0.75 * m.moveSpeed * m.deltaTime
		case "d":
			m.playerAngle += 0.75 * m.moveSpeed * m.deltaTime
		// handle player forwards/backwards movement
		case "w":
			m.playerX += math.Cos(m.playerAngle) * m.moveSpeed * m.deltaTime
			m.playerY += math.Sin(m.playerAngle) * m.moveSpeed * m.deltaTime

			if m.worldMap[int(m.playerY)*m.mapWidth+int(m.playerX)] == '#' {
				m.playerX -= math.Cos(m.playerAngle) * m.moveSpeed * m.deltaTime
				m.playerY -= math.Sin(m.playerAngle) * m.moveSpeed * m.deltaTime
			}
		case "s":
			m.playerX -= math.Cos(m.playerAngle) * m.moveSpeed * m.deltaTime
			m.playerY -= math.Sin(m.playerAngle) * m.moveSpeed * m.deltaTime

			if m.worldMap[int(m.playerY)*m.mapWidth+int(m.playerX)] == '#' {
				m.playerX += math.Cos(m.playerAngle) * m.moveSpeed * m.deltaTime
				m.playerY += math.Sin(m.playerAngle) * m.moveSpeed * m.deltaTime
			}
		}
	case tea.WindowSizeMsg:
		m.screenHeight = msg.Height
		m.screenWidth = msg.Width
		m.uiState = UIStateMain
		m.currTime = time.Now()
		return m, tick(m)
	case TickMsg:
		// constantly updating m.deltaTime makes movement smooth
		// regardless of FPS
		m.currTime = msg.newTime
		m.deltaTime = msg.deltaTime

		return m, tick(m)
	}

	return m, nil
}

func tick(m model) tea.Cmd {
	return func() tea.Msg {
		currTime := time.Now()
		time.Sleep(time.Millisecond * 10)

		return TickMsg{
			newTime:   currTime,
			deltaTime: float64(currTime.Sub(m.currTime).Seconds()),
		}
	}
}

func (m model) View() tea.View {
	s := "Loading..."

	if m.uiState == UIStateMain {
		s = m.renderFPSView()
	}

	v := tea.NewView(s)
	v.WindowTitle = "Bubbletea Raycasting Demo"

	return v
}

func (m model) renderFPSView() string {
	screenBuffer := make([]rune, m.screenWidth*m.screenHeight)

	for x := 0; x < m.screenWidth; x++ {
		rayAngle := (m.playerAngle - m.fov/2.0) + (m.fov * float64(x) / float64(m.screenWidth))

		// get X/Y unit vector from ray angle
		rayX := math.Cos(rayAngle)
		rayY := math.Sin(rayAngle)

		distanceFromWall := 0.0
		step := 0.1

		hitWall := false
		boundary := false

		// calculate distanceFromWall/boundary
		for !hitWall {
			distanceFromWall += step

			nextPlayerX := m.playerX + rayX*distanceFromWall
			nextPlayerY := m.playerY + rayY*distanceFromWall
			// get tile X/Y coordinates - used to lookup tile index
			tileX := int(nextPlayerX)
			tileY := int(nextPlayerY)

			if tileX < 0 || tileX >= m.mapWidth || tileY < 0 || tileY >= m.mapWidth {
				// if ray is out-of-bounds, set distance to max
				hitWall = true
				distanceFromWall = m.maxDepth
			} else if m.worldMap[tileY*m.mapWidth+tileX] == '#' {
				hitWall = true

				// get fractional part of nextPlayerX/Y
				fracX := nextPlayerX - float64(tileX)
				fracY := nextPlayerY - float64(tileY)

				// if fractional part is close enough to a tile corner mark as a boundary
				boundThreshold := 0.10

				if (fracX <= boundThreshold || fracX >= 1.0-boundThreshold) &&
					(fracY <= boundThreshold || fracY >= 1.0-boundThreshold) {
					boundary = true
				}
			}
		}

		ceiling := int(float64(m.screenHeight)/2 - float64(m.screenHeight)/distanceFromWall)
		floor := m.screenHeight - ceiling

		// render column to screen buffer
		for y := 0; y < m.screenHeight; y++ {
			if y <= ceiling {
				screenBuffer[y*m.screenWidth+x] = '#'
			} else if y <= floor {
				if boundary {
					screenBuffer[y*m.screenWidth+x] = 'I'
				} else {
                    shade := ' '
                    
                    if distanceFromWall <= m.maxDepth / 4.0 {
                        shade = 0x2588
                    } else if distanceFromWall <= m.maxDepth / 3.0 {
                        shade = 0x2593
                    } else if distanceFromWall <= m.maxDepth / 2.0 {
                        shade = 0x2592
                    } else if distanceFromWall <= m.maxDepth {
                        shade = 0x2591
                    }
                    
					screenBuffer[y*m.screenWidth+x] = shade
				}
			} else {
				screenBuffer[y*m.screenWidth+x] = '-'
			}
		}
	}

    // display player position/FPS/minimap
	statsBar := []rune(fmt.Sprintf("X=%3.2f Y=%3.2f A=%3.2f FPS=%3.2f", m.playerX, m.playerY, m.playerAngle, (1.0 / m.deltaTime)))
	copy(screenBuffer, statsBar)

	for y := 0; y < m.mapWidth; y++ {
		for x := 0; x < m.mapWidth; x++ {
            if int(m.playerX) == x && int(m.playerY) == y {
                screenBuffer[(y+1)*m.screenWidth+x] = 'P'
            } else {
                screenBuffer[(y+1)*m.screenWidth+x] = rune(m.worldMap[y*m.mapWidth+x])
            }
		}
	}

	screenStringBuilder := strings.Builder{}
    screenStringBuilder.Grow(m.screenHeight*m.screenWidth)

    for i := range m.screenHeight*m.screenWidth {
        screenStringBuilder.WriteRune(screenBuffer[i])
        if i % m.screenWidth == m.screenWidth-1 && i / m.screenWidth != m.screenHeight-1 {
            screenStringBuilder.WriteRune('\n')
        }
    }

	return screenStringBuilder.String()
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
