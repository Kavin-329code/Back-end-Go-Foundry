package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	// Fetch the Pokemon's details (including BaseExperience) from PokeAPI or cache.
	pokemon, err := cfg.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}

	// Roll a random number between 0 and pokemon.BaseExperience - 1.
	// Higher BaseExperience means a bigger range of numbers, making it harder to roll <= 40.
	res := rand.Intn(pokemon.BaseExperience)

	// Print the throw message BEFORE deciding whether the catch succeeded.
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	if res > 40 {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("%s was caught!\n", pokemon.Name)
	// Add the caught Pokemon to the user's Pokedex map on cfg.
	cfg.caughtPokemon[pokemon.Name] = pokemon
	return nil
}
