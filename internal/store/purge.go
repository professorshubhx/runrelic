package store

func (d DB) Purge(p Project) error {
	tx, e := d.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	for _, q := range []string{"DELETE FROM runs WHERE project=?", "DELETE FROM snapshots WHERE project=?"} {
		if _, e = tx.Exec(q, p.ID); e != nil {
			return e
		}
	}
	return tx.Commit()
}
