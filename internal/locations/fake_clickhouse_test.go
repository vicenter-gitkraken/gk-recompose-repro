package locations

// fakeClickhouse is a no-op test double used by the location tests.
type fakeClickhouse struct{ rows []map[string]any }

func (f *fakeClickhouse) Query(q string) ([]map[string]any, error) { return f.rows, nil }
func (f *fakeClickhouse) Insert(row map[string]any) error          { f.rows = append(f.rows, row); return nil }
