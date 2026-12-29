package actionsnative

import (
	"encoding/json"
	"testing"
)

func TestActionValues(t *testing.T) {
	for _, v := range []struct {
		raw   string
		count int
		bad   bool
	}{{`"Starter"`, 1, false}, {`["A","B"]`, 2, false}, {"", 0, false}, {`{"x":1}`, 0, true}} {
		got, err := parseActionValues(json.RawMessage(v.raw))
		if (err != nil) != v.bad || len(got) != v.count {
			t.Fatalf("%q = %v %v", v.raw, got, err)
		}
	}
}
