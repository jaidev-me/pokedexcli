package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jaidev-me/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(args ...string) error
}

type urlConfig struct {
	next string
	prev string
}

type LocationResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type ExploreAreaResponse struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int           `json:"chance"`
				ConditionValues []interface{} `json:"condition_values"`
				MaxLevel        int           `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	name            string
	height          int
	weight          int
	base_experience int
}

var commands map[string]cliCommand

func clearInput(text string) []string {
	lowerCase := strings.ToLower(text)
	clean := strings.TrimSpace(lowerCase)
	slice := strings.Split(clean, " ")

	// Filter out empty strings
	var result []string
	for _, word := range slice {
		if word != "" {
			result = append(result, word)
		}
	}

	return result
}

func commandExit(args ...string) error {
	println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	for _, command := range commands {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}

	return nil
}

func commandMap(config *urlConfig, cache *pokecache.Cache) error {
	url := config.next

	if url == "" {
		fmt.Println("No next page!")
		return nil
	}

	jsonData := LocationResponse{}

	if cacheData, ok := cache.Get(url); ok {

		// println("Using Cache")

		if err := json.Unmarshal(cacheData, &jsonData); err != nil {
			fmt.Println("Error Decoding Cache")
			fmt.Println(string(cacheData))
			return err
		}

	} else {
		res, err := http.Get(url)

		if err != nil || res.StatusCode > 299 {
			fmt.Println("Fetch failed")
			return err
		}

		buffer := bytes.Buffer{}

		defer func() {
			cache.Add(url, buffer.Bytes())
			res.Body.Close()
		}()

		tee := io.TeeReader(res.Body, &buffer)
		decoder := json.NewDecoder(tee)

		if err := decoder.Decode(&jsonData); err != nil {
			fmt.Println("Error Decoding")
			return err
		}
	}

	for _, location := range jsonData.Results {
		println(location.Name)
	}

	config.next = jsonData.Next
	config.prev = jsonData.Previous

	return nil

}

func commandMapB(config *urlConfig, cache *pokecache.Cache) error {
	url := config.prev

	if url == "" {
		fmt.Println("No Previous page!")
		return nil
	}

	jsonData := LocationResponse{}

	if cacheData, ok := cache.Get(url); ok {

		// println("Using Cache")

		if err := json.Unmarshal(cacheData, &jsonData); err != nil {
			fmt.Println("Error Decoding Cache")
			fmt.Println(string(cacheData))
			return err
		}

	} else {
		res, err := http.Get(url)

		if err != nil || res.StatusCode > 299 {
			fmt.Println("Fetch failed")
			return err
		}

		buffer := bytes.Buffer{}

		defer func() {
			cache.Add(url, buffer.Bytes())
			res.Body.Close()
		}()

		tee := io.TeeReader(res.Body, &buffer)
		decoder := json.NewDecoder(tee)

		if err := decoder.Decode(&jsonData); err != nil {
			fmt.Println("Error Decoding")
			return err
		}
	}

	for _, location := range jsonData.Results {
		println(location.Name)
	}

	config.next = jsonData.Next
	config.prev = jsonData.Previous

	return nil

}

func commandExploreArea(area string, cache *pokecache.Cache) error {
	url := "https://pokeapi.co/api/v2/location-area/" + area

	if url == "" {
		fmt.Println("No Previous page!")
		return nil
	}

	jsonData := ExploreAreaResponse{}

	if cacheData, ok := cache.Get(url); ok {

		if err := json.Unmarshal(cacheData, &jsonData); err != nil {
			fmt.Println("Error Decoding Cache")
			fmt.Println(string(cacheData))
			return err
		}

	} else {
		res, err := http.Get(url)

		if res.StatusCode == 404 {
			fmt.Println("Location Not Found!")
			return nil
		}

		if err != nil || res.StatusCode > 299 {
			fmt.Println("Fetch failed")
			return err
		}

		buffer := bytes.Buffer{}

		defer func() {
			cache.Add(url, buffer.Bytes())
			res.Body.Close()
		}()

		tee := io.TeeReader(res.Body, &buffer)
		decoder := json.NewDecoder(tee)

		if err := decoder.Decode(&jsonData); err != nil {
			fmt.Println("Error Decoding")
			return err
		}
	}

	for _, en := range jsonData.PokemonEncounters {
		println(en.Pokemon.Name)
	}

	return nil

}

func commandCatchPokemon(name string, caughtPokemon *map[string]Pokemon, cache *pokecache.Cache) error {
	url := "https://pokeapi.co/api/v2/pokemon/" + name

	fmt.Println(name)

	if url == "" {
		fmt.Println("No Previous page!")
		return nil
	}

	jsonData := map[string]any{}

	if cacheData, ok := cache.Get(url); ok {

		if err := json.Unmarshal(cacheData, &jsonData); err != nil {
			fmt.Println("Error Decoding Cache")
			fmt.Println(string(cacheData))
			return err
		}

	} else {
		res, err := http.Get(url)

		if res.StatusCode == 404 {
			fmt.Println("Pokemon Not Found!")
			return nil
		}

		if err != nil || res.StatusCode > 299 {
			fmt.Println("Fetch failed")
			return err
		}

		buffer := bytes.Buffer{}

		defer func() {
			cache.Add(url, buffer.Bytes())
			res.Body.Close()
		}()

		tee := io.TeeReader(res.Body, &buffer)
		decoder := json.NewDecoder(tee)

		if err := decoder.Decode(&jsonData); err != nil {
			fmt.Println("Error Decoding")
			return err
		}
	}

	baseExperience, ok := jsonData["base_experience"].(float64)

	if !ok {
		return errors.New("Error Parsing, base_experience not found!")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	rand := rand.IntN(int(baseExperience))

	if float64(rand) < 0.75*baseExperience {
		fmt.Printf("%s escaped!\n", name)

		return nil
	}

	fmt.Printf("%s was caught!\n", name)

	if _, ok := (*caughtPokemon)[name]; !ok {
		(*caughtPokemon)[name] = Pokemon{
			name:            name,
			height:          int(jsonData["height"].(float64)),
			weight:          int(jsonData["weight"].(float64)),
			base_experience: int(baseExperience),
		}
	}

	return nil

}

func commandInspectPokemon(name string, caughtPokemon *map[string]Pokemon) error {
	pokemon, ok := (*caughtPokemon)[name]
	if !ok {
		println("you have not caught that pokemon")
		return nil
	}

	fmt.Println("Name: ", pokemon.name)
	fmt.Println("Height: ", pokemon.height)
	fmt.Println("Weight: ", pokemon.weight)
	fmt.Println("Base Experience: ", pokemon.base_experience)

	return nil
}

func commandPokedex(caughtPokemon *map[string]Pokemon) error {
	if len(*caughtPokemon) == 0 {
		fmt.Println("You have no Pokemons, noob :)")
		return nil
	}
	for key := range *caughtPokemon {
		fmt.Println("- ", key)
	}
	return nil
}

func main() {

	cache := pokecache.NewCache(time.Minute)

	var config = urlConfig{
		next: "https://pokeapi.co/api/v2/location-area",
		prev: "",
	}

	caughtPokemon := map[string]Pokemon{}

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
			description: "Displays the names of 20 location areas in the Pokemon world",
			callback: func(args ...string) error {
				return commandMap(&config, cache)
			},
		},
		"mapb": {
			name:        "mapb",
			description: `Displays the previous page of command "map"`,
			callback: func(args ...string) error {
				return commandMapB(&config, cache)
			},
		},
		"explore": {
			name:        "explore <area-name>",
			description: `Displays the details of an area`,
			callback: func(args ...string) error {
				if len(args) < 1 {
					println("Invalid Command!")
					return nil
				}
				return commandExploreArea(args[0], cache)
			},
		},
		"catch": {
			name:        "catch <pokemon>",
			description: `Catch a pokemon`,
			callback: func(args ...string) error {
				if len(args) < 1 {
					println("Invalid Command!")
					return nil
				}
				return commandCatchPokemon(args[0], &caughtPokemon, cache)
			},
		},
		"inspect": {
			name:        "inspect <pokemon>",
			description: `Inspect a pokemon`,
			callback: func(args ...string) error {
				if len(args) < 1 {
					println("Invalid Command!")
					return nil
				}
				return commandInspectPokemon(args[0], &caughtPokemon)
			},
		},
		"pokedex": {
			name:        "pokedex",
			description: `See all your Pokemons`,
			callback: func(args ...string) error {
				return commandPokedex(&caughtPokemon)
			},
		},
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("Pokedex > ")
		scanner.Scan()
		req := scanner.Text()

		fullCommand := strings.Split(strings.TrimSpace(req), " ")
		args := []string{}

		if len(fullCommand) > 1 {
			args = fullCommand[1:]
		}

		command, ok := commands[fullCommand[0]]

		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(args...)

		if err != nil {
			fmt.Println(err)
		}

	}
}
