package github

import "testing"

func TestTopicsString_None(t *testing.T) {
	r := Repo{Topics: nil}
	if got, want := r.TopicsString(), "none"; got != want {
		t.Fatalf("TopicsString() = %q, want %q", got, want)
	}
}

func TestTopicsString_JoinAll(t *testing.T) {
	r := Repo{Topics: []string{"a", "b", "c"}}
	if got, want := r.TopicsString(), "a, b, c"; got != want {
		t.Fatalf("TopicsString() = %q, want %q", got, want)
	}
}

func TestTopicsString_LimitsToFive(t *testing.T) {
	r := Repo{Topics: []string{"t1", "t2", "t3", "t4", "t5", "t6", "t7"}}
	if got, want := r.TopicsString(), "t1, t2, t3, t4, t5"; got != want {
		t.Fatalf("TopicsString() = %q, want %q", got, want)
	}
}
