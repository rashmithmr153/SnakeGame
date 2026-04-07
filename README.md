# Snake Game

A terminal-based snake game written in Go, playable directly in your terminal using raw keyboard input.

## Requirements

- Go 1.21 or higher
- A Unix-based terminal (Linux or macOS)

## Installation

Clone the repository and install dependencies:

```bash
git clone git@github.com:rashmithmr153/SnakeGame.git
cd SnakeGame
go mod tidy
```

## Running the Game

```bash
go run .
```

## How to Play

Use the arrow keys to control the snake. Eat the food marked with `X` to grow longer and increase your score. The game ends if the snake hits a wall or runs into itself.

| Key        | Action       |
|------------|--------------|
| Arrow Up   | Move up      |
| Arrow Down | Move down    |
| Arrow Left | Move left    |
| Arrow Right| Move right   |
| q          | Quit         |

## Features

- Real-time terminal rendering with no flicker
- Score tracking — 5 points per food eaten
- Speed increases as your score goes up
- Distinct head and body characters for the snake
- Clean game over screen with final score
- Graceful quit with `q`

## Project Structure

```
snake/
  main.go       - Entry point, input handling, game loop
  game/
    game.go     - Game logic, rendering, movement, collision detection
```

## How It Works

The game runs two concurrent loops:

- An input goroutine reads raw keypresses and sends directions over a channel
- The main loop ticks on a timer, reads the latest direction, moves the snake, and renders the frame

Communication between the two loops is handled via Go channels, avoiding data races.
