package nix

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func BuildToplevel(ctx context.Context, workdir, host string, extraEnv map[string]string) error {
	args := []string{
		"build", "--accept-flake-config",
		fmt.Sprintf(".#nixosConfigurations.%s.config.system.build.toplevel", host),
	}
	cmd := exec.CommandContext(ctx, "nix", args...)
	cmd.Dir = workdir
	cmd.Env = append(os.Environ(), flattenEnv(extraEnv)...)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("nix %v failed: %w\n%s", args, err, out)
	}

	// Optional: assert result symlink exists (nix build creates ./result)
	if _, err := os.Lstat(filepath.Join(workdir, "result")); err != nil {
		// Not fatal; newer nix may place it elsewhere when using store paths directly.
	}
	return nil
}

func SwitchNoBuild(ctx context.Context, workdir, host string, sudo bool, extraEnv map[string]string) error {
	args := []string{"nixos-rebuild", "switch", "--flake", ".#" + host, "--accept-flake-config", "--no-build"}

	var cmd *exec.Cmd
	if sudo {
		cmd = exec.CommandContext(ctx, "sudo", args...)
	} else {
		cmd = exec.CommandContext(ctx, args[0], args[1:]...)
	}

	cmd.Dir = workdir
	cmd.Env = append(os.Environ(), flattenEnv(extraEnv)...)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v failed: %w\n%s", args, err, out)
	}
	return nil
}

func flattenEnv(kv map[string]string) []string {
	if len(kv) == 0 {
		return nil
	}
	out := make([]string, 0, len(kv))
	for k, v := range kv {
		out = append(out, fmt.Sprintf("%s=%s", k, v))
	}
	return out
}
