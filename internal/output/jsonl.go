package output

import (
	"encoding/json"
	"fmt"
	"io"
	"reflect"
)

// JSONLFormatter outputs data as NDJSON (one JSON object per line).
type JSONLFormatter struct {
	w io.Writer
}

// Format marshals each item in data as a single JSON line.
func (f *JSONLFormatter) Format(data interface{}, columns []Column) error {
	if data == nil {
		return nil
	}

	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Slice {
		if v.IsNil() || v.Len() == 0 {
			return nil
		}
		for i := 0; i < v.Len(); i++ {
			b, err := json.Marshal(v.Index(i).Interface())
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintln(f.w, string(b)); err != nil {
				return err
			}
		}
		return nil
	}

	// Single item: output as one line
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(f.w, string(b))
	return err
}

// FormatSingle marshals a single object as one JSON line.
func (f *JSONLFormatter) FormatSingle(data interface{}) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(f.w, string(b))
	return err
}
