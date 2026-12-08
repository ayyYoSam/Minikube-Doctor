package report

import (
	"encoding/json"
	"fmt"
	"io"
)

func (r *Report) WriteJSON(writer io.Writer) error {
	if r == nil {
		return fmt.Errorf("report cannot be nil")
	}

	if writer == nil {
		return fmt.Errorf("JSON writer cannot be nil")
	}

	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(true)

	if err := encoder.Encode(r); err != nil {
		return fmt.Errorf("encode report as JSON: %w", err)
	}

	return nil
}
