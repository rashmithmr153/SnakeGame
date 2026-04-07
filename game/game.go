package game

import (
	"fmt"
	"math/rand"
)

type Direction int

const (
	Up Direction = iota
	Down
	Right
	Left
)

type Position struct {
	x int
	y int
}

type GridSize struct {
	Width  int
	Height int
}

type Snake struct {
	Body    []Position
	CurDirc Direction
}

type Game struct {
	snake      Snake
	grid       GridSize
	foodPos    Position
	score      int
	speed      int
	isGameOver bool
}

func (P *Position) Generate(w, h int) {
	P.x = rand.Intn(w)
	P.y = rand.Intn(h)
}

func (g *Game) Move() {
	dir := g.snake.CurDirc
	head := g.snake.Body[0]
	switch dir {
	case Right:
		head.x += 1
	case Up:
		head.y -= 1
	case Down:
		head.y += 1
	case Left:
		head.x -= 1
	}
	if isSnake(head.x, head.y, g.snake) || isBoundries(head.x, head.y, g.grid) {
		g.isGameOver = true
		return
	}
	g.snake.Body = append([]Position{head}, g.snake.Body...)
	if isFood(head.x, head.y, g.foodPos) {
		g.foodPos.Generate(g.grid.Width, g.grid.Height)
		g.score += 5
		g.speed -= 20
	} else {
		g.snake.Body = g.snake.Body[:len(g.snake.Body)-1]
	}
}

func oppositeDir(d Direction) Direction {
	switch d {
	case Right:
		return Left
	case Left:
		return Right
	case Down:
		return Up
	case Up:
		return Down
	}
	return d
}

func (g *Game) SetDirection(d Direction) {
	if d != oppositeDir(g.snake.CurDirc) {
		g.snake.CurDirc = d
	}
}

func (g *Game) IsGameOver() bool {
	return g.isGameOver
}

func (g *Game) Getscore() int {
	return g.score
}

func (g *Game) GetSpeed() int {
	if g.speed > 50 {
		return g.speed
	}
	return 50
}

func (g *Game) Render() {
	frame := "\033[H\033[2J"
	frame += fmt.Sprintf("score: %d\r\n", g.Getscore())
	frame += fmt.Sprintf("speed: %d\r\n", g.GetSpeed())
	frame += "+ -------------------------------------- +\r\n"
	for i := 0; i < g.grid.Height; i++ {
		frame += "|"
		for j := 0; j < g.grid.Width; j++ {
			if j == g.snake.Body[0].x && i == g.snake.Body[0].y {
				frame += ">"
			} else if isSnake(j, i, g.snake) {
				frame += "0"
			} else if isFood(j, i, g.foodPos) {
				frame += "X"
			} else {
				frame += " "
			}
		}
		frame += "|\r\n"
	}
	frame += "+ -------------------------------------- +\r\n"
	fmt.Print(frame)
}

func isBoundries(w, h int, grid GridSize) bool {
	if w < 0 || w >= grid.Width || h < 0 || h >= grid.Height {
		return true
	}
	return false
}

func isSnake(w int, h int, s Snake) bool {
	for _, segment := range s.Body {
		if w == segment.x && h == segment.y {
			return true
		}
	}
	return false
}

func isFood(w, h int, p Position) bool {
	if w == p.x && h == p.y {
		return true
	}
	return false
}

func NewGame(width, height int) *Game {

	snakePostion := make([]Position, 3)

	snakePostion[0] = Position{
		x: width / 2,
		y: height / 2,
	}
	snakePostion[1] = Position{
		x: (width / 2) - 1,
		y: height / 2,
	}
	snakePostion[2] = Position{
		x: (width / 2) - 2,
		y: height / 2,
	}

	snake := &Snake{
		Body:    snakePostion,
		CurDirc: Right,
	}

	grid := GridSize{
		Width:  width,
		Height: height,
	}

	var newFoodPos Position
	newFoodPos.Generate(width, height)

	return &Game{
		snake:      *snake,
		grid:       grid,
		score:      0,
		speed:      200,
		foodPos:    newFoodPos,
		isGameOver: false,
	}
}
