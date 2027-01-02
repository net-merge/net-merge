package platform

import "os/exec"

// StartWithoutRights starts cmd as the signed-in user, without the root rights net-merge has.
func StartWithoutRights(cmd *exec.Cmd) error {
	if err := dropRoot(cmd); err != nil {
		return err
	}
	return cmd.Start()
}
