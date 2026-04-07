package main

import (
	"golang.org/x/term"

	"fmt"
	"os"
	"snake/game"
	"time"
)

func readKey(b []byte) game.Direction {
	if b[0] == 27 && b[1] == 91 {
		switch b[2] {
		case 65:
			return game.Up
		case 66:
			return game.Down
		case 67:
			return game.Right
		case 68:
			return game.Left
		}
	}
	return game.Right
}

func main() {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)
	quitChan := make(chan struct{})

	//to change the width and hight change values here
	g := game.NewGame(40, 20)
	intialSpeed := 200
	ticker := time.NewTicker(time.Duration(g.GetSpeed()) * time.Millisecond)
	defer ticker.Stop()

	dirChan := make(chan game.Direction)
	go func() {
		buf := make([]byte, 3)
		for {
			_, err := os.Stdin.Read(buf)
			if err != nil {
				panic(err)
			}
			if string(buf[0]) == "q" {
				close(quitChan)
				return
			}
			dirChan <- readKey(buf)
		}
	}()
loop:
	for {
		select {
		case <-quitChan:
			break loop

		case <-ticker.C:
			select {
			case dir := <-dirChan:
				g.SetDirection(dir)
			default:
			}
			g.Move()
			if g.IsGameOver() {
				break loop
			}
			if g.GetSpeed() != intialSpeed {
				intialSpeed = g.GetSpeed()
				ticker.Stop()
				ticker = time.NewTicker(time.Duration(intialSpeed) * time.Millisecond)
			}
			g.Render()
		}
	}
	fmt.Print("\033[H\033[2J") // clear screen
	fmt.Print("Game Over!\r\n")
	fmt.Printf("Final Score: %d\r\n", g.Getscore())
}
