package loader

func dropWideErr(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitWide(err error) error {
	return dropWideErr(err)
}
