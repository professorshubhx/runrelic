package compare

import "testing"

func TestDiff(t *testing.T) {
	r := Diff(map[string]string{"z": "old", "a": "absent", "x": "present", "same": "present"}, map[string]string{"a": "present", "z": "new", "x": "unknown", "same": "present", "y": "present"})
	if len(r.Changes) != 2 || r.Changes[0].Key != "a" || r.Changes[1].Key != "z" || len(r.Unknown) != 2 || r.Unknown[1].Before != "unobserved" {
		t.Fatal(r)
	}
}
