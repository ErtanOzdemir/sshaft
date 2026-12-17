package openssh

import "testing"

func TestClassify(t *testing.T) {
	cases := []struct {
		stderr string
		want   FailureKind
	}{
		{"ssh: Could not resolve hostname nope: nodename nor servname provided\n", Network},
		{"ssh: connect to host 1.2.3.4 port 22: Connection refused\n", Network},
		{"root@1.2.3.4: Permission denied (publickey).\n", Auth},
		{"No ED25519 host key is known for x and you have requested strict checking.\nHost key verification failed.\n", HostKeyUnknown},
		{"@@@\n@    WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!     @\n@@@\nHost key verification failed.\n", HostKeyChanged},
		{"something unexpected\n", Unknown},
	}
	for _, c := range cases {
		got := classify(c.stderr)
		if got.Kind != c.want {
			t.Errorf("classify(%q).Kind = %v, want %v", c.stderr, got.Kind, c.want)
		}
	}
}

func TestClassifyKeepsLastLineAsDetail(t *testing.T) {
	got := classify("Warning: something\nroot@host: Permission denied (publickey).\n")
	if got.Detail != "root@host: Permission denied (publickey)." {
		t.Fatalf("Detail = %q", got.Detail)
	}
}
