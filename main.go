package main

import (
	"context"
	"os"

	"github.com/dokku/docker-orchestrate/commands"

	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/mitchellh/cli"
)

// The name of the cli tool
var AppName = "docker-orchestrate"

// Holds the version
var Version string

func main() {
	os.Exit(Run(os.Args[1:]))
}

// Executes the specified subcommand
func Run(args []string) int {
	// the docker cli invokes plugins as `docker-orchestrate orchestrate <args>`
	if len(args) > 1 && args[0] == "orchestrate" {
		args = args[1:]
	}

	return command.Main(context.Background(), AppName, Version, args, Commands,
		command.WithUi(func(u cli.Ui) cli.Ui {
			return command.HumanZerologUiWithFields(u, make(map[string]interface{}, 0))
		}),
		// the cron commands wait for running tasks to finish on shutdown
		command.WithGracePeriod(0),
	)
}

// Returns a list of implemented commands
func Commands(ctx context.Context, meta command.Meta) map[string]cli.CommandFactory {
	return map[string]cli.CommandFactory{
		"cron": func() (cli.Command, error) {
			return &commands.CronCommand{Meta: meta}, nil
		},
		"cron install": func() (cli.Command, error) {
			return &commands.CronInstallCommand{Meta: meta}, nil
		},
		"cron notify": func() (cli.Command, error) {
			return &commands.CronNotifyCommand{Meta: meta}, nil
		},
		"cron run": func() (cli.Command, error) {
			return &commands.CronRunCommand{Meta: meta}, nil
		},
		"cron uninstall": func() (cli.Command, error) {
			return &commands.CronUninstallCommand{Meta: meta}, nil
		},
		"deploy": func() (cli.Command, error) {
			return &commands.DeployCommand{Meta: meta}, nil
		},
		"image prune": func() (cli.Command, error) {
			return &commands.ImagePruneCommand{Meta: meta}, nil
		},
		"run execute": func() (cli.Command, error) {
			return &commands.RunExecuteCommand{Meta: meta}, nil
		},
		"run list": func() (cli.Command, error) {
			return &commands.RunListCommand{Meta: meta}, nil
		},
		"run list-executions": func() (cli.Command, error) {
			return &commands.RunListExecutionsCommand{Meta: meta}, nil
		},
		"docker-cli-plugin-metadata": func() (cli.Command, error) {
			return &commands.DockerCliPluginMetadataCommand{Meta: meta, Version: Version}, nil
		},
		"version": func() (cli.Command, error) {
			return &command.VersionCommand{Meta: meta}, nil
		},
	}
}
