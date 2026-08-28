package main

import (
	"bufio"
	"fmt"
	"time"

	"os"

	"github.com/Long-meow/pokedex/internal/pokeapi"
	"github.com/Long-meow/pokedex/userinput"
)

type clicommand struct {
	name        string
	description string
	callback    func(*config) error
}

var commandMapCli = map[string]clicommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "Print the help message",
		callback:    commandHelp,
	},
	"map": {
		name:        "map",
		description: "Print the next 20 location areas",
		callback:    commandMap,
	},
	"mapb": {
		name:        "mapb",
		description: "Print the previous 20 location areas",
		callback:    commandMapBack,
	},
	"explore": {
		name:        "explore",
		description: "Explore the pokemon at area",
		callback:    commandExplore,
	},
	"catch": {
		name:        "catch",
		description: "Add pokemon to pokedex",
		callback:    commandCatch,
	},
}

type config struct {
	commandList map[string]clicommand
	nextUrl     *string
	previousUrl *string
	client      pokeapi.Client
	args        []string
	pokedex     map[string]pokeapi.Pokemon
}

func main() {
	newClient := pokeapi.NewClient(5*time.Second, 30*time.Second)
	m := make(map[string]pokeapi.Pokemon)
	currentState := config{commandList: commandMapCli, previousUrl: nil, nextUrl: nil, client: newClient, args: []string{}, pokedex: m}
	repl(&currentState)
}

func repl(state *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("Pokedex > ")

		if scanner.Scan() {

			if len(scanner.Text()) == 0 {
				fmt.Println("Type something...")
			} else {
				userWords := userinput.CleanInput(scanner.Text())
				if command, ok := state.commandList[userWords[0]]; ok {
					(*state).args = userWords[1:]
					err := command.callback(state)
					if err != nil {
						fmt.Println(err)
					}

				} else {
					fmt.Println("Unknown command")
				}
			}
		}
	}
}

func commandExit(state *config) error {
	fmt.Printf("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(state *config) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex`)
	return nil
}

func commandMap(state *config) error {
	listLocation, err := (*state).client.ListLocations((*state).nextUrl)
	if err != nil {
		return err
	}
	for _, loc := range listLocation.Results {
		fmt.Println(loc.Name)
	}
	(*state).nextUrl = listLocation.Next
	(*state).previousUrl = listLocation.Previous
	return nil
}

func commandMapBack(state *config) error {
	listLocation, err := (*state).client.ListLocations((*state).previousUrl)
	if err != nil {
		return err
	}
	for _, loc := range listLocation.Results {
		fmt.Println(loc.Name)
	}
	(*state).nextUrl = listLocation.Next
	(*state).previousUrl = listLocation.Previous
	return nil
}

func commandExplore(state *config) error {
	if len((*state).args) == 0 {
		return fmt.Errorf("Type in an area")
	}
	listPokemon, err := (*state).client.ListPokemonsArea((*state).args[0])
	if err != nil {
		(*state).args = nil
		return err
	}
	fmt.Printf("Exploring %s...\n", (*state).args[0])
	fmt.Println("Found pokemons: ")
	for _, pokemon := range listPokemon.PokemonEncounters {
		fmt.Printf(" - %v\n", pokemon.Pokemon.Name)
	}
	(*state).args = nil
	return nil
}

func commandCatch(state *config) error {

	if len((*state).args) == 0 {
		return fmt.Errorf("Type in a pokemon name")
	}
	pokemonName := (*state).args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	newPokemon, err := state.client.GetPokemonArea(pokemonName)
	if err != nil {
		return err
	}
	(*state).pokedex[pokemonName] = newPokemon
	fmt.Printf("%s was caught!\n", pokemonName)
	state.args = nil
	return nil

}
