package handlers

func haserror(err error) bool{
	if err != nil {
		return true
	} else {
		return false
	}
}