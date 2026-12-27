package update

import (
	"errors"
	"fmt"
	"strings"

	"ark-cli/internal/compose"
	"ark-cli/internal/core"

	"pkg/ark/runtime"
	"pkg/ark/update"
)

type UpdateCommandRequest struct {
	Target          string
	ComposeFileFlag string
	CheckOnly       bool
	Restart         bool
	Rollout         bool
}

func RunUpdate(d *core.AppDeps, args []string) error {
	fs := core.NewCommandFlagSet(
		"update",
		[]string{"update instance [--instance <instance>] [options]"},
		"Build the image for ARK's current Steam build and, with --rollout, switch instances to it.",
	)
	instanceFlag := fs.String("instance", "all", "Target instance name or 'all'.")
	composeFileFlag := fs.String("compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
	checkOnly := fs.Bool("check", false, "Check for updates and print a table without changing images or restarting.")
	restart := fs.Bool("restart", false, "Switch updated instances to the new image one at a time, rolling back on failure.")
	rollout := fs.Bool("rollout", false, "Alias for --restart.")

	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return err
	}

	req, err := buildUpdateCommandRequest(
		*instanceFlag,
		*composeFileFlag,
		*checkOnly,
		*restart,
		*rollout,
	)
	if err != nil {
		return err
	}
	return runUpdateCommand(req)
}

func buildUpdateCommandRequest(
	target,
	composeFileFlag string,
	checkOnly,
	restart,
	rollout bool,
) (UpdateCommandRequest, error) {
	if target != "all" {
		if err := runtime.ValidateComposeName(target, "instance"); err != nil {
			return UpdateCommandRequest{}, err
		}
	}
	return UpdateCommandRequest{
		Target:          target,
		ComposeFileFlag: composeFileFlag,
		CheckOnly:       checkOnly,
		Restart:         restart,
		Rollout:         rollout,
	}, nil
}

func runUpdateCommand(req UpdateCommandRequest) error {
	composeFile := compose.ResolveComposeFile(req.ComposeFileFlag)
	if err := compose.RequireComposeFile(composeFile); err != nil {
		return err
	}
	rows, recipe, err := planImageUpdates(composeFile, req.Target)
	if err != nil {
		return err
	}
	if req.CheckOnly {
		printImageUpdateTable(rows)
		return nil
	}
	cleanup, runErr := applyImageUpdates(composeFile, rows, req.Restart || req.Rollout)
	if cleanup {
		compose.RemoveOldImages(core.CurrentAppDeps(), composeFile, &recipe)
	}
	if err := blockedUpdateError(rows); err != nil {
		return errors.Join(runErr, err)
	}
	return runErr
}

func blockedUpdateError(rows []update.PlanRow) error {
	var blocked []string
	for _, row := range rows {
		if row.Action == update.ActionBlocked {
			blocked = append(blocked, row.Instance)
		}
	}
	if len(blocked) == 0 {
		return nil
	}
	return fmt.Errorf("Error: update blocked for %s: %w. Run 'ark-cli update cli'.", strings.Join(blocked, ", "), update.ErrCLITooOld)
}
