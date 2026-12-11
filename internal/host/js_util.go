package host

import (
	"encoding/json"
	"log"
)

func jsonMarshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func jsonUnmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func hostLog(message string) {
	log.Print(message)
}
