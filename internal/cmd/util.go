package cmd

import "encoding/json"

func outputJSONMarshal(v any) ([]byte, error) {
	return json.Marshal(v)
}
