package palserver

import (
	"encoding/json"
	"errors"
)

type ServerState int32

const (
	StateLoading ServerState = iota
	StateOffline
	StateStarting
	StateOnline
	StateStopping
)

var ErrInvalidTransition = errors.New("invalid state transition")

func (s ServerState) String() string {
	switch s {
	case StateLoading:
		return "loading"
	case StateOffline:
		return "offline"
	case StateStarting:
		return "starting"
	case StateOnline:
		return "online"
	case StateStopping:
		return "stopping"
	default:
		return "Unknown"
	}
}

func (s ServerState) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}
