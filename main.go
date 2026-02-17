package main

import (
	"errors"
	"fmt"
	"gator/internal/config"
	"github.com/joho/godotenv"
	"log"
	"os"
)

type state struct {
	config *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	command map[string]func(s *state, cmd command) error
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("args is empty")
	}

	s.config.CurrentUserName = cmd.args[0]

	err := s.config.SetUser(s.config.CurrentUserName)

	if err != nil {
		return err
	}

	fmt.Println("User was set successfully!")

	return nil
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.command[cmd.name]

	if !ok {
		return errors.New("command not found")
	}

	err := f(s, cmd)

	if err != nil {
		return err
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	if c.command == nil {
		c.command = make(map[string]func(s *state, cmd command) error)
	}

	c.command[name] = f

	return
}

func main() {
	loadEnvErr := godotenv.Load()

	if loadEnvErr != nil {

		log.Fatal(loadEnvErr)
	}

	dbURL := os.Getenv("DB_URL")

	if dbURL == "" {
		log.Fatal("DB_URL environment variable is not set")
	}

	newConfig, err := config.Read()

	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	Commands := commands{}

	Commands.register("login", handlerLogin)

	if len(os.Args) < 2 {
		fmt.Println("Usage: gator run <command>")
		os.Exit(1)
	}

	arguments := os.Args

	cmdName := arguments[1]
	cmdArgs := arguments[2:]

	com := command{
		name: cmdName,
		args: cmdArgs,
	}

	st := &state{config: &newConfig}

	err = Commands.run(st, com)

	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

}
