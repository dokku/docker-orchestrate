package commands

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/compose-spec/compose-go/v2/dotenv"
	"github.com/dokku/docker-orchestrate/internal"
	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

// RunExecuteCommand runs a one-shot service on demand
type RunExecuteCommand struct {
	command.Meta

	build            bool
	detach           bool
	envFiles         []string
	files            []string
	profiles         []string
	projectDirectory string
	projectName      string
	pull             string
}

func (c *RunExecuteCommand) Name() string {
	return "run execute"
}

func (c *RunExecuteCommand) Synopsis() string {
	return "Run a one-shot service on demand"
}

func (c *RunExecuteCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *RunExecuteCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Run a one-shot service",
			Command:     fmt.Sprintf("%s %s migrate", c.AppName(), c.Name()),
		},
		{
			Description: "Run a service in detached mode",
			Command:     fmt.Sprintf("%s %s --detach export", c.AppName(), c.Name()),
		},
		{
			Description: "Build images before running",
			Command:     fmt.Sprintf("%s %s --build seed", c.AppName(), c.Name()),
		},
		{
			Description: "Run with a specific compose file",
			Command:     fmt.Sprintf("%s %s -f docker-compose.prod.yaml -p myproject migrate", c.AppName(), c.Name()),
		},
	}
}

func (c *RunExecuteCommand) Arguments() []command.Argument {
	return []command.Argument{
		{
			Name:        "service-name",
			Description: "the name of the one-shot service to run",
			Optional:    false,
			Type:        command.ArgumentString,
		},
	}
}

func (c *RunExecuteCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *RunExecuteCommand) FlagSet() *flag.FlagSet {
	f := c.Meta.FlagSet(c.Name(), command.FlagSetClient)
	f.BoolVar(&c.build, "build", false, "build images before running")
	f.BoolVar(&c.detach, "detach", false, "run the service in the background")
	f.StringSliceVar(&c.envFiles, "env-file", []string{}, "one or more paths to environment files")
	f.StringSliceVarP(&c.files, "file", "f", []string{}, "one or more paths to Compose files")
	f.StringSliceVar(&c.profiles, "profile", []string{}, "one or more profiles to enable")
	f.StringVar(&c.projectDirectory, "project-directory", "", "the path to the project directory")
	f.StringVarP(&c.projectName, "project-name", "p", "", "the name of the project")
	f.StringVar(&c.pull, "pull", "", "pull image policy (always, missing, never)")
	return f
}

func (c *RunExecuteCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		complete.Flags{
			"--build":             complete.PredictNothing,
			"--detach":            complete.PredictNothing,
			"--env-file":          complete.PredictFiles("*"),
			"--file":              complete.PredictFiles("*"),
			"--profile":           complete.PredictAnything,
			"--project-directory": complete.PredictDirs("*"),
			"--project-name":      complete.PredictAnything,
			"--pull":              complete.PredictSet("always", "missing", "never"),
		},
	)
}

func (c *RunExecuteCommand) Run(args []string) int {
	return command.Execute(c, args, func(arguments map[string]command.Argument) error {
		return c.run(arguments)
	})
}

func (c *RunExecuteCommand) run(arguments map[string]command.Argument) error {
	validPullPolicies := []string{"always", "missing", "never"}
	if c.pull != "" && !slices.Contains(validPullPolicies, c.pull) {
		return fmt.Errorf("invalid --pull value %q: must be one of: always, missing, never", c.pull)
	}

	if len(c.files) == 0 {
		detectedFile, detectErr := internal.ComposeFile()
		if detectErr != nil {
			return detectErr
		}
		c.files = []string{detectedFile}
	}

	if c.projectDirectory == "" {
		c.projectDirectory = filepath.Dir(c.files[0])
	}

	if c.projectName == "" {
		c.projectName = filepath.Base(filepath.Dir(c.files[0]))
	}

	var envVars map[string]string
	if len(c.envFiles) > 0 {
		var envErr error
		envVars, envErr = dotenv.Read(c.envFiles...)
		if envErr != nil {
			return fmt.Errorf("error reading env files: %v", envErr)
		}
	}

	ctx := context.Background()
	project, err := internal.ComposeProject(ctx, c.projectName, c.files, c.profiles, c.envFiles)
	if err != nil {
		return err
	}

	client, err := internal.NewDockerClient()
	if err != nil {
		return err
	}

	logger, ok := c.Ui.(*command.ZerologUi)
	if !ok {
		return errors.New("UI is not a ZerologUi")
	}

	serviceName := arguments["service-name"].StringValue()
	logger.LogHeader2(fmt.Sprintf("Running one-shot service %s", serviceName))
	err = internal.RunService(ctx, internal.RunServiceInput{
		Build:        c.build,
		Client:       client,
		ComposeFiles: c.files,
		Detach:       c.detach,
		EnvFiles:     c.envFiles,
		EnvVars:      envVars,
		Logger:       logger,
		Project:      project,
		ProjectName:  c.projectName,
		PullPolicy:   c.pull,
		ServiceName:  serviceName,
	})
	if err != nil {
		return err
	}

	if c.detach {
		logger.Info(fmt.Sprintf("Service %s started in background", serviceName))
	}

	return nil
}
