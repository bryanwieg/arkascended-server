package update

import (
	"ark-cli/internal/compose"
	"ark-cli/internal/core"
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/compose-spec/compose-go/v2/types"

	"pkg/ark"
	"pkg/ark/backup"
	"pkg/ark/composeutil"
	"pkg/ark/runtime"
	"pkg/ark/update"
)

func resolveUpdateTargetServices(project *ark.ComposeProject, target string) ([]string, error) {
	if len(project.ServiceNames()) == 0 {
		return nil, errors.New("Error: services section not found in compose file.")
	}
	if target == "all" {
		return project.ServiceNames(), nil
	}
	if _, ok := project.Project.Services[target]; !ok {
		return nil, fmt.Errorf("Error: service not found in compose file: %s", target)
	}
	if err := project.EnsureService(target); err != nil {
		return nil, err
	}
	return []string{target}, nil
}

// plannedUpdate switches an instance from one image to another.
type plannedUpdate struct {
	*update.PlanRow
	built update.BuildResult
}

// summary is "<instance>: <current version> -> <new version> (build <id>)".
func (u plannedUpdate) summary() string {
	from := u.CurrentVersion
	if from == "" {
		from = u.CurrentImage
	}
	return fmt.Sprintf("%s: %s -> %s (build %s)", u.Instance, from, runtime.FallbackDash(u.TargetVersion), u.built.BuildID)
}

func planImageUpdates(composeFile, target string) ([]update.PlanRow, update.ResolvedRecipe, error) {
	d := core.CurrentAppDeps()
	project, err := d.ComposeService.LoadProject(d.Context(), composeFile)
	if err != nil {
		return nil, update.ResolvedRecipe{}, err
	}
	services, err := resolveUpdateTargetServices(project, target)
	if err != nil {
		return nil, update.ResolvedRecipe{}, err
	}
	stateDir := update.StateDir(composeFile)
	recipe, err := d.UpdateService.ResolveRecipe(d.Context(), stateDir)
	if err != nil {
		return nil, update.ResolvedRecipe{}, err
	}

	rows := make([]update.PlanRow, 0, len(services))
	localChecks := map[string]update.LocalCheckResult{}
	for _, serviceName := range services {
		row, err := planImageUpdateForService(stateDir, recipe, serviceName, project.Project.Services[serviceName], localChecks)
		if err != nil {
			return nil, update.ResolvedRecipe{}, err
		}
		rows = append(rows, row)
	}
	return rows, recipe, nil
}

func pendingImageUpdates(rows []update.PlanRow) []plannedUpdate {
	var pending []plannedUpdate
	for i := range rows {
		if rows[i].Action == update.ActionUpdate {
			pending = append(pending, plannedUpdate{PlanRow: &rows[i]})
		}
	}
	sort.SliceStable(pending, func(i, j int) bool { return pending[i].Recipe.Version < pending[j].Recipe.Version })
	return pending
}

// applyImageUpdates reports whether the caller should clean up images, including
// after a failure once a batch has been built.
// Roll out each batch before building the next because starts remove unused images.
func applyImageUpdates(composeFile string, rows []update.PlanRow, rollout bool) (bool, error) {
	pending := pendingImageUpdates(rows)
	stateDir := update.StateDir(composeFile)
	processed := 0
	for len(pending) > 0 {
		count, err := buildRecipeBatch(stateDir, pending)
		if err != nil {
			if !rollout || processed == 0 {
				err = fmt.Errorf("%w; no instances were changed", err)
			}
			return processed > 0, err
		}
		if processed == 0 {
			printImageUpdateTable(rows)
		}
		printBuiltUpdates(pending[:count], rollout)
		if rollout {
			if err := rolloutUpdatedInstances(composeFile, pending, count); err != nil {
				return true, err
			}
		}
		processed += count
		pending = pending[count:]
	}
	if processed == 0 {
		printImageUpdateTable(rows)
		if rollout {
			core.Infof("No instances require restart.\n")
		}
	} else if rollout {
		core.Infof("Rolling update complete for %d instance(s).\n", processed)
	}
	return true, nil
}

func buildRecipeBatch(stateDir string, pending []plannedUpdate) (int, error) {
	count := 1
	for count < len(pending) && pending[count].Recipe.Version == pending[0].Recipe.Version {
		count++
	}
	batch := pending[:count]
	core.Infof("Steam has ARK build %s; %s need(s) a new image.\n",
		batch[0].TargetBuildID, updateInstanceNames(batch))
	d := core.CurrentAppDeps()
	built, err := d.UpdateService.BuildLocalImage(d.Context(), stateDir, batch[0].Recipe)
	if err != nil {
		for _, u := range batch {
			recordBuildFailure(stateDir, u, err)
		}
		return 0, err
	}
	if built.Built {
		core.Infof("Built %s (ARK %s).\n", built.Image, built.Version)
	} else {
		core.Infof("Image %s (ARK %s) already exists; using it.\n", built.Image, built.Version)
	}
	// The ARK version is only known from the built image's labels.
	for i := range batch {
		batch[i].TargetVersion = built.Version
		batch[i].built = built
	}
	return count, nil
}

