// +build !windows

package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Drop represents a single falling drop.
type Drop struct {
	Start      int
	Col        int
	Length     int
	Speed      int
	Dimmed     bool
	Color      string
	Position   int
	LastUpdate time.Time
	Active     bool
}

// DigitalRain holds the state for the effect.
type DigitalRain struct {
	Lines   int
	Columns int
	Symbols string
	Drops   []Drop
	Colors  []string
}

// initTerm switches to the alternate screen, clears it and hides the cursor, then disables echo.
func (dr *DigitalRain) initTerm() {
	fmt.Print("\033[?1049h\033[2J\033[?25l")
	exec.Command("stty", "-echo").Run()

dr.updateTerminalSize()
}

// updateTerminalSize obtains terminal dimensions via 'stty size'.
func (dr *DigitalRain) updateTerminalSize() {
	out, err := exec.Command("stty", "size").Output()
	if err != nil {
		dr.Lines = 24
		dr.Columns = 80
		return
	}
	parts := strings.Fields(string(out))
	if len(parts) >= 2 {
		dr.Lines, _ = strconv.Atoi(parts[0])
		dr.Columns, _ = strconv.Atoi(parts[1])
	}
}

// deinitTerm restores the normal screen and enables echo.
func (dr *DigitalRain) deinitTerm() {
	fmt.Print("\033[?1049l\033[?25h")
	exec.Command("stty", "echo").Run()
}

// printTo prints a character at a given row and column with the specified ANSI color and boldness.
func (dr *DigitalRain) printTo(char string, row, col int, color string, bold int) {
	fmt.Printf("\033[%d;%dH\033[%d;38;2;%sm%s\033[m", row, col, bold, color, char)
}

// createDrop generates a new drop with random properties.
func (dr *DigitalRain) createDrop() Drop {
	return Drop{
		Start:      rand.Intn(max(dr.Lines/9, 1)),
		Col:        rand.Intn(dr.Columns) + 1,
		Length:     rand.Intn(dr.Lines/2) + 2,
		Speed:      rand.Intn(9) + 1,
		Dimmed:     rand.Intn(4) > 0,
		Color:      dr.Colors[rand.Intn(len(dr.Colors))],
		Position:   0,
		LastUpdate: time.Now(),
		Active:     true,
	}
}

// updateDrop updates the position of a drop, renders it, and deactivates it when done.
func (dr *DigitalRain) updateDrop(drop *Drop) {
	elapsed := time.Since(drop.LastUpdate)
	if elapsed >= time.Duration(drop.Speed)*100*time.Millisecond {
		drop.Position++
		drop.LastUpdate = time.Now()
		currentRow := drop.Start + drop.Position
		if currentRow > dr.Lines+drop.Length {
			drop.Active = false
			return
		}
		// Use runes to correctly select multi-byte characters
		runes := []rune(dr.Symbols)
		symbol := string(runes[rand.Intn(len(runes))])
		if currentRow <= dr.Lines && !drop.Dimmed {
			dr.printTo(symbol, currentRow, drop.Col, drop.Color, 1)
		}
		if currentRow > drop.Start && currentRow-1 <= dr.Lines {
			dr.printTo(symbol, currentRow-1, drop.Col, drop.Color, 2)
		}
		clearRow := currentRow - drop.Length
		if clearRow > 0 && clearRow <= dr.Lines {
			fmt.Printf("\033[%d;%dH\033[m ", clearRow, drop.Col)
		}
	}
}

// run is the main event loop for the digital rain effect.
func (dr *DigitalRain) run() {
	lastDropTime := time.Now()
	for {
		now := time.Now()
		if now.Sub(lastDropTime) >= 100*time.Millisecond {
			dr.Drops = append(dr.Drops, dr.createDrop())
			lastDropTime = now
		}
		var activeDrops []Drop
		for i := range dr.Drops {
			if dr.Drops[i].Active {
				dr.updateDrop(&dr.Drops[i])
				activeDrops = append(activeDrops, dr.Drops[i])
			}
		}
		dr.Drops = activeDrops
		if len(dr.Drops) > 100 {
			dr.Drops = dr.Drops[len(dr.Drops)-50:]
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// setupSignalHandlers configures signal handling for window resize and termination.
func setupSignalHandlers(dr *DigitalRain) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGWINCH)
	go func() {
		for sig := range sigChan {
			switch sig {
			case syscall.SIGWINCH:
				dr.updateTerminalSize()
			case syscall.SIGINT, syscall.SIGTERM:
				dr.deinitTerm()
				os.Exit(0)
			}
		}
	}()
}

func main() {
	rand.Seed(time.Now().UnixNano())
	dr := &DigitalRain{
		Symbols: "ｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄナニヌネノハヒフヘホマミムメモヤユヨラリルレロワヲンABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@#$%&*",
		Colors:  []string{"102;255;102", "255;176;0", "169;169;169"},
	}

dr.initTerm()
	setupSignalHandlers(dr)
	dr.run()
}
