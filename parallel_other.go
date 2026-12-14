//go:build !linux

package psalm

import "errors"

func threadID() int { return 0 }

func realtimeThread(int, int) error {
	return errors.New("psalm: real-time priority is only there on Linux")
}