func printBuiltUpdates(batch []plannedUpdate, rollout bool) {
	for _, u := range batch {
		core.Infof("%s\n", u.summary())
	}
	if !rollout {
		for _, u := range batch {
			core.Infof("Built %s. Switch with: ark-cli update instance --instance %s --rollout\n", u.built.Image, u.Instance)
		}
	}
}

func updateInstanceNames(updates []plannedUpdate) string {
	names := make([]string, len(updates))
	for i, u := range updates {
		names[i] = u.Instance
	}
	return strings.Join(names, ", ")
}

// recordBuildFailure records a failed image build as the instance's last attempt;
// a state error only warns, the build error is what the command reports.
func recordBuildFailure(stateDir string, u plannedUpdate, buildErr error) {
	attempt := update.UpdateAttempt{
		Time: time.Now().UTC(), From: u.CurrentImage, Result: update.ResultBuildFailed, Message: buildErr.Error(),
	}
	st, err := update.LoadState(stateDir, u.Instance)
	if err == nil {
		st.LastAttempt = &attempt
		err = update.SaveState(stateDir, u.Instance, st)
	}
	if err != nil {
		core.Warnf("Warning: could not record the failed build for %s: %v\n", u.Instance, err)
	}
	alertFailure(u.Instance, attempt)
}

// alertFailure posts a failed update to ARK_UPDATE_WEBHOOK_URL when it is set.
// A webhook problem only warns: it never changes the command's result.
func alertFailure(instance string, attempt update.UpdateAttempt) {
	url, err := update.WebhookURL()
	if err != nil {
		core.Warnf("Warning: %v\n", err)
		return
	}
	if url == "" {
		return
	}
	host, _ := os.Hostname()
	msg := update.FormatAttemptMessage(host, instance, attempt)
	if err := update.NotifyUpdate(core.CurrentAppDeps().Context(), url, msg); err != nil {
		core.Warnf("Warning: update alert webhook failed: %v\n", err)
	}
}

func planImageUpdateForService(
	stateDir string,
	recipe update.ResolvedRecipe,
	serviceName string,
	service types.ServiceConfig,
	localChecks map[string]update.LocalCheckResult,
) (update.PlanRow, error) {
	image := strings.TrimSpace(service.Image)
	if image == "" {
		return update.PlanRow{
			Instance:     serviceName,
			CurrentImage: "-",
			Action:       update.ActionWarn,
			Message:      "service has no image configured",
		}, nil
	}
	if repo, _, _ := strings.Cut(image, ":"); repo != update.DefaultLocalImageName {
		return update.PlanRow{
			Instance:     serviceName,
			CurrentImage: image,
			Action:       update.ActionWarn,
			Message:      "only locally built ark-server images are supported",
		}, nil
	}
	check, ok := localChecks[image]
	if !ok {
		d := core.CurrentAppDeps()
		resolved, err := d.UpdateService.CheckLocalUpdate(d.Context(), stateDir, image, recipe)
		if err != nil {
			return update.PlanRow{}, err
		}
		check = resolved
		localChecks[image] = check
	}
	return update.PlanLocalUpdate(serviceName, image, check), nil
}

func printImageUpdateTable(rows []update.PlanRow) {
	core.Infof("instance | current | target | action | note\n")
	core.Infof("---------|---------|--------|--------|-----\n")
	for _, row := range rows {
		current := runtime.FallbackDash(row.CurrentVersion)
		if current == "-" {
			current = runtime.FallbackDash(row.CurrentImage)
		}
		target := runtime.FallbackDash(row.TargetVersion)
		if target == "-" && row.TargetBuildID != "" {
			target = "build " + row.TargetBuildID
		}
		core.Infof("%s | %s | %s | %s | %s\n", row.Instance, current, target, row.Action, runtime.FallbackDash(row.Message))
	}
}

func rolloutUpdatedInstances(composeFile string, pending []plannedUpdate, count int) error {
	steps := loggedSteps(newRolloutSteps(core.CurrentAppDeps(), composeFile))
	for i, u := range pending[:count] {
		core.Infof("Updating %s\n", u.summary())
		attempt, err := rolloutInstance(composeFile, u, steps)
		if attempt.Result == update.ResultRolledBack || attempt.Result == update.ResultRollbackFailed {
			alertFailure(u.Instance, attempt)
		}
		if errors.Is(err, update.ErrRolledBack) {
			core.Warnf("Update of %s to %s failed; rolled back to %s: %s\n", u.Instance, u.built.Image, u.CurrentImage, attempt.Message)
			if rest := pending[i+1:]; len(rest) > 0 {
				core.Warnf("Skipped remaining instances: %s\n", updateInstanceNames(rest))
			}
			return fmt.Errorf("Error: update of %s rolled back", u.Instance)
		}
		if err != nil {
			return err
		}
		core.Infof("%s: updated to %s (%s).\n", u.Instance, runtime.FallbackDash(u.TargetVersion), u.built.Image)
	}
	return nil
}

