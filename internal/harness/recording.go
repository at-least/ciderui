package harness

import "fmt"

// UpdateEnv is the variable that asks a run to rewrite its records.
const UpdateEnv = "UPDATE_GOLDEN"

// @trap: a switch of the environment is off unset or empty and on at "1". Any other value is refused where it is
// read, with what the switch is for: read as off, UPDATE_GOLDEN=true verifies a case against the record it was
// told to rewrite, in silence
func Switch(name, value, use string) (bool, error) {
	switch value {
	case "":
		return false, nil
	case "1":
		return true, nil
	}
	return false, fmt.Errorf("%s=%s is refused: %s", name, value, use)
}

// Recording reads UPDATE_GOLDEN's value; command is the one that re-records what the caller runs.
func Recording(value, command string) (bool, error) {
	return Switch(UpdateEnv, value, "a record is re-recorded by "+command)
}
