package commands

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/dokku/docker-orchestrate/internal"
	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

// ImagePruneCommand removes images left over from previous builds of a project
type ImagePruneCommand struct {
	command.Meta

	dryRun           bool
	envFiles         []string
	files            []string
	profiles         []string
	projectDirectory string
	projectName      string
}

func (c *ImagePruneCommand) Name() string {
	return "image prune"
}

func (c *ImagePruneCommand) Synopsis() string {
	return "Remove images left over from previous builds of a project"
}

func (c *ImagePruneCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *ImagePruneCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Prune leftover images for the project",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
		{
			Description: "Preview which images would be pruned",
			Command:     fmt.Sprintf("%s %s --dry-run", c.AppName(), c.Name()),
		},
		{
			Description: "Prune leftover images for a project",
			Command:     fmt.Sprintf("%s %s -p myproject", c.AppName(), c.Name()),
		},
	}
}

func (c *ImagePruneCommand) Arguments() []command.Argument {
	return []command.Argument{}
}

func (c *ImagePruneCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *ImagePruneCommand) FlagSet() *flag.FlagSet {
	f := c.Meta.FlagSet(c.Name(), command.FlagSetClient)
	f.BoolVar(&c.dryRun, "dry-run", false, "report which images would be removed without removing them")
	f.StringSliceVar(&c.envFiles, "env-file", []string{}, "one or more paths to environment files")
	f.StringSliceVarP(&c.files, "file", "f", []string{}, "one or more paths to Compose files")
	f.StringSliceVar(&c.profiles, "profile", []string{}, "one or more profiles to enable")
	f.StringVar(&c.projectDirectory, "project-directory", "", "the path to the project directory")
	f.StringVarP(&c.projectName, "project-name", "p", "", "the name of the project")
	return f
}

func (c *ImagePruneCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		complete.Flags{
			"--dry-run":           complete.PredictNothing,
			"--env-file":          complete.PredictFiles("*"),
			"--file":              complete.PredictFiles("*"),
			"--profile":           complete.PredictAnything,
			"--project-directory": complete.PredictDirs("*"),
			"--project-name":      complete.PredictAnything,
		},
	)
}

func (c *ImagePruneCommand) Run(args []string) int {
	return command.Execute(c, args, func(arguments map[string]command.Argument) error {
		return c.run(arguments)
	})
}

func (c *ImagePruneCommand) run(_ map[string]command.Argument) error {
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

	ctx := context.Background()
	project, err := internal.ComposeProject(ctx, c.projectName, c.files, c.profiles, c.envFiles)
	if err != nil {
		return err
	}

	client, err := internal.NewDockerClient()
	if err != nil {
		return err
	}
	defer client.Close()

	logger, ok := c.Ui.(*command.ZerologUi)
	if !ok {
		return errors.New("UI is not a ZerologUi")
	}

	pruned, err := internal.PruneImages(ctx, internal.PruneImagesInput{
		Client:      client,
		DryRun:      c.dryRun,
		Logger:      logger,
		Project:     project,
		ProjectName: c.projectName,
	})
	if err != nil {
		return err
	}

	if len(pruned) == 0 {
		logger.Info("No leftover images found")
		return nil
	}

	if c.dryRun {
		logger.Info(fmt.Sprintf("%d image(s) would be pruned", len(pruned)))
	} else {
		logger.Info(fmt.Sprintf("Pruned %d image(s)", len(pruned)))
	}

	return nil
}
