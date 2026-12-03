// Package xcuitest drives Safari on a freshly created iPhone 17 simulator via XCUITest HID taps
// (where WebDriver taps do not click, reference/popover/), deleting the simulator after the run.
package xcuitest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
)

const (
	iPhone17Type = "com.apple.CoreSimulator.SimDeviceType.iPhone-17"
	iPhone17Name = "iPhone 17"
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

func xcrun(args ...string) (string, error) { return run(os.Environ(), "xcrun", args...) }

func selectRuntime(simctlJSON []byte, deviceType string) (runtimeID, version string, err error) {
	var decoded struct {
		Runtimes []struct {
			Identifier           string
			Version              string
			IsAvailable          bool
			SupportedDeviceTypes []struct{ Identifier string }
		}
	}
	if err := json.Unmarshal(simctlJSON, &decoded); err != nil {
		return "", "", fmt.Errorf("simctl list runtimes: %w", err)
	}
	for _, runtime := range decoded.Runtimes {
		if !runtime.IsAvailable {
			continue
		}
		for _, supported := range runtime.SupportedDeviceTypes {
			if supported.Identifier == deviceType {
				runtimeID, version = runtime.Identifier, runtime.Version
			}
		}
	}
	if runtimeID == "" {
		return "", "", fmt.Errorf("no iOS runtime has the device type %s", deviceType)
	}
	return runtimeID, version, nil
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

// Taps opens url in Safari on a new iPhone 17 simulator and takes steps there.
func Taps(url string, steps []string) (result Result, err error) {
	out, err := xcrun("simctl", "list", "runtimes", "iOS", "-j")
	if err != nil {
		return Result{}, err
	}
	runtimeID, version, err := selectRuntime([]byte(out), iPhone17Type)
	if err != nil {
		return Result{}, err
	}
	out, err = xcrun("simctl", "create", "ciderui-tap", iPhone17Type, runtimeID)
	if err != nil {
		return Result{}, err
	}
	udid := strings.TrimSpace(out)
	dir, err := os.MkdirTemp("", "ciderui-tap-")
	if err != nil {
		return Result{}, err
	}
	defer func() {
		if cerr := cleanUp(udid, dir); err == nil {
			err = cerr
		}
	}()
	if _, err = xcrun("simctl", "boot", udid); err != nil {
		return Result{}, err
	}
	if _, err = xcrun("simctl", "bootstatus", udid, "-b"); err != nil {
		return Result{}, err
	}
	if _, err = run(os.Environ(), "xcodegen", "generate", "--spec", filepath.Join(kit.Root, "reference", "xcuitest", "project.yml"), "--project", dir); err != nil {
		return Result{}, err
	}
	// @external: TEST_RUNNER_ names reach the test as the names without it
	env := append(os.Environ(), "TEST_RUNNER_TAP_URL="+url, "TEST_RUNNER_TAP_STEPS="+strings.Join(steps, ","))
	log, err := run(env, "xcodebuild", "test", "-project", filepath.Join(dir, "Tap.xcodeproj"), "-scheme", "TapUITests", "-destination", "id="+udid, "-derivedDataPath", filepath.Join(dir, "dd"))
	if err != nil {
		return Result{}, err
	}
	tip := "none"
	if strings.Contains(log, "ciderui-tap: Safari's tip closed") {
		tip = "closed"
	}
	return Result{Label: fmt.Sprintf("Safari %s, iOS %s simulator (%s), XCUITest's taps", version, version, iPhone17Name), Tip: tip}, nil
}

// @invariant: the simulator shut down if it is booted, then deleted, and the temporary
// directory removed, whether or not the steps failed
func cleanUp(udid, dir string) error {
	out, err := xcrun("simctl", "list", "devices", "-j")
	if err != nil {
		return err
	}
	booted, err := isDeviceBooted([]byte(out), udid)
	if err != nil {
		return err
	}
	if booted {
		if _, err := xcrun("simctl", "shutdown", udid); err != nil {
			return err
		}
	}
	if _, err := xcrun("simctl", "delete", udid); err != nil {
		return err
	}
	return os.RemoveAll(dir)
}
