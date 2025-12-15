package main

import (
	"fmt"
	"os"
	"math/rand"
	"strings"
	"slices"
)

func get_random(s []string) string {
	choice := s[rand.Intn(len(s))]
	return choice
}

func help() {
	fmt.Println("Использование: \n\tacpr - выбор из персонажей acpr\n\txrd - выбор из персонажей xrd\n\tstrive - выбор из персонажей strive")
}

func main() {
	if len(os.Args) < 2{
		fmt.Println("Ошибка!!! Неправильный аргумент!")
		help()
		return
	}

	var game string

	switch strings.ToLower(os.Args[1]) {
		case "xrd":
			game = "xrd";
		case "strive":
			game = "strive";
		case "acpr":
			game = "acpr";
		default:
			fmt.Println("Ошибка!!! Неправильный аргумент!")
			help()
			return
	}

	roster := map[string][]string {
		"Slayer": {"acpr", "xrd", "strive"},
		"A.B.A": {"acpr", "strive"},
		"I-No": {"acpr", "xrd", "strive"},
		"Leo": {"xrd", "strive"},
	}

	var characters []string

	for character, games := range roster {
		if slices.Contains(games, game){
			//fmt.Println(character, games)
			characters = append(characters, character)
		}
	}

	fmt.Printf("Выбор из %s: %s", strings.Title(game), get_random(characters))
}
