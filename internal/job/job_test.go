package job

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestJob(t *testing.T) {
	p := json.RawMessage(`{
		"userId": 12345,
  		"item": "wireless-mouse",
  		"quantity": 2
	}`)
	test := NewJob("retrive", p)
	fmt.Printf("%+v\n", test)
}
