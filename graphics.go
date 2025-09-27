package main

import (
	"os"
	"os/exec"
	"runtime"
)

const PIXEL string = "  "
const RED string = "\033[101m"
const GREEN string = "\033[102m"
const CYAN string = "\033[106m"
const WHITE string = "\033[107m"
const RESET string = "\033[0m"

var canvas [][]uint8

func Empty(width int8, height int8) {
	temp := make([][]uint8, height)
	for i := range height {
		temp[i] = make([]uint8, width)
	}
	canvas = temp
}

func Set(x int8, y int8, value uint8) {
	canvas[y][x] = value
}

func toChar(pixel uint8) string {
	switch pixel {
	case 0:
		return PIXEL + RESET
	case 1:
		return CYAN + PIXEL + RESET
	case 2:
		return GREEN + PIXEL + RESET
	case 3:
		return RED + PIXEL + RESET
	case 4:
		return WHITE + PIXEL + RESET
	default:
		panic("Unexpected pixel value while parsing to character")
	}
}

func Render() string {
	rendered := ""
	for y := range len(canvas) {
		for x := range len(canvas[y]) {
			pixel := canvas[y][x]
			rendered += toChar(pixel)
		}
		rendered += "\n"
	}
	return rendered
}

func Clear() {
	if runtime.GOOS == "windows" {
        cmd := exec.Command("cmd", "/c", "cls")
        cmd.Stdout = os.Stdout
        cmd.Run()
    } else {
        cmd := exec.Command("clear")
        cmd.Stdout = os.Stdout
        cmd.Run()
    }
}