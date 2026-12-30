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
	test := NewJob("Testing", p)
	test.MarkProcessing()
	fmt.Println(test)
	test.MarkFailed()
	fmt.Println(test)
	test.MarkProcessing()
	fmt.Println(test)
	test.MarkCompleted()
	fmt.Println(test)
}
