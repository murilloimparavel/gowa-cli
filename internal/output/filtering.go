package output

// FilteringFormatter wraps a Formatter and filters output fields before rendering.
type FilteringFormatter struct {
	inner  Formatter
	fields []string
}

// NewFilteringFormatter creates a Formatter that filters data to the specified fields.
func NewFilteringFormatter(inner Formatter, fields []string) Formatter {
	if len(fields) == 0 {
		return inner
	}
	return &FilteringFormatter{
		inner:  inner,
		fields: fields,
	}
}

func (f *FilteringFormatter) Format(data interface{}, columns []Column) error {
	filteredData := FilterFields(data, f.fields)
	filteredColumns := FilterColumns(columns, f.fields)
	return f.inner.Format(filteredData, filteredColumns)
}

func (f *FilteringFormatter) FormatSingle(data interface{}) error {
	filteredData := FilterFields(data, f.fields)
	return f.inner.FormatSingle(filteredData)
}
