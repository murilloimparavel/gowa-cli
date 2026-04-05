package output

import (
	"encoding/csv"
	"io"
)

// TSVFormatter outputs data as TSV (tab-separated values) with a header row.
type TSVFormatter struct {
	w io.Writer
}

// Format writes data as TSV: header row from column names, then data rows.
func (f *TSVFormatter) Format(data interface{}, columns []Column) error {
	rows, err := toRows(data, columns)
	if err != nil {
		return err
	}

	cw := csv.NewWriter(f.w)
	cw.Comma = '\t'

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

// FormatSingle outputs a single object as a two-line TSV (header + data).
func (f *TSVFormatter) FormatSingle(data interface{}) error {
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
	cw.Comma = '\t'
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
