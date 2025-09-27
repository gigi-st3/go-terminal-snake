package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/eiannone/keyboard"
)

type Vector2 struct {
	X, Y int8
}

const WINDOW_WIDTH int8 = 36
const WINDOW_HEIGHT int8 = 36

var direction Vector2 = Vector2{0,-1}
var directionBuffer Vector2 = Vector2{0,-1}
var snake []Vector2 = []Vector2{Vector2{WINDOW_WIDTH/2, WINDOW_HEIGHT/2 - 1}, Vector2{WINDOW_WIDTH/2, WINDOW_HEIGHT/2}, Vector2{WINDOW_WIDTH/2, WINDOW_HEIGHT/2 + 1}}
var apple Vector2 = Vector2{0,0}
var points uint = 0
var quit chan struct{} = make(chan struct{})

func handleKeys() {
	if err := keyboard.Open(); err != nil {
		panic(err)
	}
	defer func() {
		_ = keyboard.Close()
	}()

	for {
		char, key, err := keyboard.GetKey()
		if err != nil {
			panic(err)
		}
        if (char == 'w' || char == 'W' || key == keyboard.KeyArrowUp) && direction.Y != 1 {
			directionBuffer = Vector2{0,-1}
		} else if (char == 's' || char == 'S' || key == keyboard.KeyArrowDown) && direction.Y != -1 {
			directionBuffer = Vector2{0,1}
		} else if (char == 'a' || char == 'A' || key == keyboard.KeyArrowLeft) && direction.X != 1 {
			directionBuffer = Vector2{-1,0}
		} else if (char == 'd' || char == 'D' || key == keyboard.KeyArrowRight) && direction.X != -1 {
			directionBuffer = Vector2{1,0}
		} else if key == keyboard.KeyEsc {
			close(quit)
			break
		}
	}	
}

func render() {
	for i := range len(snake) {
		if i != 0 {
			Set(snake[i].X, snake[i].Y, 2)
		} else {
			Set(snake[i].X, snake[i].Y, 1)
		}
	}
	
	for x := range WINDOW_WIDTH {
		Set(x, 0, 4)
		Set(x, WINDOW_HEIGHT - 1, 4)
	}

	for y := range WINDOW_HEIGHT {
		Set(0, y, 4)
		Set(WINDOW_WIDTH - 1, y, 4)
	}

	Set(apple.X, apple.Y, 3)
	fmt.Print("Points: " + strconv.Itoa(int(points)) + "\n\n" + Render())
}

func isOnSnakeBody(pos Vector2) bool {
	for i := 0; i < len(snake) - 1; i++ {
		if snake[i + 1] == pos { return true }
	}
	return false
}

func randomApple() {
	for {
		apple = Vector2{int8(rand.Intn(int(WINDOW_WIDTH) - 2) + 1), int8(rand.Intn(int(WINDOW_HEIGHT) - 2) + 1)}
		if !isOnSnakeBody(apple) && apple != snake[0] { break }
	}
}

func win() {
	close(quit)
	fmt.Print("You Won")
}

func lose() {
	close(quit)
	fmt.Print("You lost with " + strconv.Itoa(int(points)) + " points")
}

func gameLoop() {
	Clear()
	Empty(WINDOW_WIDTH, WINDOW_HEIGHT)
	direction = directionBuffer
	newHead := Vector2{snake[0].X + direction.X, snake[0].Y + direction.Y}
	snake = append([]Vector2{newHead}, snake...)
    if (apple == snake[0]) {
		points++
		randomApple()
	} else {
		snake = snake[:len(snake)-1]
	}
	if len(snake) >= int(WINDOW_HEIGHT) * int(WINDOW_WIDTH) - 1 {
		win()
	} else if isOnSnakeBody(snake[0]) || snake[0].X <= 0 || snake[0].X >= WINDOW_WIDTH - 1 || snake[0].Y <= 0 || snake[0].Y >= WINDOW_HEIGHT - 1 {
		lose()
	} else { render() }
}

func main() {
	Empty(WINDOW_WIDTH, WINDOW_HEIGHT)
	randomApple()
	ticker := time.NewTicker(120 * time.Millisecond)
	go func() {
	    for {
	       select {
	        case <- ticker.C:
	            gameLoop()
	        case <- quit:
	            ticker.Stop()
	            return
	        }
	    }
	}()
	handleKeys()
}