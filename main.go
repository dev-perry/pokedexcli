package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var supportedCommands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "Displays the help message",
		callback:    commandHelp,
	},
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		clean := cleanInput(input)
		command, commandOk := supportedCommands[clean[0]]
		if commandOk {
			command.callback()
		} else {
			fmt.Println("Unknown command")
		}
	}

}

func cleanInput(text string) []string {
	inputs := strings.Fields(text)
	for i := range inputs {
		inputs[i] = strings.ToLower(inputs[i])
	}
	return inputs
}

func commandExit() error {
	_, err := fmt.Println("Closing the Pokedex... Goodbye!")
	if err != nil {
		os.Exit(1)
		return err
	}
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println(`
	Welcome to the Pokedex!
	Usage:
	
	help: Displays a help message
	exit: Exit the Pokedex`)

	return nil
}
