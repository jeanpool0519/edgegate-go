package proxy

import "testing"

func TestNew(t *testing.T) {
	_, err := New("http://localhost:9000")
	if err != nil {
		t.Fatal(err)
	}
}
