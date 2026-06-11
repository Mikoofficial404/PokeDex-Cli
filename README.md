# Pokedex CLI

Pokedex CLI is a Go-based command-line application for exploring Pokemon locations, viewing Pokemon encounters in specific areas, and attempting to catch Pokemon using data from [PokeAPI](https://pokeapi.co/).

## Features

- List Pokemon location areas page by page.
- Move forward and backward through location area pages.
- View Pokemon encounters in a specific location area.
- Attempt to catch Pokemon with a randomized catch chance.
- Use a simple cache for location area responses.

## Requirements

- Go version matching `go.mod`, or a compatible version.
- Internet connection, because the app fetches data from PokeAPI.

## Installation

Clone this repository:

```bash
git clone https://github.com/mikoxyz/pokedexcli.git
cd pokedexcli
```

## Running The App

Run the app directly with Go:

```bash
go run .
```

After the app starts, you will see this prompt:

```text
Pokedex >
```

Type an available command, then press Enter.

## Build Binary

To create a local binary:

```bash
go build -o pokedexcli .
```

Run the binary:

```bash
./pokedexcli
```

## Command

| Command | Description | Example |
| --- | --- | --- |
| `help` | Displays the available commands. | `help` |
| `map` | Displays location areas on the current page, then moves to the next page. | `map` |
| `mapb` | Displays location areas from the previous page. | `mapb` |
| `explore <location-area>` | Displays Pokemon encounters in a specific location area. | `explore canalave-city-area` |
| `catch <pokemon>` | Attempts to catch a specific Pokemon. | `catch pikachu` |
| `exit` | Exits the application. | `exit` |

## Usage Example

```text
Pokedex > help
Welcome to the Pokedex!
Usage:

help: Displays a help message
map: Display the current location on the map
mapb: Display the previous location on the map
explore: Explore the current location
catch: Catch the pokemon
exit: Exit the Pokedex

Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...

Pokedex > explore canalave-city-area
Exploring canalave-city-area...
Found Pokemon:
 - tentacool
 - tentacruel
 - staryu
...

Pokedex > catch pikachu
Throwing a Pokeball at pikachu...
pikachu was caught!

Pokedex > exit
Closing the Pokedex... Goodbye!
```

## Testing

Run all tests:

```bash
go test ./...
```

The available tests cover REPL input parsing and the internal cache.

## Project Structure

```text
.
|-- main.go                         # Application entry point and CLI command implementation
|-- repl.go                         # Helper for cleaning user input
|-- repl_test.go                    # Tests for REPL input parsing
|-- internal/pokecache/cache.go     # Simple cache implementation
`-- internal/pokecache/cache_test.go # Tests for the cache
```

## Notes

- Commands and inputs are normalized to lowercase.
- Use a location area name from the `map` command to make `explore` work correctly.
- The chance of catching a Pokemon is affected by its `base_experience` value.
