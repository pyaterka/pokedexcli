package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"pokedexcli/internal/pokeapi"
	"strings"
	"time"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	locationNext    string
	locationPrevius string
	pokedex         map[string]pokeapi.Pokemon
	client          *pokeapi.Client
}

var commands map[string]cliCommand

func commandExit(cfg *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for key, value := range commands {
		fmt.Printf("%s: %s\n", key, value.description)
	}
	return nil
}

func commandMap(cfg *config, args ...string) error {
	url := cfg.locationNext
	jsonLocations, err := cfg.client.GetPokemonLocations(url)

	if err != nil {
		return fmt.Errorf("error fetching locations: %v", err)
	}

	for _, location := range jsonLocations.Results {
		fmt.Printf("%s\n", location.Name)
	}

	if jsonLocations.Next != nil {
		cfg.locationNext = *jsonLocations.Next
	}
	if jsonLocations.Previous != nil {
		cfg.locationPrevius = *jsonLocations.Previous
	} else {
		cfg.locationPrevius = ""
	}

	return nil

}

func commandMapb(cfg *config, args ...string) error {
	if cfg.locationPrevius == "" {
		return fmt.Errorf("you're on the first page")
	}

	url := cfg.locationPrevius
	jsonLocations, err := cfg.client.GetPokemonLocations(url)

	if err != nil {
		return fmt.Errorf("error fetching locations: %v", err)
	}

	for _, location := range jsonLocations.Results {
		fmt.Printf("%s\n", location.Name)
	}

	if jsonLocations.Next != nil {
		cfg.locationNext = *jsonLocations.Next
	}
	if jsonLocations.Previous != nil {
		cfg.locationPrevius = *jsonLocations.Previous
	} else {
		cfg.locationPrevius = ""
	}

	return nil

}

func commandExplore(cfg *config, args ...string) error {
	areaToExplore := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + areaToExplore
	pokemonData, err := cfg.client.GetPokemons(url)
	if err != nil {
		return fmt.Errorf("error fetching locations: %v", err)
	}
	fmt.Printf("Exploring %s\n...", areaToExplore)
	fmt.Println("Found pokemon:")
	for _, pokemon := range pokemonData.PokemonEncounters {
		fmt.Printf("%s\n", pokemon.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("no pokemon is provided")
	}
	pokemonToCatch := args[0]

	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonToCatch
	pokemonInfo, err := cfg.client.GetPokemonInfo(url)
	if err != nil {
		return fmt.Errorf("error fetching pokemon: %v", err)
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonToCatch)

	randNum := rand.Intn(pokemonInfo.BaseExperience)
	if randNum <= 50 {
		fmt.Printf("%s was caught!\n", pokemonToCatch)
		cfg.pokedex[pokemonToCatch] = pokemonInfo
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", pokemonToCatch)
	}

	return nil

}

func commandInspect(cfg *config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("no pokemon is provided")
	}
	pokemonToInspect := args[0]

	pokemon, ok := cfg.pokedex[pokemonToInspect]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)

	}
	fmt.Println("Types:")
	for _, typeInfo := range pokemon.Types {
		fmt.Printf("  -%s\n", typeInfo.Type.Name)

	}
	return nil
}

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.pokedex) < 1 {
		return fmt.Errorf("No pokemons are caught")
	}
	for _, pokemon := range cfg.pokedex {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}

func main() {

	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},

		"help": {
			name:        "help",
			description: "Display a help message",
			callback:    commandHelp,
		},

		"map": {
			name:        "map",
			description: "20 next map locations",
			callback:    commandMap,
		},

		"mapb": {
			name:        "mapb",
			description: "20 previous map locations",
			callback:    commandMapb,
		},

		"explore": {
			name:        "explore",
			description: "finds pokemon at the given location",
			callback:    commandExplore,
		},

		"catch": {
			name:        "catch",
			description: "tries to catch given pokemon",
			callback:    commandCatch,
		},

		"inspect": {
			name:        "inspect",
			description: "prints info on pokemon if it was previously caught",
			callback:    commandInspect,
		},

		"pokedex": {
			name:        "pokedex",
			description: "lists all pokemons in pokedex",
			callback:    commandPokedex,
		},
	}

	cfg := config{
		locationNext: "https://pokeapi.co/api/v2/location-area/",
		pokedex:      make(map[string]pokeapi.Pokemon),
		client:       pokeapi.NewClient(5 * time.Second),
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		loweredText := strings.ToLower(input)
		words := strings.Fields(loweredText)
		firstWord := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		if command, exists := commands[firstWord]; exists {

			err := command.callback(&cfg, args...)
			if err != nil {
				fmt.Println(err)
			}

		} else {
			fmt.Println("Unknown command")
		}

	}

}
