package signal

func dropOpenErr(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitOpen(err error) error {
	return dropOpenErr(err)
}
