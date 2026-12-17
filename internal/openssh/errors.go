package openssh

import "strings"

// FailureKind says why an ssh connection attempt failed.
type FailureKind int

const (
	Unknown FailureKind = iota
	Network
	HostKeyUnknown
	HostKeyChanged
	Auth
)

// ProbeError is a failed connection attempt with ssh's own last message.
type ProbeError struct {
	Kind   FailureKind
	Detail string
}

func (e *ProbeError) Error() string {
	return e.Detail
}

// The first matching rule wins, so the more specific host-key-changed
// message is checked before the generic verification failure.
var rules = []struct {
	kind    FailureKind
	markers []string
}{
	{HostKeyChanged, []string{"REMOTE HOST IDENTIFICATION HAS CHANGED"}},
	{HostKeyUnknown, []string{"Host key verification failed"}},
	{Auth, []string{"Permission denied", "Too many authentication failures"}},
	{Network, []string{
		"Could not resolve hostname",
		"Connection refused",
		"Connection timed out",
		"Operation timed out",
		"No route to host",
		"Network is unreachable",
	}},
}

func classify(stderr string) *ProbeError {
	detail := lastLine(stderr)
	for _, rule := range rules {
		for _, marker := range rule.markers {
			if strings.Contains(stderr, marker) {
				return &ProbeError{Kind: rule.kind, Detail: detail}
			}
		}
	}
	return &ProbeError{Kind: Unknown, Detail: detail}
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
