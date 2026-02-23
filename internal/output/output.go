package output

import (
	"encoding/json"
	"fmt"
	"io"
)

const (
	FormatJSON  = "json"
	FormatPlain = "plain"
)

func Print(w io.Writer, format string, data []byte) error {
	switch format {
	case FormatPlain:
		_, err := fmt.Fprintln(w, string(data))
		return err
	case FormatJSON, "":
		var v any
		if err := json.Unmarshal(data, &v); err != nil {
			// fallback to raw
			_, werr := fmt.Fprintln(w, string(data))
			return werr
		}
		pretty, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, string(pretty))
		return err
	default:
		return fmt.Errorf("unknown output format: %s", format)
	}
}
