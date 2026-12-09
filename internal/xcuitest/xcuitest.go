// Package xcuitest taps Safari on the iPhone simulator by XCUITest's HID taps: WebDriver's taps do not click there
// (reference/popover/).
package xcuitest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/probe"
)

const (
	simulatorType = "com.apple.CoreSimulator.SimDeviceType.iPhone-17"
	simulatorName = "iPhone 17"
)

type Result struct {
	Label string
	Tip   string
}

func run(env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = env
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return "", err
		}
		output := out.String()
		if len(output) > 6000 {
			output = output[len(output)-6000:]
		}
		return "", fmt.Errorf("%s %s exited %d:\n%s", name, strings.Join(args, " "), exit.ExitCode(), output)
	}
	return out.String(), nil
}

func selectRuntime(simctlJSON []byte, deviceType, version string) (string, error) {
	var decoded struct {
		Runtimes []struct {
			Identifier           string
			Version              string
			IsAvailable          bool
			SupportedDeviceTypes []struct{ Identifier string }
		}
	}
	if err := json.Unmarshal(simctlJSON, &decoded); err != nil {
		return "", fmt.Errorf("simctl list runtimes: %w", err)
	}
	for _, runtime := range decoded.Runtimes {
		if !runtime.IsAvailable || runtime.Version != version {
			continue
		}
		for _, supported := range runtime.SupportedDeviceTypes {
			if supported.Identifier == deviceType {
				return runtime.Identifier, nil
			}
		}
	}
	return "", fmt.Errorf("no available iOS %s runtime has the device type %s", version, deviceType)
}

func isDeviceBooted(simctlJSON []byte, udid string) (bool, error) {
	var decoded struct {
		Devices map[string][]struct {
			UDID  string
			State string
		}
	}
	if err := json.Unmarshal(simctlJSON, &decoded); err != nil {
		return false, fmt.Errorf("simctl list devices: %w", err)
	}
	for _, devices := range decoded.Devices {
		for _, device := range devices {
			if device.UDID == udid && device.State == "Booted" {
				return true, nil
			}
		}
	}
	return false, nil
}

const (
	tipClosed   = "ciderui-tap: Safari's tip closed"
	tipNotShown = "ciderui-tap: Safari's tip was not shown"
)

func tip(log string) (string, error) {
	closed, notShown := strings.Contains(log, tipClosed), strings.Contains(log, tipNotShown)
	switch {
	case closed && !notShown:
		return "closed", nil
	case notShown && !closed:
		return "none", nil
	}
	return "", fmt.Errorf("the tap test's log holds not one of %q and %q", tipClosed, tipNotShown)
}

// Taps runs repo's tap test (reference/xcuitest) on a simulator of its own, tapping steps on url. env is the
// whole environment of each command it runs, PATH included: a nil env is refused, where exec would give simctl the
// process's own environment and xcodebuild the two tap variables alone.
func Taps(env []string, repo kit.Repo, url string, steps []string) (_ Result, err error) {
	if env == nil {
		return Result{}, errors.New("xcuitest: Taps needs an environment, os.Environ() or one of its own")
	}
	simctl := func(args ...string) (string, error) { return run(env, "xcrun", append([]string{"simctl"}, args...)...) }
	out, err := simctl("list", "runtimes", "iOS", "-j")
	if err != nil {
		return Result{}, err
	}
	runtimeID, err := selectRuntime([]byte(out), simulatorType, probe.IOSVersion)
	if err != nil {
		return Result{}, err
	}
	dir, err := os.MkdirTemp("", "ciderui-tap-")
	if err != nil {
		return Result{}, err
	}
	simulator := ""
	defer func() { err = errors.Join(err, cleanUp(simctl, simulator, dir)) }()
	out, err = simctl("create", "ciderui-tap", simulatorType, runtimeID)
	if err != nil {
		return Result{}, err
	}
	simulator = strings.TrimSpace(out)
	if _, err = simctl("boot", simulator); err != nil {
		return Result{}, err
	}
	if _, err = simctl("bootstatus", simulator, "-b"); err != nil {
		return Result{}, err
	}
	if _, err = run(env, "xcodegen", "generate", "--spec", filepath.Join(repo.Root, "reference", "xcuitest", "project.yml"), "--project", dir); err != nil {
		return Result{}, err
	}
	// TEST_RUNNER_ names reach the test as the names without it
	testEnv := slices.Concat(env, []string{"TEST_RUNNER_TAP_URL=" + url, "TEST_RUNNER_TAP_STEPS=" + strings.Join(steps, ",")})
	log, err := run(testEnv, "xcodebuild", "test", "-project", filepath.Join(dir, "Tap.xcodeproj"), "-scheme", "TapUITests", "-destination", "id="+simulator, "-derivedDataPath", filepath.Join(dir, "dd"))
	if err != nil {
		return Result{}, err
	}
	safariTip, err := tip(log)
	if err != nil {
		return Result{}, err
	}
	return Result{Label: fmt.Sprintf("iOS %s simulator (%s), XCUITest's taps", probe.IOSVersion, simulatorName), Tip: safariTip}, nil
}

func cleanUp(simctl func(args ...string) (string, error), simulator, dir string) error {
	if simulator == "" {
		return os.RemoveAll(dir)
	}
	var errs []error
	if out, err := simctl("list", "devices", "-j"); err != nil {
		errs = append(errs, err)
	} else if booted, err := isDeviceBooted([]byte(out), simulator); err != nil {
		errs = append(errs, err)
	} else if booted {
		if _, err := simctl("shutdown", simulator); err != nil {
			errs = append(errs, err)
		}
	}
	if _, err := simctl("delete", simulator); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(append(errs, os.RemoveAll(dir))...)
}