func rolloutInstance(composeFile string, u plannedUpdate, steps update.RolloutSteps) (update.UpdateAttempt, error) {
	d := core.CurrentAppDeps()
	var attempt update.UpdateAttempt
	// The rollout's backup and restore also run inside this lock.
	err := compose.WithInstanceLocks(d, composeFile, []string{u.Instance}, func() error {
		if err := compose.SetStopReason(d, composeFile, u.Instance, "updating to "+runtime.FallbackDash(u.TargetVersion)); err != nil {
			core.Warnf("Warning: %s: could not pass the update reason to its player warnings: %v\n", u.Instance, err)
		}
		var rolloutErr error
		attempt, rolloutErr = update.Rollout(d.Context(), update.RolloutRequest{
			StateDir: update.StateDir(composeFile), Instance: u.Instance, From: u.CurrentImage, To: u.built.Image,
		}, steps)
		return rolloutErr
	})
	return attempt, err
}

// loggedSteps prints each rollout step in plain language, including the steps of a rollback.
func loggedSteps(s update.RolloutSteps) update.RolloutSteps {
	stop, backup, setImage, start, restore := s.Stop, s.Backup, s.SetImage, s.StartAndWait, s.Restore
	s.Stop = func(ctx context.Context, instance string) error {
		core.Infof("%s: stopping (the stop saves the world)\n", instance)
		return stop(ctx, instance)
	}
	s.Backup = func(ctx context.Context, instance string) (string, error) {
		core.Infof("%s: creating the pre-update backup\n", instance)
		archive, err := backup(ctx, instance)
		if err == nil {
			core.Infof("%s: backup saved to %s\n", instance, archive)
		}
		return archive, err
	}
	s.SetImage = func(ctx context.Context, instance, image string) error {
		core.Infof("%s: switching compose to %s\n", instance, image)
		return setImage(ctx, instance, image)
	}
	s.StartAndWait = func(ctx context.Context, instance string) error {
		core.Infof("%s: starting and waiting until ready\n", instance)
		err := start(ctx, instance)
		if err != nil {
			core.Warnf("Warning: %s did not become ready: %v\n", instance, err)
		} else {
			core.Infof("%s: ready\n", instance)
		}
		return err
	}
	s.Restore = func(ctx context.Context, instance, archive string) error {
		core.Infof("%s: rolling back: restoring %s\n", instance, archive)
		return restore(ctx, instance, archive)
	}
	return s
}

// newRolloutSteps returns the real rollout operations; tests replace it.
var newRolloutSteps = func(d *core.AppDeps, composeFile string) update.RolloutSteps {
	backupRoot := core.BackupRootDirForComposeFile(composeFile)
	return update.RolloutSteps{
		Stop: func(_ context.Context, instance string) error {
			return compose.DoRestartStopInstance(d, runtime.StopCommandRequest{Instance: instance, ComposeFileFlag: composeFile, Timeout: -1})
		},
		Backup: func(ctx context.Context, instance string) (string, error) {
			// Same defaults as `create backup`.
			result, err := d.BackupService.CreateForTarget(ctx, backup.CreateRequest{
				ComposeFile:       composeFile,
				Service:           instance,
				BackupRoot:        backupRoot,
				NameOverride:      "pre-update",
				Format:            "tar.gz",
				Timestamp:         time.Now().UTC().Format("20060102-150405"),
				PID:               os.Getpid(),
				BackupWaitTimeout: 10 * time.Minute,
				Retention:         backup.NewRetentionPolicy(20, 7, 5),
				LockHeld:          true, // rolloutInstance holds the instance lock
			}, instance)
			if err != nil {
				return "", err
			}
			return result.ArchivePath, nil
		},
		SetImage: func(ctx context.Context, instance, image string) error {
			project, err := d.ComposeService.LoadProject(ctx, composeFile)
			if err != nil {
				return err
			}
			if err := composeutil.MutateService(project.Project, instance, func(s *types.ServiceConfig) { s.Image = image }); err != nil {
				return err
			}
			return d.ComposeService.SaveProject(ctx, composeFile, project)
		},
		StartAndWait: func(_ context.Context, instance string) error {
			return compose.DoRestartStartInstance(d, runtime.StartCommandRequest{
				Instance:        instance,
				ComposeFileFlag: composeFile,
				WaitTimeout:     compose.DefaultStartReadyWaitTimeout,
			})
		},
		Restore: func(ctx context.Context, instance, archive string) error {
			_, err := d.BackupService.Restore(ctx, backup.RestoreRequest{
				ComposeFile: composeFile, Service: instance, ArchivePath: archive, BackupRoot: backupRoot,
				LockHeld: true, // rolloutInstance holds the instance lock
			})
			return err
		},
		Now: func() time.Time { return time.Now().UTC() },
	}
}

func uniqueSortedStrings(items []string) []string {
	set := map[string]struct{}{}
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		set[item] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for item := range set {
		out = append(out, item)
	}
	sort.Strings(out)
	return out
}
