package output

import (
	"encoding/csv"
	"io"
)

// CSVFormatter outputs data as CSV with a header row.
type CSVFormatter struct {
	w io.Writer
}

// Format writes data as CSV: header row from column names, then data rows.
func (f *CSVFormatter) Format(data interface{}, columns []Column) error {
	rows, err := toRows(data, columns)
	if err != nil {
		return err
	}

	cw := csv.NewWriter(f.w)

	// Write header
	headers := make([]string, len(columns))
	for i, c := range columns {
		headers[i] = c.Name
	}
	if err := cw.Write(headers); err != nil {
		return err
	}

	// Write data rows
	for _, row := range rows {
		if err := cw.Write(row); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

// FormatSingle outputs a single object as a two-line CSV (header + data).
func (f *CSVFormatter) FormatSingle(data interface{}) error {
	m, ok := toMapSingle(data)
	if !ok {
		return nil
	}

	var cols []Column
	var vals []string
	for k, v := range m {
		cols = append(cols, Column{Name: k, Field: k})
		vals = append(vals, formatValue(v))
	}

	cw := csv.NewWriter(f.w)
	headers := make([]string, len(cols))
	for i, c := range cols {
		headers[i] = c.Name
	}
	if err := cw.Write(headers); err != nil {
		return err
	}
	if err := cw.Write(vals); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}
