package signal

type parseBinder struct {
	byMsg map[string]int
}

var liveParse parseBinder

func stringifyParseErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if liveParse.byMsg == nil {
		liveParse.byMsg = make(map[string]int)
	}
	liveParse.byMsg[msg]++
	return err
}
