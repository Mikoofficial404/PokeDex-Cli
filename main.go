package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/mikoxyz/pokedexcli/internal/pokecache"
	"io"
	"math/rand"
	"net/http"
	"os"
	"time"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type detailResponse struct {
	PokemonEncounters []pokemonEncounter `json:"pokemon_encounters"`
}

type pokeResponse struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
}

type pokemonEncounter struct {
	Pokemon pokemon `json:"pokemon"`
}

type pokemon struct {
	Name string `json:"name"`
}

type config struct {
	next     *string
	previous *string
	Cache    *pokecache.Cache
	Catch    map[string]pokeResponse
}

type locationAreaResponse struct {
	Next     *string
	Previous *string
	Results  []locationArea
}

type locationArea struct {
	Name string
	URL  string
}

var commands = map[string]cliCommand{}

func commandExit(c *config, args []string) error {
	fmt.Print("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}
func commandMap(c *config, args []string) error {

	var targetStruct locationAreaResponse
	res, err := http.Get(*c.next)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	err = json.NewDecoder(res.Body).Decode(&targetStruct)
	if err != nil {
		return err
	}
	for _, trgt := range targetStruct.Results {
		fmt.Printf("%s\n", trgt.Name)
	}
	c.next = targetStruct.Next
	c.previous = targetStruct.Previous
	return nil
}

func commandMapb(c *config, args []string) error {
	var targetStruct locationAreaResponse
	if c.previous == nil {
		fmt.Print("you're on the first page")
		return nil
	}
	res, err := http.Get(*c.previous)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	err = json.NewDecoder(res.Body).Decode(&targetStruct)
	if err != nil {
		return err
	}
	for _, trgtMap := range targetStruct.Results {
		fmt.Printf("%s\n", trgtMap.Name)
	}
	c.next = targetStruct.Next
	c.previous = targetStruct.Previous
	return nil
}

func commandExplore(c *config, args []string) error {

	if len(args) < 1 {
		return fmt.Errorf("explore: missing location area name")
	}
	baseUrl := "https://pokeapi.co/api/v2/location-area/"
	areaName := args[0]
	targetUrl := baseUrl + areaName
	if val, ok := c.Cache.Get(targetUrl); ok {
		var result detailResponse
		if err := json.Unmarshal(val, &result); err != nil {
			return err
		}
		fmt.Printf("Exploring %s...\n", areaName)
		fmt.Println("Found Pokemon:")
		for _, encounter := range result.PokemonEncounters {
			fmt.Printf(" - %s\n", encounter.Pokemon.Name)
		}
		return nil
	} else {
		res, err := http.Get(targetUrl)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		var resDetail detailResponse

		err = json.Unmarshal(body, &resDetail)
		if err != nil {
			return err
		}
		c.Cache.Add(targetUrl, body)
		fmt.Printf("Exploring %s...\n", areaName)
		fmt.Println("Found Pokemon:")
		for _, trgtName := range resDetail.PokemonEncounters {
			fmt.Printf(" - %s\n", trgtName.Pokemon.Name)
		}
	}
	return nil
}

func commandCatch(c *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("missing pokemon name")
	}
	baseUrl := "https://pokeapi.co/api/v2/pokemon/"
	name := args[0]
	targetUrl := baseUrl + name
	req, err := http.NewRequest("GET", targetUrl, nil)
	if err != nil {
		return err
	}
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var result pokeResponse
	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	randomize := rand.New(rand.NewSource(time.Now().UnixNano()))
	roll := randomize.Intn(100)
	chance := 100 - (result.BaseExperience / 3)
	if roll < chance {
		c.Catch[result.Name] = result
		fmt.Printf("%s was caught!\n", result.Name)
	} else {
		fmt.Printf("%s escaped!\n", result.Name)
	}
	return nil
}

func commandHelp(c *config, args []string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	for _, cmdsHelp := range commands {
		fmt.Printf("%s: %s\n", cmdsHelp.name, cmdsHelp.description)
	}
	return nil
}
func main() {
	url := "https://pokeapi.co/api/v2/location-area/"
	cfg := config{
		Cache: pokecache.NewCache(5 * time.Second),
		next:  &url,
		Catch: make(map[string]pokeResponse),
	}
	scanner := bufio.NewScanner(os.Stdin)
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display the current location on the map",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous location on the map",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore the current location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch the pokemon",
			callback:    commandCatch,
		},
	}
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		words := cleanInput(input)
		if len(words) == 0 {
			continue
		}
		commandName := words[0]
		cmds, exist := commands[commandName]
		if exist {
			err := cmds.callback(&cfg, words[1:])
			if err != nil {
				fmt.Print(err)
			}
		} else {
			fmt.Print("Unknown command\n")
		}
	}
}
