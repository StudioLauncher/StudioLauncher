package vcredist

import (
	"context"
	"errors"
	"os"

	"github.com/StudioLauncher/StudioLauncher/internal/download"
	"github.com/StudioLauncher/StudioLauncher/internal/elevate"
)

// Install downloads the installer to dest, checks that Microsoft signed it
// and runs it with administrator rights; Windows asks for confirmation
// unless the launcher has them already. installing is called when the
// installer starts. The result is the exit code of the installer (see
// Succeeded, RestartRequired and Cancelled); dest is removed afterwards.
// An error means that the installer did not run to its end, for example
// because the request for administrator rights was declined
// (elevate.ErrCancelled).
func Install(ctx context.Context, dest string, progress download.Progress, installing func()) (int, error) {
	err := Download(ctx, dest, progress)
	release := func() {}
	if err == nil {
		release, err = Lock(dest)
	}
	if err == nil {
		err = Verify(dest)
	}
	code := 0
	if err == nil {
		if installing != nil {
			installing()
		}
		var proc elevate.Process
		if proc, err = elevate.RunAs(dest, InstallArgs, ""); err == nil {
			err = proc.Wait()
			var exit *elevate.ExitError
			if errors.As(err, &exit) {
				code, err = exit.Code, nil
			}
		}
	}
	release()
	_ = os.Remove(dest)
	return code, err
}
